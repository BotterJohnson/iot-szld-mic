package logic

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	legacyInvalid     = status.Error(codes.InvalidArgument, "模式或处方参数无效")
	legacyDenied      = status.Error(codes.PermissionDenied, "缺少律动目录操作人")
	legacyUnavailable = status.Error(codes.Unavailable, "模式或处方服务不可用")
)

// legacyError 对外只返回业务分类，保护素材、数据库错误和原始请求参数。
func legacyError(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, model.ErrLegacyGroup):
		return status.Error(codes.FailedPrecondition, "处方分类不可用")
	case errors.Is(err, sql.ErrNoRows):
		return status.Error(codes.NotFound, "模式或处方记录不存在")
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return status.FromContextError(err).Err()
	case errors.As(err, &pg) && pg.Code == "23505":
		return status.Error(codes.AlreadyExists, "编码已被占用")
	default:
		return legacyUnavailable
	}
}

// legacyText 按字符数校验文本，排除控制字符与无效编码。
func legacyText(s string, n int) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= n && strings.IndexFunc(s, unicode.IsControl) < 0
}

// legacyMedia 历史迁移的路径或临时链接不可向管理端回传，只允许十进制文件主键。
func legacyMedia(raw string) string {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || strconv.FormatInt(id, 10) != raw {
		return ""
	}
	return raw
}

// legacyList 在同一只读快照统计与分页，输出时才对缺少的英文名使用中文。
func legacyList(ctx context.Context, s *svc.ServiceContext, kind model.LegacyKind, f model.LegacyFilter) ([]model.LegacyEntry, int64, error) {
	if f.Page < 1 || f.PageSize < 1 || f.PageSize > 100 || !legacyText(f.Keyword, 128) {
		return nil, 0, legacyInvalid
	}
	if s == nil || s.DB == nil {
		return nil, 0, legacyUnavailable
	}
	f.Keyword = strings.TrimSpace(f.Keyword)
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, 0, legacyError(err)
	}
	defer tx.Rollback()
	rows, n, err := model.LegacyList(ctx, tx, kind, f)
	if err != nil {
		return nil, 0, legacyError(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, legacyError(err)
	}
	for i := range rows {
		r := &rows[i]
		if strings.TrimSpace(r.NameEn) == "" {
			r.NameEn = r.Name
		}
		r.Icon = legacyMedia(r.Icon)
		r.Animation = legacyMedia(r.Animation)
	}
	return rows, n, nil
}

// legacyInput 完整修改时保留数值缺省状态，未提供的可选名称和素材会清空。
type legacyInput struct {
	code, name, nameEn, icon, animation, color string
	enabled                                    *bool
	sortOrder, protocolValue, rate, duration   *int32
	groupID                                    *int64
}

// entry 处方的模式与频率直接使用独立目录原值，不允许无意间丢失显式零值。
func (in legacyInput) entry(kind model.LegacyKind, create bool) (model.LegacyEntry, error) {
	v := model.LegacyEntry{Code: strings.TrimSpace(in.code), Name: strings.TrimSpace(in.name), NameEn: strings.TrimSpace(in.nameEn), Color: strings.TrimSpace(in.color), Icon: in.icon, Animation: in.animation, Rate: in.rate, GroupID: in.groupID}
	if create && (v.Code == "" || !legacyText(v.Code, 64)) || v.Name == "" || !legacyText(v.Name, 128) || !legacyText(v.NameEn, 160) || !legacyText(v.Color, 64) || in.enabled == nil || in.sortOrder == nil || in.rate != nil && *in.rate < 0 {
		return v, legacyInvalid
	}
	v.Enabled = *in.enabled
	v.SortOrder = *in.sortOrder
	if kind == model.LegacyRx && in.groupID == nil {
		return v, legacyInvalid
	}
	if kind != model.LegacyGroup {
		if in.protocolValue == nil || *in.protocolValue < 0 || in.duration == nil || *in.duration <= 0 || in.rate == nil {
			return v, legacyInvalid
		}
		v.ProtocolValue = *in.protocolValue
		v.DurationMinutes = *in.duration
	}
	return v, nil
}

// legacySave 将远端媒体核验放在数据库事务之前，避免跨服务等待时长时间持有行锁。
func legacySave(ctx context.Context, s *svc.ServiceContext, kind model.LegacyKind, id *int64, in legacyInput) (*pb.LegacySaved, error) {
	v, err := in.entry(kind, id == nil)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, legacyUnavailable
	}
	if err := s.ValidateRhythmRefs(ctx, nil, nil, []string{v.Icon, v.Animation}); err != nil {
		return nil, err
	}
	if s.DB == nil {
		return nil, legacyUnavailable
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, legacyError(err)
	}
	defer tx.Rollback()
	saved, changed, err := model.LegacySave(ctx, tx, kind, id, v)
	if err != nil {
		return nil, legacyError(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, legacyError(err)
	}
	return &pb.LegacySaved{Id: saved, ChangedFields: changed}, nil
}
