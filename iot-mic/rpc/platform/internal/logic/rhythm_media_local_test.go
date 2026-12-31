//go:build integration

package logic

import (
	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

// TestLocalRhythmMedia 验证媒体上传、回读及异类文件隔离，所有元数据在临时库整体回滚。
func TestLocalRhythmMedia(t *testing.T) {
	t.Chdir("../../../..")
	ctx := t.Context()
	db, err := localdev.OpenDB()
	if err != nil {
		t.Fatal("数据库不可用")
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal("无法开启事务")
	}
	defer tx.Rollback()
	var name string
	if tx.QueryRowContext(ctx, "SELECT current_database()").Scan(&name) != nil || name != "iot_szld_v2" {
		t.Fatal("非预期开发库")
	}
	b := &deviceTestBucket{tx: tx, t: t}
	s := &svc.ServiceContext{DB: tx, Files: b}
	store := NewStoreRhythmMediaLogic(ctx, s)
	read := NewReadRhythmMediaLogic(ctx, s)
	verify := NewValidateRhythmMediaLogic(ctx, s)
	req := &pb.RhythmMediaUpload{ActorId: idgen.Platform(), Name: "sample.png", Content: []byte("broken")}
	if _, err := store.StoreRhythmMedia(req); status.Code(err) != codes.InvalidArgument {
		t.Fatal("损坏文件未拒绝")
	}
	req.Content = avatarPNG(t, 3, 3)
	f, err := store.StoreRhythmMedia(req)
	if err != nil || f.Mime != "image/png" {
		t.Fatal("未登记有效图像", err)
	}
	target := &pb.RhythmMediaTarget{FileId: &f.Id}
	query := &pb.RhythmMediaQuery{FileIds: []int64{f.Id}}
	valid, err := verify.ValidateRhythmMedia(query)
	if err != nil || !valid.GetValid() {
		t.Fatal("已验证媒体不可用", err)
	}
	if _, err = read.ReadRhythmMedia(target); err != nil {
		t.Fatal(err)
	}
	b.corrupt = true
	if _, err = read.ReadRhythmMedia(target); status.Code(err) != codes.Unavailable {
		t.Fatal("交付前未校验文件")
	}
	b.corrupt = false
	fault, err := NewStoreDeviceFileLogic(ctx, s).StoreDeviceFile(&pb.StoreDeviceFileRequest{ActorId: req.ActorId, Purpose: "fault", Name: req.Name, Content: req.Content})
	if err != nil {
		t.Fatal(err)
	}
	query.FileIds = append(query.FileIds, fault.Id)
	if v, err := verify.ValidateRhythmMedia(query); err != nil || v.GetValid() {
		t.Fatal("故障图被当作律动素材")
	}
	if _, err = read.ReadRhythmMedia(&pb.RhythmMediaTarget{FileId: &fault.Id}); status.Code(err) != codes.NotFound {
		t.Fatal("跨用途下载")
	}
	if _, err = tx.ExecContext(ctx, "UPDATE platform.sys_file_category SET enabled=false WHERE code='rhythm_media'"); err != nil {
		t.Fatal(err)
	}
	if _, err = read.ReadRhythmMedia(target); status.Code(err) != codes.NotFound {
		t.Fatal("停用的分类仍允许读取")
	}
}
