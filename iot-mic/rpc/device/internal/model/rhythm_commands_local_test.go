//go:build integration

package model

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// TestLocalRhythmCommands 用独立事务核对设备范围内的命令占位、能力变化与延迟回执。
func TestLocalRhythmCommands(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法打开开发库")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法创建测试事务")
	}
	// 不保留测试用的设备、主数据和流水。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("回滚失败")
		}
	}()
	var database string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database) != nil || database != "iot_szld_v2" {
		t.Fatal("非预期开发库")
	}
	// 业务写入均使用合成设备与唯一随机请求号。
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	o := Operations{Tx: tx}
	id, no, req := -idgen.Device(), rand.Text(), rand.Text()
	exec("INSERT INTO device.device(id,device_no,name,status) VALUES($1,$2,'合成律动样机','enabled')", id, no)
	exec("INSERT INTO device.command_log(id,device_id,request_id,command,operator_id,status) VALUES($1,$2,$3,'rhythm:1:255:09CA:255',1,'queued')", -idgen.Device(), id, req)
	sent := time.Now().Add(time.Second).UnixMilli()
	ack := sent + 1
	receipt := &pb.OpsReceipt{DeviceNo: no, RequestId: req, Status: "ack", SentAtMs: &sent, AckAtMs: &ack}
	if _, err := o.Settle(ctx, receipt); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("缺少律动应答码、处方号不应标记成功")
	}
	receipt.AckCode = "09CB"
	number := int32(255)
	receipt.PrescriptionNo = &number
	receipt.DeviceNo = rand.Text()
	if _, err := o.Settle(ctx, receipt); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("不得串用其他设备的应答")
	}
	receipt.DeviceNo = no
	receipt.RequestId = rand.Text()
	if _, err := o.Settle(ctx, receipt); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("不得串用其他任务的应答")
	}
	receipt.RequestId = req
	number = 254
	if _, err := o.Settle(ctx, receipt); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("错误的处方号未拦截")
	}
	number = 255
	receipt.AckCode = "09C6"
	if _, err := o.Settle(ctx, receipt); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("静态应答不应确认动态任务")
	}
	timeout := &pb.OpsReceipt{DeviceNo: no, RequestId: req, Status: "timeout", SentAtMs: &sent}
	if ok, err := o.Settle(ctx, timeout); err != nil || !ok {
		t.Fatal("无法记录已发送但未确认的命令")
	}
	log, err := o.Commands(ctx, id, req, 1, 1)
	if err != nil || len(log.Items) != 1 || log.Items[0].Status != "timeout" || log.Items[0].AckAtMs != nil {
		t.Fatal("应答超时不应当作设备拒绝或成功")
	}
	receipt.AckCode = "09CB"
	if ok, err := o.Settle(ctx, receipt); err != nil || !ok {
		t.Fatal("延迟应答没有纠正超时流水")
	}
	if ok, err := o.Settle(ctx, receipt); err != nil || ok {
		t.Fatal("重复回执不应重复结算")
	}
	version, level := int64(1), int64(255)
	in := &pb.RhythmDispatchRequest{DeviceId: &id, Access: &pb.DeviceAccess{ActorId: 1, Scopes: []*pb.GrantDeviceScope{{All: true}}}, RequestId: rand.Text(), VersionId: &version, LevelId: &level, Protocol: "09C6", StaticRate: 40, TotalMinutes: 5}
	// 所有不符合适配要求的情况都必须在预留前拒绝。
	conflict := func() {
		t.Helper()
		if _, err := o.ReserveRhythm(ctx, in); !errors.Is(err, ErrOpsConflict) {
			t.Fatal("不应预留命令", err)
		}
	}
	product, model := -idgen.Device(), -idgen.Device()
	in.ModelIds = []int64{model}
	conflict()
	in.ModelIds = nil
	in.RequiredCapabilities = []string{"dynamic_frequency"}
	conflict()
	in.RequiredCapabilities = nil
	static, err := o.ReserveRhythm(ctx, in)
	if err != nil || !static.Fresh || static.Command.Command != "rhythm:1:255:09C6:0" {
		t.Fatal("无型号且无型号限制时应走静态指令", err)
	}
	receipt.RequestId = in.RequestId
	if _, err := o.Settle(ctx, receipt); !errors.Is(err, ErrOpsConflict) {
		t.Fatal("动态应答不应确认静态任务")
	}
	receipt.AckCode = "09C6"
	receipt.PrescriptionNo = nil
	if ok, err := o.Settle(ctx, receipt); err != nil || !ok {
		t.Fatal("未接受对应的静态应答", err)
	}
	repeated, err := o.ReserveRhythm(ctx, in)
	if err != nil || repeated.Fresh || repeated.No != "" || repeated.Command.Status != "ack" || repeated.Command.Id != static.Command.Id {
		t.Fatal("重试不应再次分派")
	}
	version++
	conflict()
	version--
	level += 255
	conflict()
	level -= 255
	in.Access.ActorId = 2
	conflict()
	in.Access.ActorId = 1
	in.RequestId = rand.Text()
	exec("INSERT INTO device.device_product(id,code,name) VALUES($1,$2,'测试产品')", product, rand.Text())
	exec("INSERT INTO device.device_model(id,product_id,code,name) VALUES($1,$2,$3,'测试型号')", model, product, rand.Text())
	exec("UPDATE device.device SET model_id=$1 WHERE id=$2", model, id)
	conflict()
	in.ExpectedModelId = &model
	exec("UPDATE device.device_product SET enabled=false WHERE id=$1", product)
	conflict()
	exec("UPDATE device.device_product SET enabled=true WHERE id=$1", product)
	exec("UPDATE device.device_model SET enabled=false WHERE id=$1", model)
	conflict()
	exec("UPDATE device.device_model SET enabled=true WHERE id=$1", model)
	var feature int64
	err = tx.QueryRowContext(ctx, `INSERT INTO device.device_capability(id,code,name) VALUES($1,'dynamic_frequency','动态频率')
        ON CONFLICT(code) DO UPDATE SET enabled=true RETURNING id`, -idgen.Device()).Scan(&feature)
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO device.device_model_capability(id,model_id,capability_id,enabled) VALUES($1,$2,$3,true)", -idgen.Device(), model, feature)
	in.Protocol = "09CA"
	in.StaticRate = 0
	in.PayloadHex = "FF01012805"
	in.PrescriptionNo = 255
	conflict()
	in.ExpectedCapabilities = []string{"dynamic_frequency"}
	in.RequiredCapabilities = []string{"dynamic_frequency"}
	in.ModelIds = []int64{product}
	conflict()
	in.ModelIds = []int64{model}
	exec("UPDATE device.device SET status='disabled' WHERE id=$1", id)
	conflict()
	exec("UPDATE device.device SET status='enabled' WHERE id=$1", id)
	exec("INSERT INTO device.device_capability_override(id,device_id,capability_id,enabled,reason) VALUES($1,$2,$3,false,'样机覆盖')", -idgen.Device(), id, feature)
	conflict()
	exec("DELETE FROM device.device_capability_override WHERE device_id=$1", id)
	exec("UPDATE device.device_capability SET enabled=false WHERE id=$1", feature)
	conflict()
	exec("UPDATE device.device_capability SET enabled=true WHERE id=$1", feature)
	in.Protocol = "09C6"
	conflict()
	in.Protocol = "09CA"
	dynamic, err := o.ReserveRhythm(ctx, in)
	if err != nil || !dynamic.Fresh || dynamic.No != no || dynamic.Command.Command != "rhythm:1:255:09CA:255" || dynamic.Command.Status != "queued" {
		t.Fatal("动态任务与有效能力未对应", err)
	}
}
