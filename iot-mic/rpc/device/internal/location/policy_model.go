package location

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// validPolicy 模式只接受内部约定的短标识，避免附带地址和渠道凭据。
func validPolicy(name, mode string, enabled *bool, interval, maxInterval int32, limit *int32) bool {
	return enabled != nil && limit != nil && *limit >= 0 && interval > 0 && interval <= maxInterval && maxInterval <= 36500 && requestCode.MatchString(mode) &&
		strings.TrimSpace(name) != "" && utf8.ValidString(name) && !strings.ContainsAny(name, "\x00\n\r") && utf8.RuneCountInString(name) <= 100
}

// validPage 页号从一开始，每页最多一百条。
func validPage(page, size int32) bool { return page > 0 && size > 0 && size <= 100 }

// snapshot 确保分页、总数和日历共用只读快照，避免并发提交导致页数不一致。
func (s *Service) snapshot(ctx context.Context, run func(*sql.Tx) error) error {
	if tx, ok := s.db.(*sql.Tx); ok {
		return run(tx)
	}
	db, ok := s.db.(*sql.DB)
	if !ok || db == nil {
		return errUnavailable
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = run(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// ListLocationPolicies 只返回策略配置和北京时间当月已实际发起的总数。
func (s *Service) ListLocationPolicies(ctx context.Context, in *pb.LocationPage) (*pb.LocationPolicies, error) {
	if in.GetAccess().GetActorId() <= 0 || !validPage(in.GetPage(), in.GetPageSize()) {
		return nil, errBadRequest
	}
	result := &pb.LocationPolicies{}
	from, to := monthWindow(time.Now())
	// 在同一个快照查询当前页的策略统计，失败或未决调用也会消耗预算。
	err := s.snapshot(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM device.location_policy").Scan(&result.Total); err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `SELECT p.id,p.name,p.enabled,p.query_mode,p.interval_days,p.max_interval_days,p.monthly_limit,
  (SELECT count(*) FROM device.location_task t WHERE t.policy_id=p.id AND t.started_at>=$1 AND t.started_at<$2)
  FROM device.location_policy p ORDER BY p.id LIMIT $3 OFFSET $4`, from, to, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			item := &pb.LocationPolicy{}
			if err = rows.Scan(&item.Id, &item.Name, &item.Enabled, &item.QueryMode, &item.IntervalDays, &item.MaxIntervalDays, &item.MonthlyLimit, &item.MonthlyUsed); err != nil {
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

// CreateLocationPolicy 创建全局策略，不自动给任何设备开启定位。
func (s *Service) CreateLocationPolicy(ctx context.Context, in *pb.LocationNewPolicy) (*pb.LocationSaved, error) {
	if in.GetAccess().GetActorId() <= 0 || !validPolicy(in.Name, in.QueryMode, in.Enabled, in.IntervalDays, in.MaxIntervalDays, in.MonthlyLimit) {
		return nil, errBadRequest
	}
	id := idgen.Device()
	_, err := s.db.ExecContext(ctx, `INSERT INTO device.location_policy(id,name,enabled,query_mode,interval_days,max_interval_days,monthly_limit)
 VALUES($1,$2,$3,$4,$5,$6,$7)`, id, strings.TrimSpace(in.Name), *in.Enabled, in.QueryMode, in.IntervalDays, in.MaxIntervalDays, *in.MonthlyLimit)
	if err != nil {
		return nil, classify(err)
	}
	return &pb.LocationSaved{Id: id}, nil
}

// UpdateLocationPolicy 缩短上限时校验现有设置，禁止无提示改变用户选定的计划。
func (s *Service) UpdateLocationPolicy(ctx context.Context, in *pb.LocationEditPolicy) (*pb.LocationSaved, error) {
	if in.GetAccess().GetActorId() <= 0 || !validPolicy(in.Name, in.QueryMode, in.Enabled, in.IntervalDays, in.MaxIntervalDays, in.MonthlyLimit) {
		return nil, errBadRequest
	}
	// 锁定策略后以新的读已提交快照检查设置，同步新增设置也会对策略加共享锁。
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var id int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM device.location_policy WHERE id=$1 FOR UPDATE", in.Id).Scan(&id); err != nil {
			return err
		}
		var invalid bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM device.location_setting WHERE policy_id=$1 AND enabled
   AND next_at>clock_timestamp()+make_interval(days=>$2))`, in.Id, in.MaxIntervalDays).Scan(&invalid); err != nil {
			return err
		}
		if invalid {
			return errInactive
		}
		_, err := tx.ExecContext(ctx, `UPDATE device.location_policy SET name=$2,enabled=$3,query_mode=$4,interval_days=$5,max_interval_days=$6,
  monthly_limit=$7,updated_at=clock_timestamp() WHERE id=$1`, in.Id, strings.TrimSpace(in.Name), *in.Enabled, in.QueryMode, in.IntervalDays, in.MaxIntervalDays, *in.MonthlyLimit)
		return err
	})
	if err != nil {
		return nil, classify(err)
	}
	return &pb.LocationSaved{Id: in.Id}, nil
}

// GetLocationSetting 保留未配置设备，独立展示单机开关与策略总开关。
func (s *Service) GetLocationSetting(ctx context.Context, in *pb.LocationDevice) (*pb.LocationSetting, error) {
	if !model.CanAccess(in.GetAccess(), in.GetId()) {
		return nil, errNotFound
	}
	result := &pb.LocationSetting{DeviceId: in.Id}
	err := s.db.QueryRowContext(ctx, `SELECT s.policy_id,coalesce(s.enabled,false),coalesce(p.enabled,false),floor(extract(epoch FROM s.next_at))::bigint
 FROM device.device d LEFT JOIN device.location_setting s ON s.device_id=d.id LEFT JOIN device.location_policy p ON p.id=s.policy_id
 WHERE d.id=$1`, in.Id).Scan(&result.PolicyId, &result.Enabled, &result.PolicyEnabled, &result.NextAt)
	if err != nil {
		return nil, classify(err)
	}
	return result, nil
}

// SetLocationSetting 绑定策略。开启时如未指定下次执行时间，默认从当前时刻起间隔一个周期。
func (s *Service) SetLocationSetting(ctx context.Context, in *pb.LocationSet) (*pb.LocationSaved, error) {
	if !model.CanAccess(in.GetAccess(), in.GetId()) {
		return nil, errNotFound
	}
	if in.Enabled == nil || !*in.Enabled && in.NextAt != nil {
		return nil, errBadRequest
	}
	// 同一设备的首次设置和重复调度按行串行，沿用已经分配的主键。
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var deviceID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM device.device WHERE id=$1 FOR UPDATE", in.Id).Scan(&deviceID); err != nil {
			return err
		}
		var settingID int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM device.location_setting WHERE device_id=$1 FOR UPDATE`, in.Id).Scan(&settingID)
		if errors.Is(err, sql.ErrNoRows) {
			settingID = idgen.Device()
		} else if err != nil {
			return err
		}
		var days, maximum int
		if err = tx.QueryRowContext(ctx, `SELECT interval_days,max_interval_days FROM device.location_policy WHERE id=$1 FOR SHARE`, in.PolicyId).Scan(&days, &maximum); err != nil {
			return err
		}
		var next *time.Time
		if *in.Enabled {
			now := time.Now().In(beijing)
			at := now.AddDate(0, 0, days)
			if in.NextAt != nil {
				if *in.NextAt < now.Unix() || *in.NextAt > now.AddDate(0, 0, maximum).Unix() {
					return errBadRequest
				}
				at = time.Unix(*in.NextAt, 0)
			}
			next = &at
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO device.location_setting(id,device_id,policy_id,enabled,next_at) VALUES($1,$2,$3,$4,$5)
   ON CONFLICT (device_id) DO UPDATE SET policy_id=excluded.policy_id,enabled=excluded.enabled,next_at=excluded.next_at,updated_at=clock_timestamp()`, settingID, in.Id, in.PolicyId, *in.Enabled, next)
		return err
	})
	if err != nil {
		return nil, classify(err)
	}
	return &pb.LocationSaved{Id: in.Id}, nil
}

// RequestLocation 手动定位同样占用绑定策略预算，不修改下一次自动执行时间。
func (s *Service) RequestLocation(ctx context.Context, in *pb.LocationManual) (*pb.LocationTask, error) {
	if !model.CanAccess(in.GetAccess(), in.GetId()) {
		return nil, errNotFound
	}
	if !requestCode.MatchString(in.RequestId) {
		return nil, errBadRequest
	}
	return s.dispatch(ctx, in.Id, &in.Access.ActorId, in.RequestId)
}
