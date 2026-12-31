package svc

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

// referenceDevice 仅认可输入中明确存在的型号和能力。
type referenceDevice struct{ device.Device }

// ValidateRhythmReferences 校验设备侧收到主键原值和稳定编码。
func (referenceDevice) ValidateRhythmReferences(_ context.Context, in *device.RhythmReferences, _ ...grpc.CallOption) (*device.RhythmReferenceState, error) {
	return &device.RhythmReferenceState{Valid: len(in.ModelIds) == 1 && in.ModelIds[0] == -1 && len(in.Capabilities) == 1 && in.Capabilities[0] == "dynamic_frequency"}, nil
}

// referenceFiles 保留零主键的合成媒体核验服务。
type referenceFiles struct{ platform.Platform }

// ValidateRhythmMedia 不允许传入重复文件或未验证的主键。
func (referenceFiles) ValidateRhythmMedia(_ context.Context, in *platform.RhythmMediaQuery, _ ...grpc.CallOption) (*platform.RhythmMediaState, error) {
	return &platform.RhythmMediaState{Valid: len(in.FileIds) == 1 && in.FileIds[0] == 0}, nil
}

// TestRhythmReferences 按用途验证引用，空集合不依赖下游，错误不泄露外部地址。
func TestRhythmReferences(t *testing.T) {
	s := &ServiceContext{}
	ctx := t.Context()
	if s.ValidateRhythmRefs(ctx, nil, nil, []string{""}) != nil {
		t.Fatal("空集合不应触发依赖")
	}
	if status.Code(s.ValidateRhythmRefs(ctx, []int64{1}, nil, nil)) != codes.Unavailable {
		t.Fatal("依赖离线必须拒绝")
	}
	s.Device = referenceDevice{}
	s.Platform = referenceFiles{}
	if err := s.ValidateRhythmRefs(ctx, []int64{-1, -1}, []string{"dynamic_frequency", "dynamic_frequency"}, []string{"0", "0", ""}); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"https://example.invalid/secret", "01", " 1", "-0"} {
		if status.Code(s.ValidateRhythmRefs(ctx, nil, nil, []string{raw})) != codes.InvalidArgument {
			t.Fatal("非法媒体引用未拒绝")
		}
	}
	if status.Code(s.ValidateRhythmRefs(ctx, nil, nil, []string{"12"})) != codes.FailedPrecondition {
		t.Fatal("无效文件被接受")
	}
	if status.Code(s.ValidateRhythmRefs(ctx, []int64{1}, nil, nil)) != codes.FailedPrecondition {
		t.Fatal("无效型号被接受")
	}
}
