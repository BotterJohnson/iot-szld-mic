package logic

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"golang.org/x/image/riff"
	"golang.org/x/image/vp8l"
	_ "golang.org/x/image/webp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxAvatarBytes  = 5 << 20
	maxAvatarSide   = 4096
	maxAvatarPixels = 16_000_000
)

// 16 位 PNG 解码为像素后可能占用百余 MiB，本地服务一次只解码一张。
var avatarDecoder = make(chan struct{}, 1)

// validatedAvatar 核对真实格式、尺寸和完整性，返回可写入存储的图片字节和媒体类型。
func validatedAvatar(ctx context.Context, content []byte) ([]byte, string, error) {
	detail := errtrace.Detail{
		ContentBytes: int64(len(content)), MaxBytes: maxAvatarBytes, MaxSide: maxAvatarSide, MaxPixels: maxAvatarPixels,
	}
	// 内部记录当前已核实的图片信息，调用方仍得到统一的格式或尺寸错误。
	reject := func(reason errtrace.Reason) ([]byte, string, error) {
		errtrace.RecordFailure(ctx, reason, detail)
		return nil, "", status.Error(codes.InvalidArgument, "头像格式或尺寸无效")
	}
	if len(content) == 0 {
		return reject(errtrace.AvatarEmpty)
	}
	if len(content) > maxAvatarBytes {
		return reject(errtrace.AvatarBytesLimit)
	}
	select {
	case avatarDecoder <- struct{}{}:
		// 失败和取消也要释放解码名额。
		defer func() { <-avatarDecoder }()
	case <-ctx.Done():
		errtrace.RecordFailure(ctx, errtrace.AvatarDecodeCanceled, detail)
		return nil, "", status.FromContextError(ctx.Err()).Err()
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(content))
	if format != "jpeg" && format != "png" && format != "webp" {
		return reject(errtrace.AvatarFormatUnsupported)
	}
	detail.Format = format
	if err != nil {
		return reject(errtrace.AvatarHeaderInvalid)
	}
	detail.Width, detail.Height = int64(cfg.Width), int64(cfg.Height)
	detail.Pixels = detail.Width * detail.Height
	if cfg.Width < 1 || cfg.Width > maxAvatarSide || cfg.Height < 1 || cfg.Height > maxAvatarSide {
		return reject(errtrace.AvatarSideLimit)
	}
	if detail.Pixels > maxAvatarPixels {
		return reject(errtrace.AvatarPixelLimit)
	}
	switch format {
	case "png":
		if !bytes.HasSuffix(content, []byte("\x00\x00\x00\x00IEND\xae\x42\x60\x82")) {
			return reject(errtrace.AvatarPNGTail)
		}
	case "webp":
		if !validWebPFrame(content, cfg) {
			return reject(errtrace.AvatarWebPFrame)
		}
	}
	var img image.Image
	actual := format
	if format == "jpeg" {
		// 直接交给 JPEG 解码器，避免通用格式探测预读到主图以外的内容。
		reader := &jpegFrameReader{data: content}
		img, err = jpeg.Decode(reader)
		if !bytes.HasSuffix(content[:reader.offset], jpegEOI) {
			return reject(errtrace.AvatarJPEGTail)
		}
		content = content[:reader.offset:reader.offset]
	} else {
		img, actual, err = image.Decode(bytes.NewReader(content))
	}
	if err != nil {
		return reject(errtrace.AvatarDecodeFailed)
	}
	if actual != format || img.Bounds().Dx() != cfg.Width || img.Bounds().Dy() != cfg.Height {
		return reject(errtrace.AvatarDecodeMismatch)
	}
	return content, "image/" + format, nil
}

var jpegEOI = []byte{0xff, 0xd9}

// jpegFrameReader 按候选结束标记分段供 JPEG 解码器读取，避免内部缓冲预读主图后的附件。
type jpegFrameReader struct {
	data   []byte
	offset int
	end    int
}

// Read 只在上一段耗尽后搜索下一段，跨缓冲区也不重复扫描。若标记位于缩略图或
// 元数据内，解码器会继续索取下一段，只有正确解完主图才会在真正的结束标记处返回成功。
func (r *jpegFrameReader) Read(p []byte) (int, error) {
	if r.offset == len(r.data) {
		return 0, io.EOF
	}
	if r.offset == r.end {
		r.end = len(r.data)
		if i := bytes.Index(r.data[r.offset:], jpegEOI); i >= 0 {
			r.end = r.offset + i + len(jpegEOI)
		}
	}
	n := copy(p, r.data[r.offset:r.end])
	r.offset += n
	return n, nil
}

// validWebPFrame 扩展 WebP 的配置可能只给出画布大小，提前核对无损帧，防止解码时按更大尺寸分配内存。
func validWebPFrame(content []byte, cfg image.Config) bool {
	if len(content) < 12 || int(binary.LittleEndian.Uint32(content[4:8])) != len(content)-8 {
		return false
	}
	_, reader, err := riff.NewReader(bytes.NewReader(content))
	if err != nil {
		return false
	}
	for {
		id, _, chunk, err := reader.Next()
		if err != nil {
			return false
		}
		switch string(id[:]) {
		case "VP8 ":
			// 解码器会在分配有损帧之前核对它与画布的尺寸。
			return true
		case "VP8L":
			frame, err := vp8l.DecodeConfig(chunk)
			return err == nil && frame.Width == cfg.Width && frame.Height == cfg.Height
		}
	}
}
