package logic

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// avatarJPEG 合成一张正常图片，可选在 APP1 段中嵌入带独立结束标记的缩略图。
func avatarJPEG(t *testing.T, embedded bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 33, 25)), nil); err != nil {
		t.Fatal(err)
	}
	base := buf.Bytes()
	if !embedded {
		return base
	}
	// 主图结束标记跨过 4096 字节边界，缩略图内的结束标记不能提前截断主图。
	segment := make([]byte, 4097-len(base))
	segment[0], segment[1] = 0xff, 0xe1
	binary.BigEndian.PutUint16(segment[2:4], uint16(len(segment)-2))
	copy(segment[4:], "Exif\x00\x00")
	copy(segment[10:], base)
	return bytes.Join([][]byte{base[:2], segment, base[2:]}, nil)
}

// TestAvatarJPEGCompatibility 完整主图允许附尾，缺结束标记或扫描数据损坏仍应被拒。
func TestAvatarJPEGCompatibility(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		base := avatarJPEG(t, embedded)
		for _, trailer := range [][]byte{nil, []byte("extra"), {0xff, 0xd9, 0}} {
			ctx := errtrace.Begin(t.Context())
			_, err := NewStoreAvatarLogic(ctx, &svc.ServiceContext{}).StoreAvatar(&pb.StoreAvatarRequest{
				Client: "web", Content: append(bytes.Clone(base), trailer...),
			})
			if status.Code(err) != codes.Unavailable || errtrace.FirstReason(ctx) != "avatar_db_unavailable" {
				t.Fatal("完整 JPEG 应通过校验并到达存储步骤")
			}
		}
		for _, invalid := range [][]byte{base[:len(base)-2], append(bytes.Clone(base[:len(base)-12]), 0xff, 0xd9)} {
			_, err := NewStoreAvatarLogic(t.Context(), &svc.ServiceContext{}).StoreAvatar(&pb.StoreAvatarRequest{
				Client: "web", Content: invalid,
			})
			if status.Code(err) != codes.InvalidArgument {
				t.Fatal("末尾缺失或损坏的主图不能进入存储")
			}
		}
	}
}
