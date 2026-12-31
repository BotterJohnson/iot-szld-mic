package logic

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// 硬件协议码按 ASCII 十六进制文本解释，不能当整数、客户端类型或型号处理。
var hardwareCode = regexp.MustCompile("^[0-9a-fA-F]{4}$")

// catalogError 保留冲突、资源缺失和调用中断的区别，不返回 SQL 或用户输入。
func catalogError(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, model.ErrProductUnavailable):
		return status.Error(codes.FailedPrecondition, "所属产品不可用")
	case errors.Is(err, sql.ErrNoRows):
		return status.Error(codes.NotFound, "目录项不存在")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "目录操作超时")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "目录操作已取消")
	case errors.As(err, &pg) && pg.Code == "23505":
		return status.Error(codes.AlreadyExists, "目录项已存在")
	default:
		return status.Error(codes.Unavailable, "目录服务暂不可用")
	}
}

// validCatalogText 在去除首尾空白后按数据库字符上限校验，拒绝控制字符。
func validCatalogText(value string, limit int) bool {
	return value != "" && utf8.ValidString(value) && utf8.RuneCountInString(value) <= limit &&
		strings.IndexFunc(value, unicode.IsControl) == -1
}

// catalogPage 统一校验查询边界，具体 RPC 固定目录类别，只有型号能指定产品。
func catalogPage(ctx context.Context, store model.Catalog, kind model.CatalogKind, keyword string, enabled *bool, productID *int64, page, size int32) ([]model.CatalogItem, int64, error) {
	if page < 1 || size < 1 || size > 100 || keyword != "" && !validCatalogText(keyword, 128) {
		return nil, 0, status.Error(codes.InvalidArgument, "目录查询参数错误")
	}
	items, total, err := store.List(ctx, kind, strings.TrimSpace(keyword), enabled, productID, page, size)
	if err != nil {
		return nil, 0, catalogError(err)
	}
	return items, total, nil
}

// listCatalog 将没有父级的产品和硬件映射为相同的分页结构。
func listCatalog(ctx context.Context, store model.Catalog, kind model.CatalogKind, in *pb.CatalogListRequest) (*pb.CatalogListResponse, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少目录查询参数")
	}
	items, total, err := catalogPage(ctx, store, kind, in.Keyword, in.Enabled, nil, in.Page, in.PageSize)
	if err != nil {
		return nil, err
	}
	out := &pb.CatalogListResponse{Total: total}
	for _, item := range items {
		out.Items = append(out.Items, &pb.CatalogItem{Id: item.ID, Code: item.Code, Name: item.Name, Enabled: item.Enabled})
	}
	return out, nil
}

// createCatalog 创建时生成一次稳定主键，型号的产品和所有目录的启用状态都必须显式指定。
func createCatalog(ctx context.Context, store model.Catalog, kind model.CatalogKind, code, name string, enabled *bool, productID *int64) (*pb.CatalogWriteResponse, error) {
	code, name = strings.TrimSpace(code), strings.TrimSpace(name)
	if enabled == nil || !validCatalogText(code, 64) || !validCatalogText(name, 100) || kind == model.ModelKind && productID == nil {
		return nil, status.Error(codes.InvalidArgument, "目录创建参数错误")
	}
	if kind == model.HardwareKind {
		if !hardwareCode.MatchString(code) {
			return nil, status.Error(codes.InvalidArgument, "硬件码须为四位十六进制文本")
		}
		code = strings.ToUpper(code)
	}
	item := model.CatalogItem{ID: idgen.Device(), Code: code, Name: name, Enabled: *enabled, ProductID: productID}
	if err := store.Create(ctx, kind, item); err != nil {
		return nil, catalogError(err)
	}
	fields := []string{"code", "name", "enabled"}
	if kind == model.ModelKind {
		fields = append(fields, "product_id")
	}
	return &pb.CatalogWriteResponse{Id: item.ID, ChangedFields: fields}, nil
}

// updateCatalog 编辑时保留原编码，交由存储层按同一快照返回实际变更项。
func updateCatalog(ctx context.Context, store model.Catalog, kind model.CatalogKind, id *int64, name string, productID *int64) (*pb.CatalogWriteResponse, error) {
	name = strings.TrimSpace(name)
	if id == nil || !validCatalogText(name, 100) || kind == model.ModelKind && productID == nil {
		return nil, status.Error(codes.InvalidArgument, "目录编辑参数错误")
	}
	fields, err := store.Update(ctx, kind, *id, name, productID)
	if err != nil {
		return nil, catalogError(err)
	}
	return &pb.CatalogWriteResponse{Id: *id, ChangedFields: fields}, nil
}

// setCatalogStatus 显式设置目标开关，重复请求不翻转状态或产生虚假的字段变更。
func setCatalogStatus(ctx context.Context, store model.Catalog, kind model.CatalogKind, in *pb.CatalogStatusRequest) (*pb.CatalogWriteResponse, error) {
	if in == nil || in.Id == nil || in.Enabled == nil {
		return nil, status.Error(codes.InvalidArgument, "目录启停参数错误")
	}
	fields, err := store.SetEnabled(ctx, kind, *in.Id, *in.Enabled)
	if err != nil {
		return nil, catalogError(err)
	}
	return &pb.CatalogWriteResponse{Id: *in.Id, ChangedFields: fields}, nil
}
