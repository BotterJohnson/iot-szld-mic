package devicecatalog

import (
	"context"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ListHardware 分页查询硬件码，保留显式停用筛选条件。
func ListHardware(ctx context.Context, s *svc.ServiceContext, req *types.CatalogListRequest) (types.CatalogListData, error) {
	var out types.CatalogListData
	if !validList(req.Keyword, req.Page, req.PageSize) {
		return out, status.ErrBadRequest
	}
	in := &device.CatalogListRequest{
		Keyword: strings.TrimSpace(req.Keyword), Enabled: req.Enabled, Page: req.Page, PageSize: req.PageSize,
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ListHardware(ctx, in)
	return listData(reply, req.PageSize, err)
}
