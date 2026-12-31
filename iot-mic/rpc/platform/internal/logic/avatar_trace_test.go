package logic

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestAvatarSideTrace 超长边时记录实测尺寸和限制，对外仍然返回原有错误。
func TestAvatarSideTrace(t *testing.T) {
	ctx := errtrace.Begin(t.Context())
	picture := avatarPNG(t, 4097, 1)
	_, err := NewStoreAvatarLogic(ctx, &svc.ServiceContext{}).StoreAvatar(&pb.StoreAvatarRequest{
		Client: "web", ActorId: 123, TargetId: -41, Content: picture,
	})
	if status.Code(err) != codes.InvalidArgument || status.Convert(err).Message() != "头像格式或尺寸无效" {
		t.Fatal("超出单边限制时不应改变公开错误")
	}
	if reason := errtrace.FirstReason(ctx); reason != "avatar_side_limit" {
		t.Fatalf("未区分单边上限，实际原因为 %q", reason)
	}
	want := errtrace.Detail{
		Format: "png", ContentBytes: int64(len(picture)), Width: 4097, Height: 1, Pixels: 4097,
		MaxBytes: 5242880, MaxSide: 4096, MaxPixels: 16000000,
	}
	if got := errtrace.FirstDetail(ctx); got != want {
		t.Fatalf("未准确记录图片信息和限制，实际为 %+v", got)
	}
}

// TestAvatarFailureReasons 仅用合成文件区分头部、像素、尾标和完整解码错误。
func TestAvatarFailureReasons(t *testing.T) {
	png := avatarPNG(t, 2, 3)
	damaged := bytes.Clone(png)
	damaged[len(damaged)-14] ^= 1
	// 仅修改尺寸和头部 CRC，验证总像素检查先于分配完整图像。
	oversized := bytes.Clone(png)
	binary.BigEndian.PutUint32(oversized[16:20], 4096)
	binary.BigEndian.PutUint32(oversized[20:24], 4096)
	binary.BigEndian.PutUint32(oversized[29:33], crc32.ChecksumIEEE(oversized[12:29]))
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewGray(image.Rect(0, 0, 2, 2)), nil); err != nil {
		t.Fatal(err)
	}
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	// rejection 保存平台必须准确区分的拒绝原因和测试字节。
	type rejection struct {
		content []byte
		reason  errtrace.Reason
	}
	for _, tc := range []rejection{
		{nil, "avatar_empty"},
		{make([]byte, (5<<20)+1), "avatar_bytes_limit"},
		{[]byte("sensitive-test-content"), "avatar_format_unsupported"},
		{png[:12], "avatar_header_invalid"},
		{oversized, "avatar_pixel_limit"},
		{jpg.Bytes()[:jpg.Len()-2], "avatar_jpeg_tail"},
		{png[:len(png)-1], "avatar_png_tail"},
		{append(webp, 0), "avatar_webp_frame"},
		{damaged, "avatar_decode_failed"},
	} {
		ctx := errtrace.Begin(t.Context())
		_, err := NewStoreAvatarLogic(ctx, &svc.ServiceContext{}).StoreAvatar(&pb.StoreAvatarRequest{
			Client: "web", Content: tc.content,
		})
		if status.Code(err) != codes.InvalidArgument || errtrace.FirstReason(ctx) != tc.reason {
			t.Errorf("期望原因 %s，得到 %s、%s", tc.reason, errtrace.FirstReason(ctx), status.Code(err))
		}
	}
}

// TestAvatarStorageTrace 服务未配置时区分依赖不可用和目标键非法，不向追踪写入账号或对象键。
func TestAvatarStorageTrace(t *testing.T) {
	ctx := errtrace.Begin(t.Context())
	_, err := NewReadAvatarLogic(ctx, &svc.ServiceContext{}).ReadAvatar(&pb.ReadAvatarRequest{
		Client: "web", TargetId: 123, ObjectKey: "sensitive-test-key",
	})
	if status.Code(err) != codes.InvalidArgument || errtrace.FirstReason(ctx) != "avatar_target_invalid" ||
		errtrace.FirstDetail(ctx) != (errtrace.Detail{}) {
		t.Fatal("归属不匹配时只应记录固定原因")
	}
	ctx = errtrace.Begin(t.Context())
	_, err = NewStoreAvatarLogic(ctx, &svc.ServiceContext{}).StoreAvatar(&pb.StoreAvatarRequest{
		Client: "web", TargetId: 123, Content: avatarPNG(t, 1, 1),
	})
	if status.Code(err) != codes.Unavailable || errtrace.FirstReason(ctx) != "avatar_db_unavailable" {
		t.Fatal("数据库不可用时未准确标明原因")
	}
}
