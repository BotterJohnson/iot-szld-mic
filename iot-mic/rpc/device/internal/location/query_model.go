package location

import (
	"context"
	"database/sql"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ListLocationTasks 只在本次有权访问的设备内按原请求号检索，未返回结果的任务保留空结束时间。
func (s *Service) ListLocationTasks(ctx context.Context, in *pb.LocationTaskQuery) (*pb.LocationTasks, error) {
	if !model.CanAccess(in.GetAccess(), in.GetId()) {
		return nil, errNotFound
	}
	if !validPage(in.Page, in.PageSize) || len(in.RequestId) > 128 || strings.ContainsAny(in.RequestId, "\x00\r\n") {
		return nil, errBadRequest
	}
	result := &pb.LocationTasks{}
	// 先限定单台设备，再统计与分页。
	err := s.snapshot(ctx, func(tx *sql.Tx) error {
		const filter = ` FROM device.location_task WHERE device_id=$1 AND ($2::text='' OR request_id=$2)`
		if err := tx.QueryRowContext(ctx, "SELECT count(*)"+filter, in.Id, in.RequestId).Scan(&result.Total); err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, "SELECT "+taskFields+filter+` ORDER BY scheduled_at DESC,id DESC LIMIT $3 OFFSET $4`, in.Id, in.RequestId, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			item := &pb.LocationTask{}
			if err = scanTask(rows, item); err != nil {
				return err
			}
			result.Items = append(result.Items, item)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, classify(err)
	}
	return result, nil
}

// GetLocationCalendar 定位按发生日统计，失败和未决请求按计划日统计，未来计划只应用于双开关生效的设备。
func (s *Service) GetLocationCalendar(ctx context.Context, in *pb.LocationDevice) (*pb.LocationCalendar, error) {
	if !model.CanAccess(in.GetAccess(), in.GetId()) {
		return nil, errNotFound
	}
	now := time.Now().In(beijing)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, beijing)
	start, end := today.AddDate(0, 0, -45), today.AddDate(0, 0, 45)
	result := &pb.LocationCalendar{Today: today.Format(time.DateOnly), Days: make([]*pb.LocationDay, 90)}
	for i := range result.Days {
		result.Days[i] = &pb.LocationDay{Date: start.AddDate(0, 0, i).Format(time.DateOnly)}
	}
	// 有实际记录时优先统计定位证据。计划不是成功证据，已过期计划也不会补成成功数。
	err := s.snapshot(ctx, func(tx *sql.Tx) error {
		var next *time.Time
		var interval *int32
		var active bool
		if err := tx.QueryRowContext(ctx, `SELECT s.next_at,p.interval_days,coalesce(s.enabled AND p.enabled AND p.monthly_limit>0,false)
 FROM device.device d LEFT JOIN device.location_setting s ON s.device_id=d.id LEFT JOIN device.location_policy p ON p.id=s.policy_id WHERE d.id=$1`, in.Id).Scan(&next, &interval, &active); err != nil {
			return err
		}
		if active && next != nil && interval != nil {
			for at := nextSchedule(*next, now, *interval); at.Before(end); at = at.AddDate(0, 0, int(*interval)) {
				if at.Before(today.AddDate(0, 0, 1)) {
					continue
				}
				idx := int(at.Sub(start) / (24 * time.Hour))
				result.Days[idx].Planned++
			}
		}
		rows, err := tx.QueryContext(ctx, `WITH actual AS (
 SELECT located_at AS at,'success' AS outcome FROM device.location_fix WHERE device_id=$1 AND located_at>=$2 AND located_at<=$3
 UNION ALL
 SELECT scheduled_at,status FROM device.location_task WHERE device_id=$1 AND scheduled_at>=$2 AND scheduled_at<=$3 AND status<>'success'
 )
 SELECT ((at AT TIME ZONE 'Asia/Shanghai')::date - ($2::timestamptz AT TIME ZONE 'Asia/Shanghai')::date),
 count(*) FILTER(WHERE outcome='success'), count(*) FILTER(WHERE outcome IN ('failed','cancelled')),
 count(*) FILTER(WHERE outcome IN ('running','queued')) FROM actual GROUP BY 1`, in.Id, start, now)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var i int
			var success, failed, pending int64
			if err = rows.Scan(&i, &success, &failed, &pending); err != nil {
				return err
			}
			if i >= 0 && i < len(result.Days) {
				day := result.Days[i]
				day.Success = success
				day.Failed = failed
				day.Pending = pending
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, classify(err)
	}
	return result, nil
}

// pointArgs 为最新点与复核点绑定相同的字段顺序，不将历史明细转成无类型对象。
func pointArgs(point *pb.LocationPoint) []any {
	return []any{&point.Id, &point.Longitude, &point.Latitude, &point.CoordinateSystem, &point.AccuracyM, &point.LocatedAt, &point.Province, &point.City, &point.District, &point.Address}
}

// ListLatestLocations 先按设备范围划分当前页，再左关联最近定位，未定位设备仅返回主键。
func (s *Service) ListLatestLocations(ctx context.Context, in *pb.LocationMapQuery) (*pb.LocationMap, error) {
	if !validPage(in.GetPage(), in.GetPageSize()) {
		return nil, errBadRequest
	}
	all, ids := model.VisibleIDs(in.GetAccess())
	result := &pb.LocationMap{}
	if !all && len(ids) == 0 {
		return result, nil
	}
	// 分页之前应用权限条件，禁止利用总数推测其他设备及其位置。
	err := s.snapshot(ctx, func(tx *sql.Tx) error {
		const filter = ` FROM device.device WHERE ($1 OR id=ANY($2::bigint[])) AND ($3::bigint IS NULL OR id=$3)`
		if err := tx.QueryRowContext(ctx, "SELECT count(*)"+filter, all, ids, in.DeviceId).Scan(&result.Total); err != nil {
			return err
		}
		const query = `WITH visible AS (SELECT id` + filter + ` ORDER BY id LIMIT $4 OFFSET $5)
 SELECT d.id, p.id IS NOT NULL,coalesce(p.id,0),coalesce(p.longitude,0),coalesce(p.latitude,0),coalesce(p.coordinate_system,''),
 coalesce(p.accuracy_m,0),coalesce(floor(extract(epoch FROM p.located_at))::bigint,0),
 coalesce(p.province,''),coalesce(p.city,''),coalesce(p.district,''),coalesce(p.address,'')
 FROM visible d LEFT JOIN device.latest_location p ON p.device_id=d.id ORDER BY d.id`
		rows, err := tx.QueryContext(ctx, query, all, ids, in.DeviceId, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			entry := &pb.LocationLatest{}
			point := &pb.LocationPoint{}
			var exists bool
			if err = rows.Scan(append([]any{&entry.DeviceId, &exists}, pointArgs(point)...)...); err != nil {
				return err
			}
			if exists {
				entry.Point = point
			}
			result.Items = append(result.Items, entry)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, classify(err)
	}
	return result, nil
}

// ListLocationReviews 按设备及待办状态查询同一台设备的时序定位证据。
func (s *Service) ListLocationReviews(ctx context.Context, in *pb.LocationReviewQuery) (*pb.LocationReviews, error) {
	if !validPage(in.GetPage(), in.GetPageSize()) || in.Status != "" && in.Status != "pending" && in.Status != "moved" && in.Status != "unchanged" {
		return nil, errBadRequest
	}
	all, ids := model.VisibleIDs(in.GetAccess())
	result := &pb.LocationReviews{}
	if !all && len(ids) == 0 {
		return result, nil
	}
	// 联合主键同时校验前后定位所属设备。
	err := s.snapshot(ctx, func(tx *sql.Tx) error {
		const filter = ` FROM device.location_review r WHERE ($1 OR r.device_id=ANY($2::bigint[])) AND ($3::bigint IS NULL OR r.device_id=$3) AND ($4::text='' OR r.status=$4)`
		if err := tx.QueryRowContext(ctx, "SELECT count(*)"+filter, all, ids, in.DeviceId, in.Status).Scan(&result.Total); err != nil {
			return err
		}
		const query = `WITH visible AS (SELECT r.*` + filter + ` ORDER BY r.created_at DESC,r.id DESC LIMIT $5 OFFSET $6)
 SELECT r.id,r.device_id,r.distance_m,r.status,floor(extract(epoch FROM r.reviewed_at))::bigint,coalesce(r.note,''),
 p.id,p.longitude,p.latitude,p.coordinate_system,p.accuracy_m,floor(extract(epoch FROM p.located_at))::bigint,
 coalesce(p.province,''),coalesce(p.city,''),coalesce(p.district,''),coalesce(p.address,''),
 c.id,c.longitude,c.latitude,c.coordinate_system,c.accuracy_m,floor(extract(epoch FROM c.located_at))::bigint,
 coalesce(c.province,''),coalesce(c.city,''),coalesce(c.district,''),coalesce(c.address,'')
 FROM visible r JOIN device.location_fix p ON (p.id,p.device_id)=(r.previous_id,r.device_id)
 JOIN device.location_fix c ON (c.id,c.device_id)=(r.current_id,r.device_id)
 ORDER BY r.created_at DESC,r.id DESC`
		rows, err := tx.QueryContext(ctx, query, all, ids, in.DeviceId, in.Status, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			entry := &pb.LocationReview{Previous: &pb.LocationPoint{}, Current: &pb.LocationPoint{}}
			args := []any{&entry.Id, &entry.DeviceId, &entry.DistanceM, &entry.Status, &entry.ReviewedAt, &entry.Note}
			args = append(args, pointArgs(entry.Previous)...)
			if err = rows.Scan(append(args, pointArgs(entry.Current)...)...); err != nil {
				return err
			}
			result.Items = append(result.Items, entry)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, classify(err)
	}
	return result, nil
}

// DecideLocationReview 仅允许对本次可见设备的待办提交一次人工结论，撤权或重复请求不能改写历史。
func (s *Service) DecideLocationReview(ctx context.Context, in *pb.LocationDecision) (*pb.LocationSaved, error) {
	if (in.GetStatus() != "moved" && in.GetStatus() != "unchanged") || utf8.RuneCountInString(in.Note) > 500 || strings.ContainsRune(in.Note, 0) {
		return nil, errBadRequest
	}
	all, ids := model.VisibleIDs(in.GetAccess())
	if !all && len(ids) == 0 {
		return nil, errNotFound
	}
	var id int64
	err := s.db.QueryRowContext(ctx, `UPDATE device.location_review SET status=$1,reviewed_by=$2,reviewed_at=clock_timestamp(),note=NULLIF($3,'')
 WHERE id=$4 AND status='pending' AND ($5 OR device_id=ANY($6::bigint[])) RETURNING id`, in.Status, in.Access.ActorId, strings.TrimSpace(in.Note), in.Id, all, ids).Scan(&id)
	if err != nil {
		return nil, classify(err)
	}
	return &pb.LocationSaved{Id: id}, nil
}
