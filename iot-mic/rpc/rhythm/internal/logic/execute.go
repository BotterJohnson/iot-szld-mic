package logic

import (
	"context"
	"database/sql"
	"encoding/hex"
	"regexp"
	"slices"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	rhythmRequestID   = regexp.MustCompile(`^[a-zA-Z0-9_:.-]{1,100}$`)
	rhythmUnavailable = status.Error(codes.Unavailable, "设备律动服务暂不可用")
	rhythmBadLevel    = status.Error(codes.FailedPrecondition, "档位数据无效或设备不适用")
)

// deviceGrant 仅转发本次动作覆盖的单台设备，不能借用全局目录维护权限。
func deviceGrant(g *pb.RhythmDeviceGrant) *device.DeviceAccess {
	return &device.DeviceAccess{ActorId: g.ActorId, Scopes: []*device.GrantDeviceScope{{DeviceIds: []int64{*g.DeviceId}}}}
}

// rhythmProfile 在读取任何版本内容前向设备服务核对设备与有效能力。
func rhythmProfile(ctx context.Context, s *svc.ServiceContext, g *pb.RhythmDeviceGrant) (*device.RhythmDeviceProfile, error) {
	if !g.GetGranted() || g.GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "缺少设备授权")
	}
	if g.DeviceId == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少设备主键")
	}
	if s == nil || s.Device == nil {
		return nil, rhythmUnavailable
	}
	p, err := s.Device.GetRhythmDevice(ctx, &device.RhythmDeviceRequest{Access: deviceGrant(g), DeviceId: g.DeviceId})
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, rhythmUnavailable
	}
	return p, nil
}

// protocolFor 设备具备动态能力时单段也按处方发送，传输失败不改变所选协议。
func protocolFor(p *device.RhythmDeviceProfile) string {
	if slices.Contains(p.Capabilities, "dynamic_frequency") {
		return "09CA"
	}
	return "09C6"
}

// catalogLevel 复核分段、时长和视图编码，只保留所选协议要求的数据。
func catalogLevel(level *pb.RhythmLevelView, protocol string) (*pb.RhythmCatalogLevel, error) {
	checked := model.CheckRhythmLevel(level.GetStaticRate(), level.GetSegments())
	if !checked.Valid || checked.TotalMinutes != level.TotalMinutes {
		return nil, rhythmBadLevel
	}
	out := &pb.RhythmCatalogLevel{Id: level.Id, Name: level.Name, NameEn: level.NameEn, TotalMinutes: level.TotalMinutes}
	if protocol == "09C6" {
		out.StaticRate = level.StaticRate
		return out, nil
	}
	number := int32((level.Id%255+254)%255 + 1)
	data := []byte{byte(number), 1, byte(len(level.Segments))}
	for _, seg := range level.Segments {
		data = append(data, byte(seg.RateTenths), byte(seg.DurationMinutes))
	}
	if protocol != "09CA" || number != level.PrescriptionNo || strings.ToUpper(hex.EncodeToString(data)) != level.PayloadHex {
		return nil, rhythmBadLevel
	}
	out.PrescriptionNo, out.PayloadHex = number, level.PayloadHex
	return out, nil
}

// catalogForDevice 筛掉不适用模式和空分类，读目录不预留任务、不返回执行结果。
func catalogForDevice(ctx context.Context, tx *sql.Tx, cache *redis.Client, p *device.RhythmDeviceProfile, version string) (*pb.RhythmCatalog, error) {
	v, err := model.SelectPublished(ctx, tx, cache, version)
	if err != nil {
		return nil, err
	}
	out := &pb.RhythmCatalog{VersionId: v.Id, Version: v.Version, Protocol: protocolFor(p)}
	for _, c := range v.Categories {
		cat := &pb.RhythmCatalogCategory{Id: c.Id, Name: c.Name, NameEn: c.NameEn, Icon: legacyMedia(c.Icon)}
		for _, m := range c.Modes {
			if !model.RhythmFit(m, p.ModelId, p.Capabilities) {
				continue
			}
			mode := &pb.RhythmCatalogMode{Id: m.Id, Name: m.Name, NameEn: m.NameEn, Icon: legacyMedia(m.Icon), Background: legacyMedia(m.Background)}
			for _, level := range m.Levels {
				item, err := catalogLevel(level, out.Protocol)
				if err != nil {
					return nil, err
				}
				mode.Levels = append(mode.Levels, item)
			}
			cat.Modes = append(cat.Modes, mode)
		}
		if len(cat.Modes) > 0 {
			out.Categories = append(out.Categories, cat)
		}
	}
	return out, nil
}

// publishedLevel 仅在所选版本的模式下查找档位，不接受独立模式或二级处方主键。
func publishedLevel(v *pb.RhythmVersionDetail, id int64, p *device.RhythmDeviceProfile) (*pb.RhythmModeView, *pb.RhythmCatalogLevel, error) {
	for _, c := range v.Categories {
		for _, m := range c.Modes {
			for _, level := range m.Levels {
				if level.Id != id {
					continue
				}
				if !model.RhythmFit(m, p.ModelId, p.Capabilities) {
					return nil, nil, rhythmBadLevel
				}
				item, err := catalogLevel(level, protocolFor(p))
				return m, item, err
			}
		}
	}
	return nil, nil, status.Error(codes.NotFound, "所选版本中不存在该档位")
}

// dispatchPublished 从库内冻结档位生成指令，设备服务用同一请求号先持久化再分派。
func dispatchPublished(ctx context.Context, tx *sql.Tx, client device.Device, p *device.RhythmDeviceProfile, in *pb.RhythmSendRequest) (*pb.RhythmCommand, error) {
	v, err := model.SelectForDispatch(ctx, tx, in.DataVersion, *in.VersionId)
	if err != nil {
		return nil, err
	}
	mode, item, err := publishedLevel(v, *in.LevelId, p)
	if err != nil {
		return nil, err
	}
	req := &device.RhythmDispatchRequest{
		Access: deviceGrant(in.Access), DeviceId: in.Access.DeviceId, VersionId: in.VersionId, LevelId: in.LevelId, RequestId: in.RequestId,
		ExpectedModelId: p.ModelId, ExpectedCapabilities: p.Capabilities, ModelIds: mode.ModelIds, RequiredCapabilities: mode.Capabilities,
		Protocol: protocolFor(p), StaticRate: item.StaticRate, TotalMinutes: item.TotalMinutes, PrescriptionNo: item.PrescriptionNo, PayloadHex: item.PayloadHex,
	}
	result, err := client.DispatchRhythmLevel(ctx, req)
	if err != nil {
		return nil, err
	}
	if result.GetRequestId() != in.RequestId || result.GetId() <= 0 {
		return nil, rhythmUnavailable
	}
	switch result.Status {
	case "queued", "sent", "ack", "timeout", "failed":
		return &pb.RhythmCommand{Id: result.Id, RequestId: result.RequestId, Status: result.Status, Protocol: req.Protocol}, nil
	default:
		return nil, rhythmUnavailable
	}
}
