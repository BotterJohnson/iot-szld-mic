package model

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Settings 限定一个平台事务，列表与总数使用同一快照。
type Settings struct{ Tx *sql.Tx }

var (
	badSetting     = status.Error(codes.InvalidArgument, "字典或参数输入无效")
	disabledParent = status.Error(codes.FailedPrecondition, "上级分类已停用")
	settingCode    = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,63}$`)
	settingColor   = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	settingIcon    = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
	// 参数键值受白名单约束，名称、描述和分组也不得借用来存放凭据。
	settingSecret = regexp.MustCompile(`(?i)pass(word|wd)|pwd|token|secret|bearer|api[._ -]?key|private[._ -]?key|access[._ -]?key|authorization|://[^ /]+:[^ /]+@|密码|口令|私钥|密钥|令牌|凭据|验证码`)
)

// settingText 拒绝控制字符、无效编码和过长文本；必填字段不能留空。
func settingText(s string, max int, required bool) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= max && strings.IndexFunc(s, unicode.IsControl) < 0 && (!required || strings.TrimSpace(s) != "")
}

// settingPage 检索词按字面子串匹配，分页大小与网关契约保持一致。
func settingPage(page, size int32, keyword string) bool {
	return page > 0 && size > 0 && size <= 100 && settingText(keyword, 128, false)
}

// settingScanner 统一读取单行和结果集中的一条记录。
type settingScanner interface {
	// Scan 只使用编译期声明的列目标。
	Scan(...any) error
}

// readSettings 统一执行分页，筛选和排序只允许由查询方法给出固定 SQL。
func readSettings[T any](ctx context.Context, tx *sql.Tx, columns, source, order string, args []any, page, size int32, scan func(settingScanner) (*T, error)) ([]*T, int64, error) {
	var total int64
	if err := tx.QueryRowContext(ctx, "SELECT count(*)"+source, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := "SELECT " + columns + source + " ORDER BY " + order + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	rows, err := tx.QueryContext(ctx, query, append(args, size, int64(page-1)*int64(size))...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []*T
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, v)
	}
	return items, total, rows.Err()
}

// noteChange 审计只关心实际变化的字段名，重复提交不更新修改人或时间。
func noteChange(saved *pb.SettingSaved, field string, different bool) {
	if different {
		saved.ChangedFields = append(saved.ChangedFields, field)
	}
}

// settingParent 标识结构相同的字典类型和配置分组，表名不接受请求输入。
type settingParent int

const (
	dictParent settingParent = iota
	configParent
)

// table 只映射平台的两个固定上级表。
func (p settingParent) table() string {
	if p == configParent {
		return "platform.sys_config_group"
	}
	return "platform.sys_dict_type"
}

// requireParent 持有上级共享锁直到写入完成，禁止创建或启用指向已停用上级的关联。
func (s Settings) requireParent(ctx context.Context, p settingParent, id int64) error {
	var enabled bool
	if err := s.Tx.QueryRowContext(ctx, "SELECT enabled FROM "+p.table()+" WHERE id=$1 FOR SHARE", id).Scan(&enabled); err != nil {
		return err
	}
	if !enabled {
		return disabledParent
	}
	return nil
}

// parentValues 保存类型和分组共用的字段，新增时才接收稳定编码。
type parentValues struct {
	code, name, description string
	order                   *int32
	enabled                 *bool
}

// saveParent 只允许新增时指定编码；修改时先锁定目标再计算修改字段。
func (s Settings) saveParent(ctx context.Context, p settingParent, actor int64, id *int64, v parentValues) (*pb.SettingSaved, error) {
	if id == nil && !settingCode.MatchString(v.code) || !settingText(v.name, 100, true) || !settingText(v.description, 500, false) || v.order == nil || v.enabled == nil {
		return nil, badSetting
	}
	if p == configParent && (settingSecret.MatchString(v.code) || settingSecret.MatchString(v.name) || settingSecret.MatchString(v.description)) {
		return nil, badSetting
	}
	saved := &pb.SettingSaved{}
	if id == nil {
		saved.Id = idgen.Platform()
		saved.ChangedFields = []string{"code", "name", "sort_order", "enabled"}
		noteChange(saved, "description", v.description != "")
		_, err := s.Tx.ExecContext(ctx, "INSERT INTO "+p.table()+`(id,code,name,description,sort_order,enabled,created_by,updated_by)
 VALUES ($1,$2,$3,nullif($4,''),$5,$6,$7,$7)`, saved.Id, v.code, v.name, v.description, *v.order, *v.enabled, actor)
		return saved, err
	}
	var name, desc string
	var order int32
	var enabled bool
	if err := s.Tx.QueryRowContext(ctx, "SELECT name,coalesce(description,''),sort_order,enabled FROM "+p.table()+" WHERE id=$1 FOR UPDATE", *id).Scan(&name, &desc, &order, &enabled); err != nil {
		return nil, err
	}
	saved.Id = *id
	noteChange(saved, "name", name != v.name)
	noteChange(saved, "description", desc != v.description)
	noteChange(saved, "sort_order", order != *v.order)
	noteChange(saved, "enabled", enabled != *v.enabled)
	if len(saved.ChangedFields) == 0 {
		return saved, nil
	}
	_, err := s.Tx.ExecContext(ctx, "UPDATE "+p.table()+` SET name=$2,description=nullif($3,''),sort_order=$4,enabled=$5,updated_by=$6,updated_at=statement_timestamp() WHERE id=$1`, *id, v.name, v.description, *v.order, *v.enabled, actor)
	return saved, err
}

// listParents 根据固定表名分页检索，关键字允许普通百分号和下划线。
func listParents[T any](s Settings, ctx context.Context, p settingParent, in *pb.SettingPage, scan func(settingScanner) (*T, error)) ([]*T, int64, error) {
	if !settingPage(in.Page, in.PageSize, in.Keyword) {
		return nil, 0, badSetting
	}
	source := " FROM " + p.table() + ` WHERE ($1::boolean IS NULL OR enabled=$1)
 AND ($2::text='' OR strpos(lower(code),lower($2))>0 OR strpos(lower(name),lower($2))>0)`
	return readSettings(ctx, s.Tx, "id,code,name,coalesce(description,''),sort_order,enabled", source, "sort_order,id", []any{in.Enabled, strings.TrimSpace(in.Keyword)}, in.Page, in.PageSize, scan)
}

// ListDictTypes 按顺序和主键返回字典类型。
func (s Settings) ListDictTypes(ctx context.Context, in *pb.SettingPage) (*pb.SettingDictTypeList, error) {
	// 按固定列读取字典类型，保留停用记录。
	items, total, err := listParents(s, ctx, dictParent, in, func(row settingScanner) (*pb.SettingDictType, error) {
		v := &pb.SettingDictType{}
		err := row.Scan(&v.Id, &v.Code, &v.Name, &v.Description, &v.SortOrder, &v.Enabled)
		return v, err
	})
	return &pb.SettingDictTypeList{Total: total, Items: items}, err
}

// CreateDictType 提交字典类型及稳定编码。
func (s Settings) CreateDictType(ctx context.Context, in *pb.NewDictType) (*pb.SettingSaved, error) {
	return s.saveParent(ctx, dictParent, in.ActorId, nil, parentValues{code: in.Code, name: in.Name, description: in.Description, order: in.SortOrder, enabled: in.Enabled})
}

// UpdateDictType 保留字典类型编码并按主键更新。
func (s Settings) UpdateDictType(ctx context.Context, in *pb.EditDictType) (*pb.SettingSaved, error) {
	if in.Id == nil {
		return nil, badSetting
	}
	return s.saveParent(ctx, dictParent, in.ActorId, in.Id, parentValues{name: in.Name, description: in.Description, order: in.SortOrder, enabled: in.Enabled})
}

// ListConfigGroups 按顺序和主键返回参数分组。
func (s Settings) ListConfigGroups(ctx context.Context, in *pb.SettingPage) (*pb.SettingConfigGroupList, error) {
	// 按固定列读取参数分组，保留停用记录。
	items, total, err := listParents(s, ctx, configParent, in, func(row settingScanner) (*pb.SettingConfigGroup, error) {
		v := &pb.SettingConfigGroup{}
		err := row.Scan(&v.Id, &v.Code, &v.Name, &v.Description, &v.SortOrder, &v.Enabled)
		return v, err
	})
	return &pb.SettingConfigGroupList{Total: total, Items: items}, err
}

// CreateConfigGroup 提交参数分组及稳定编码。
func (s Settings) CreateConfigGroup(ctx context.Context, in *pb.NewConfigGroup) (*pb.SettingSaved, error) {
	return s.saveParent(ctx, configParent, in.ActorId, nil, parentValues{code: in.Code, name: in.Name, description: in.Description, order: in.SortOrder, enabled: in.Enabled})
}

// UpdateConfigGroup 保留参数分组编码并按主键更新。
func (s Settings) UpdateConfigGroup(ctx context.Context, in *pb.EditConfigGroup) (*pb.SettingSaved, error) {
	if in.Id == nil {
		return nil, badSetting
	}
	return s.saveParent(ctx, configParent, in.ActorId, in.Id, parentValues{name: in.Name, description: in.Description, order: in.SortOrder, enabled: in.Enabled})
}
