package rhythmexecute

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// GetRhythmCatalog 只读取当前设备可使用的已发布目录，不触发指令。
func GetRhythmCatalog(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmCatalogQuery) (types.RhythmCatalog, error) {
	var empty types.RhythmCatalog
	access, err := grant(ctx, actor, req.Id)
	if err != nil {
		return empty, err
	}
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.GetRhythmCatalog(ctx, &rhythm.RhythmCatalogQuery{Access: access, DataVersion: req.DataVersion})
	if err != nil {
		return empty, err
	}
	if !validProtocol(v.GetProtocol()) || v.Version == "" {
		return empty, status.ErrUnavailable
	}
	out := types.RhythmCatalog{VersionId: strconv.FormatInt(v.VersionId, 10), Version: v.Version, Protocol: v.Protocol, Categories: make([]types.RhythmCatalogCategory, 0, len(v.Categories))}
	for _, c := range v.Categories {
		if len(c.GetModes()) == 0 {
			return empty, status.ErrUnavailable
		}
		cat := types.RhythmCatalogCategory{Id: strconv.FormatInt(c.Id, 10), Name: c.Name, NameEn: c.NameEn, Icon: media(c.Icon), Modes: make([]types.RhythmCatalogMode, 0, len(c.Modes))}
		for _, m := range c.Modes {
			if len(m.GetLevels()) == 0 {
				return empty, status.ErrUnavailable
			}
			mode := types.RhythmCatalogMode{Id: strconv.FormatInt(m.Id, 10), Name: m.Name, NameEn: m.NameEn, Icon: media(m.Icon), Background: media(m.Background), Levels: make([]types.RhythmCatalogLevel, 0, len(m.Levels))}
			for _, l := range m.Levels {
				level, err := catalogLevel(v.Protocol, l)
				if err != nil {
					return empty, err
				}
				mode.Levels = append(mode.Levels, level)
			}
			cat.Modes = append(cat.Modes, mode)
		}
		out.Categories = append(out.Categories, cat)
	}
	return out, nil
}

// media 只开放有效文件编号，隐藏历史路径和临时链接。
func media(raw string) string {
	if _, err := request.ParseID(raw); err != nil {
		return ""
	}
	return raw
}

// catalogLevel 按协议只返回当前设备实际需要的字段，禁止在缺少动态数据时回退静态参数。
func catalogLevel(protocol string, v *rhythm.RhythmCatalogLevel) (types.RhythmCatalogLevel, error) {
	if v.GetTotalMinutes() <= 0 {
		return types.RhythmCatalogLevel{}, status.ErrUnavailable
	}
	out := types.RhythmCatalogLevel{Id: strconv.FormatInt(v.Id, 10), Name: v.Name, NameEn: v.NameEn, TotalMinutes: v.TotalMinutes}
	if protocol == "09CA" {
		if v.PrescriptionNo < 1 || v.PrescriptionNo > 255 || v.PayloadHex == "" {
			return types.RhythmCatalogLevel{}, status.ErrUnavailable
		}
		out.PrescriptionNo = v.PrescriptionNo
		out.PayloadHex = v.PayloadHex
	} else {
		if v.StaticRate <= 0 {
			return types.RhythmCatalogLevel{}, status.ErrUnavailable
		}
		out.StaticRate = v.StaticRate
	}
	return out, nil
}
