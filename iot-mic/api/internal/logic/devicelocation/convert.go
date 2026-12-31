package devicelocation

import (
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// locationID 对于未配置策略的设备省略策略主键，历史零值仍按字符串保留。
func locationID(id *int64) *string {
	if id == nil {
		return nil
	}
	text := strconv.FormatInt(*id, 10)
	return &text
}

// toLocationPolicy 组装定位策略及北京时间当月已发起调用数。
func toLocationPolicy(in *device.LocationPolicy) types.LocationPolicy {
	out := types.LocationPolicy{Id: strconv.FormatInt(in.Id, 10),
		Name:            in.Name,
		Enabled:         in.Enabled,
		QueryMode:       in.QueryMode,
		IntervalDays:    in.IntervalDays,
		MaxIntervalDays: in.MaxIntervalDays,
		MonthlyLimit:    in.MonthlyLimit,
		MonthlyUsed:     in.MonthlyUsed}
	return out
}

// toLocationSaved 组装操作目标主键。
func toLocationSaved(in *device.LocationSaved) types.LocationSaved {
	out := types.LocationSaved{Id: strconv.FormatInt(in.Id, 10)}
	return out
}

// toLocationSetting 组装单机策略与开关，未配置时无策略主键。
func toLocationSetting(in *device.LocationSetting) types.LocationSetting {
	out := types.LocationSetting{DeviceId: strconv.FormatInt(in.DeviceId, 10),
		PolicyId:      locationID(in.PolicyId),
		Enabled:       in.Enabled,
		PolicyEnabled: in.PolicyEnabled,
		NextAt:        in.NextAt}
	return out
}

// toLocationTask 组装手动或自动任务的进度、失败原因及时间。
func toLocationTask(in *device.LocationTask) types.LocationTask {
	out := types.LocationTask{Id: strconv.FormatInt(in.Id, 10),
		DeviceId:    strconv.FormatInt(in.DeviceId, 10),
		RequestId:   in.RequestId,
		Source:      in.Source,
		PolicyId:    locationID(in.PolicyId),
		ScheduledAt: in.ScheduledAt,
		StartedAt:   in.StartedAt,
		FinishedAt:  in.FinishedAt,
		Status:      in.Status,
		Reason:      in.Reason}
	return out
}

// toLocationDay 组装北京时间自然日实际成功数、失败数、待确认数与计划数。
func toLocationDay(in *device.LocationDay) types.LocationDay {
	out := types.LocationDay{Date: in.Date,
		Success: in.Success,
		Failed:  in.Failed,
		Pending: in.Pending,
		Planned: in.Planned}
	return out
}

// toLocationPoint 组装实际定位的坐标、精度和时间。
func toLocationPoint(in *device.LocationPoint) types.LocationPoint {
	out := types.LocationPoint{Id: strconv.FormatInt(in.Id, 10),
		Longitude:        in.Longitude,
		Latitude:         in.Latitude,
		CoordinateSystem: in.CoordinateSystem,
		AccuracyM:        in.AccuracyM,
		LocatedAt:        in.LocatedAt,
		Province:         in.Province,
		City:             in.City,
		District:         in.District,
		Address:          in.Address}
	return out
}

// toLocationLatest 组装单机最新定位，未定位时不返回定位点。
func toLocationLatest(in *device.LocationLatest) types.LocationLatest {
	out := types.LocationLatest{DeviceId: strconv.FormatInt(in.DeviceId, 10)}
	if in.Point != nil {
		point := toLocationPoint(in.Point)
		out.Point = &point
	}
	return out
}

// toLocationReview 组装两次定位的距离、精度与人工复核结论。
func toLocationReview(in *device.LocationReview) types.LocationReview {
	out := types.LocationReview{Id: strconv.FormatInt(in.Id, 10),
		DeviceId:   strconv.FormatInt(in.DeviceId, 10),
		Previous:   toLocationPoint(in.Previous),
		Current:    toLocationPoint(in.Current),
		DistanceM:  in.DistanceM,
		Status:     in.Status,
		ReviewedAt: in.ReviewedAt,
		Note:       in.Note}
	return out
}
