//go:build integration

package logic

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// deviceTestBucket 复用内存存储，在对象写入前检查未发布文件的元数据。
type deviceTestBucket struct {
	testAvatarBucket
	tx *sql.Tx
	t  *testing.T
}

// Put 检查每次写入都先登记为待核验，拒绝提前发布。
func (b *deviceTestBucket) Put(ctx context.Context, key, mime string, content []byte) error {
	b.assertPending(ctx, key)
	return b.testAvatarBucket.Put(ctx, key, mime, content)
}

// assertPending 核验尚未写入或读回已损坏时不能出现摘要与发布时间。
func (b *deviceTestBucket) assertPending(ctx context.Context, key string) {
	b.t.Helper()
	var pending bool
	err := b.tx.QueryRowContext(ctx, `SELECT status='pending' AND verified_at IS NULL AND sha256 IS NULL
        FROM platform.sys_file WHERE bucket=$1 AND object_key=$2`, b.Name(), key).Scan(&pending)
	if err != nil || !pending {
		b.t.Fatal("未核验对象不得提前发布", err)
	}
}

// TestLocalDeviceFiles 仅在本地事务内验证两类设备文件的核验、用途绑定及网关领取限制。
func TestLocalDeviceFiles(t *testing.T) {
	t.Chdir("../../../..")
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("无法连接本地开发库")
	}
	defer db.Close()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开启设备文件测试事务")
	}
	// 任何分支退出都须撤销所有合成记录。
	defer func() {
		if tx.Rollback() != nil {
			t.Error("设备文件测试事务回滚失败")
		}
	}()
	var database string
	if err = tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "iot_szld_v2" {
		t.Fatal("非目标开发库")
	}

	bucket := &deviceTestBucket{tx: tx, t: t}
	sc := &svc.ServiceContext{DB: tx, Files: bucket}
	store := NewStoreDeviceFileLogic(ctx, sc)
	actor, deviceID := idgen.Platform(), -idgen.Device()
	// 限定 SQL 操作为本事务生成的主键。
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			t.Fatal("构造设备文件关联失败", err)
		}
	}
	exec("INSERT INTO device.device(id,device_no,name) VALUES ($1,$2,'设备文件验证')", deviceID, rand.Text())
	// 核验 RPC 回包、数据库记录和内存对象三者一致。
	upload := func(req *pb.StoreDeviceFileRequest, mime string) *pb.StoredDeviceFile {
		t.Helper()
		file, err := store.StoreDeviceFile(req)
		sum := fmt.Sprintf("%x", sha256.Sum256(req.Content))
		if err != nil || file == nil || file.Id <= 0 || file.Size != int64(len(req.Content)) || file.Mime != mime || file.Sha256 != sum {
			t.Fatal("文件核验回执错误", err)
		}
		var ready bool
		err = tx.QueryRowContext(ctx, `SELECT f.status='ready' AND verified_at IS NOT NULL AND sha256=$2 AND c.code=$3 AND uploaded_by=$4 AND mime_type=$5 AND object_key=$6
          FROM platform.sys_file f JOIN platform.sys_file_category c ON c.id=f.category_id WHERE f.id=$1`, file.Id, sum, "device_"+req.Purpose, actor, mime, bucket.key).Scan(&ready)
		if err != nil || !ready {
			t.Fatal("回读一致后未发布到正确分类", err)
		}
		return file
	}

	firmware := &pb.StoreDeviceFileRequest{ActorId: actor, Purpose: "firmware", Name: "sample.bin", Content: []byte("synthetic firmware"), Sha256: fmt.Sprintf("%x", sha256.Sum256(nil))}
	if got, err := store.StoreDeviceFile(firmware); got != nil || status.Code(err) != codes.InvalidArgument || bucket.key != "" {
		t.Fatal("摘要错误仍然写入对象")
	}
	var n int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM platform.sys_file WHERE uploaded_by=$1", actor).Scan(&n); err != nil || n != 0 {
		t.Fatal("摘要错误仍然登记元数据")
	}
	firmware.Sha256 = fmt.Sprintf("%x", sha256.Sum256(firmware.Content))
	bucket.corrupt = true
	if got, err := store.StoreDeviceFile(firmware); got != nil || status.Code(err) != codes.Unavailable {
		t.Fatal("上传回读损坏时应拒绝发布")
	}
	bucket.assertPending(ctx, bucket.key)
	bucket.corrupt = false

	image := &pb.StoreDeviceFileRequest{ActorId: actor, Purpose: "fault", Name: "sample.png", Content: avatarPNG(t, 2, 3)}
	picture := upload(image, "image/png")
	read := NewReadFaultImageLogic(ctx, sc)
	imageReq := &pb.ReadFaultImageRequest{FileId: picture.Id}
	if got, err := read.ReadFaultImage(imageReq); got != nil || status.Code(err) != codes.NotFound {
		t.Fatal("未绑定故障的图片不应可读")
	}
	faultID := -idgen.Device()
	exec("INSERT INTO device.fault(id,device_id,reported_by,description) VALUES($1,$2,$3,'合成故障')", faultID, deviceID, actor)
	exec("INSERT INTO device.fault_attachment(id,fault_id,file_id) VALUES($1,$2,$3)", -idgen.Device(), faultID, picture.Id)
	if got, err := read.ReadFaultImage(imageReq); err != nil || got.Mime != picture.Mime || !bytes.Equal(got.Content, image.Content) {
		t.Fatal("已绑定故障图片读取失败", err)
	}
	bucket.corrupt = true
	if got, err := read.ReadFaultImage(imageReq); got != nil || status.Code(err) != codes.Unavailable {
		t.Fatal("损坏图片不应交付")
	}
	bucket.corrupt = false

	binary := upload(firmware, "application/octet-stream")
	if got, err := read.ReadFaultImage(&pb.ReadFaultImageRequest{FileId: binary.Id}); got != nil || status.Code(err) != codes.NotFound {
		t.Fatal("固件不应当作图片读取")
	}
	hw, fw, task, batch, target := -idgen.Device(), -idgen.Device(), -idgen.Device(), -idgen.Device(), -idgen.Device()
	var code string
	if err = tx.QueryRowContext(ctx, `INSERT INTO device.device_hardware(id,code,name)
       SELECT $1,c,'合成设备硬件' FROM (SELECT upper(lpad(to_hex(i),4,'0')) AS c FROM generate_series(0,65535) i) h
       WHERE NOT EXISTS(SELECT FROM device.device_hardware WHERE code=h.c) ORDER BY random() LIMIT 1 RETURNING code`, hw).Scan(&code); err != nil {
		t.Fatal("无法合成独立硬件", err)
	}
	exec("INSERT INTO device.firmware(id,hardware_id,version,file_id,enabled) VALUES($1,$2,'1.0',$3,true)", fw, hw, binary.Id)
	exec("INSERT INTO device.ota_task(id,firmware_id,target_version,hardware_id,created_by,status) VALUES($1,$2,'1.0',$3,$4,'running')", task, fw, hw, actor)
	exec("INSERT INTO device.ota_batch(id,task_id,sequence_no,status,approved_by,approved_at) VALUES($1,$2,1,'running',$3,now())", batch, task, actor)
	exec("INSERT INTO device.ota_target(id,task_id,batch_id,device_id,hardware_id,hardware_code,status) VALUES($1,$2,$3,$4,$5,$6,'waiting')", target, task, batch, deviceID, hw, code)
	token := rand.Text()
	t.Setenv("IOT_DEVICE_GATEWAY_TOKEN", token)
	trusted := metadata.NewIncomingContext(ctx, metadata.Pairs("x-device-gateway-token", token))
	gateway := NewReadOtaFileLogic(trusted, sc)
	req := &pb.OtaFileRequest{FileId: binary.Id, TargetId: target, DeviceId: deviceID}
	if got, err := gateway.ReadOtaFile(req); got != nil || status.Code(err) != codes.NotFound {
		t.Fatal("未开始发送的目标不应获取固件")
	}
	exec("UPDATE device.ota_target SET status='sending' WHERE id=$1", target)
	if got, err := NewReadOtaFileLogic(ctx, sc).ReadOtaFile(req); got != nil || status.Code(err) != codes.Unauthenticated {
		t.Fatal("缺少网关身份仍获取固件")
	}
	for _, mismatch := range []*pb.OtaFileRequest{
		{FileId: picture.Id, TargetId: target, DeviceId: deviceID},
		{FileId: binary.Id, TargetId: -idgen.Device(), DeviceId: deviceID},
		{FileId: binary.Id, TargetId: target, DeviceId: -idgen.Device()},
	} {
		if got, err := gateway.ReadOtaFile(mismatch); got != nil || status.Code(err) != codes.NotFound {
			t.Fatal("未匹配完整目标仍获取固件")
		}
	}
	if got, err := gateway.ReadOtaFile(req); err != nil || got.Sha256 != firmware.Sha256 || !bytes.Equal(got.Content, firmware.Content) {
		t.Fatal("合规目标未能获取已核验固件", err)
	}
	bucket.corrupt = true
	if got, err := gateway.ReadOtaFile(req); got != nil || status.Code(err) != codes.Unavailable {
		t.Fatal("损坏固件不应交付")
	}
	bucket.corrupt = false
	exec("UPDATE device.firmware SET enabled=false WHERE id=$1", fw)
	if got, err := gateway.ReadOtaFile(req); got != nil || status.Code(err) != codes.NotFound {
		t.Fatal("已停用固件仍可交付")
	}
}
