package devicecatalog

import (
	"context"
	"strconv"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ListModels 分页查询型号，单独保留型号与产品的启停状态。
func ListModels(ctx context.Context, s *svc.ServiceContext, req *types.CatalogModelListRequest) (types.CatalogModelListData, error) {
	var out types.CatalogModelListData
	if !validList(req.Keyword, req.Page, req.PageSize) {
		return out, status.ErrBadRequest
	}
	in := &device.CatalogModelListRequest{
		Keyword: strings.TrimSpace(req.Keyword), Enabled: req.Enabled, Page: req.Page, PageSize: req.PageSize,
	}
	if req.ProductId != "" {
		id, err := request.ParseID(req.ProductId)
		if err != nil {
			return out, err
		}
		in.ProductId = &id
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ListModels(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Total < int64(len(reply.Items)) || len(reply.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total
	out.Items = make([]types.CatalogModelItem, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil {
			return types.CatalogModelListData{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.CatalogModelItem{
			Id: strconv.FormatInt(item.Id, 10), Code: item.Code, Name: item.Name, Enabled: item.Enabled,
			ProductId: strconv.FormatInt(item.ProductId, 10), ProductEnabled: item.ProductEnabled,
		})
	}
	return out, nil
}
