package logic

import (
	"crypto/sha256"
	"fmt"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

// TestDeviceFileBoundary 拒绝无效固件摘要、伪图片及未经可信网关认证的固件读取。
func TestDeviceFileBoundary(t *testing.T) {
	s := &svc.ServiceContext{}
	ctx := t.Context()
	save := NewStoreDeviceFileLogic(ctx, s)
	msg := &pb.StoreDeviceFileRequest{ActorId: 9, Name: "test.bin", Content: []byte("test"), Purpose: "firmware", Sha256: "bad"}
	if _, err := save.StoreDeviceFile(msg); status.Code(err) != codes.InvalidArgument {
		t.Fatal("错误摘要未被拒绝")
	}
	msg.Purpose = "fault"
	msg.Sha256 = fmt.Sprintf("%x", sha256.Sum256(msg.Content))
	if _, err := save.StoreDeviceFile(msg); status.Code(err) != codes.InvalidArgument {
		t.Fatal("非图片不能挂接故障")
	}
	if _, err := NewReadOtaFileLogic(ctx, s).ReadOtaFile(&pb.OtaFileRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatal("非网关不得取件")
	}
}
