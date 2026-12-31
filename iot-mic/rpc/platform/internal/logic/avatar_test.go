package logic

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// avatarPNG 生成已知尺寸的 PNG 测试图。
func avatarPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestAvatarValidation 存储不可用时仍应先拒绝无效端、跨账号访问和损坏的图片。
func TestAvatarValidation(t *testing.T) {
	ctx, sc := t.Context(), &svc.ServiceContext{}
	store, read := NewStoreAvatarLogic(ctx, sc), NewReadAvatarLogic(ctx, sc)
	good := avatarPNG(t, 2, 2)
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewGray(image.Rect(0, 0, 2, 2)), nil); err != nil {
		t.Fatal(err)
	}
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	for _, content := range [][]byte{good, jpg.Bytes(), webp} {
		_, err := store.StoreAvatar(&pb.StoreAvatarRequest{Client: "web", TargetId: 42, Content: content})
		if status.Code(err) != codes.Unavailable {
			t.Fatalf("有效图片应进入存储环节，得到 %v", err)
		}
	}
	damaged := bytes.Clone(good)
	damaged[len(damaged)-14] ^= 1
	for _, content := range [][]byte{nil, []byte("<svg/>"), damaged, avatarPNG(t, 4097, 1),
		good[:len(good)-2], append(bytes.Clone(good), 'x'), webp[:len(webp)-3], jpg.Bytes()[:jpg.Len()-8],
		make([]byte, (5<<20)+1)} {
		_, err := store.StoreAvatar(&pb.StoreAvatarRequest{Client: "web", TargetId: 42, Content: content})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("无效图片应在存储前拒绝，得到 %v", err)
		}
	}
	if _, err := store.StoreAvatar(&pb.StoreAvatarRequest{Client: "other", Content: good}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("应拒绝未知客户端")
	}
	if _, err := read.ReadAvatar(&pb.ReadAvatarRequest{Client: "mini", TargetId: 42, ObjectKey: "avatars/mini/41/abcdef1234567890abcdef1234567890"}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("未拒绝跨账号读取")
	}
}
