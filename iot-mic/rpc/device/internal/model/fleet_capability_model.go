package model

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// modelReview 将预览与账号、设备、两个型号和逐项差异绑定，不能复用其他设备的确认值。
type modelReview struct {
	Actor, Device    int64
	Previous, Target *int64
	Items            []*pb.FleetDelta
}

// defaultReview 对比受影响设备的有序集合，不能只比较两次预览的设备数量。
type defaultReview struct {
	Actor, Model, Capability  int64
	Enabled, Master, Previous bool
	Affected                  []int64
}

// fleetConfirmation 生成当前配置预览摘要，写入时仍须重新鉴权、加锁并重算。
func fleetConfirmation[T modelReview | defaultReview](value T) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// PreviewFleetModel 仅允许同一角色有权修改型号的账号预览差异。
func (f Fleet) PreviewFleetModel(ctx context.Context, in *pb.FleetPreviewRequest) (*pb.FleetPreview, error) {
	if err := fleetID(in.Access, in.Id); err != nil {
		return nil, err
	}
	if !CanWrite(in.Access, *in.Id, "model_id") {
		return nil, fleetDenied
	}
	if err := f.lockConfig(ctx); err != nil {
		return nil, err
	}
	previous, _, err := f.lockDevice(ctx, *in.Id)
	if err != nil {
		return nil, err
	}
	return f.previewModel(ctx, in.Access.ActorId, *in.Id, previous, in.ModelId)
}

// previewModel 先验证新产品及型号的开关，再计算总开关与单机例外约束下的真实变化。
func (f Fleet) previewModel(ctx context.Context, actor, id int64, previous, target *int64) (*pb.FleetPreview, error) {
	if err := f.requireModel(ctx, target); err != nil {
		return nil, err
	}
	rows, err := f.Tx.QueryContext(ctx, `SELECT c.id,c.code,c.name,c.enabled AND coalesce(o.enabled,b.enabled,false),
 c.enabled AND coalesce(o.enabled,a.enabled,false),o.enabled
 FROM device.device_capability c
 LEFT JOIN device.device_model_capability b ON b.capability_id=c.id AND b.model_id=$2
 LEFT JOIN device.device_model_capability a ON a.capability_id=c.id AND a.model_id=$3
 LEFT JOIN device.device_capability_override o ON o.capability_id=c.id AND o.device_id=$1 ORDER BY c.id`, id, previous, target)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.FleetPreview{}
	for rows.Next() {
		v := &pb.FleetDelta{}
		if err = rows.Scan(&v.Id, &v.Code, &v.Name, &v.Before, &v.After, &v.Override); err != nil {
			return nil, err
		}
		out.Items = append(out.Items, v)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	out.Confirmation, err = fleetConfirmation(modelReview{Actor: actor, Device: id, Previous: previous, Target: target, Items: out.Items})
	return out, err
}

// capabilities 分开投影全局定义、型号默认值和单机覆盖，未设置始终以关闭处理。
func (f Fleet) capabilities(ctx context.Context, model, device *int64) (*pb.FleetCapabilities, error) {
	rows, err := f.Tx.QueryContext(ctx, `SELECT c.id,c.code,c.name,c.enabled,coalesce(m.enabled,false),
 o.enabled,o.reason,c.enabled AND coalesce(o.enabled,m.enabled,false)
 FROM device.device_capability c
 LEFT JOIN device.device_model_capability m ON m.capability_id=c.id AND m.model_id=$1
 LEFT JOIN device.device_capability_override o ON o.capability_id=c.id AND o.device_id=$2
 ORDER BY c.id`, model, device)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.FleetCapabilities{}
	for rows.Next() {
		v := &pb.FleetCapability{}
		if err = rows.Scan(&v.Id, &v.Code, &v.Name, &v.Enabled, &v.ModelDefault, &v.Override, &v.Reason, &v.Effective); err != nil {
			return nil, err
		}
		out.Items = append(out.Items, v)
	}
	return out, rows.Err()
}

// ListFleetCapabilities 读取总开关，不加载任何设备的单机覆盖信息。
func (f Fleet) ListFleetCapabilities(ctx context.Context, _ *pb.FleetDirectoryRequest) (*pb.FleetCapabilities, error) {
	return f.capabilities(ctx, nil, nil)
}

// CreateFleetCapability 登记稳定能力编码，型号缺省关闭。
func (f Fleet) CreateFleetCapability(ctx context.Context, in *pb.FleetCapabilityCreateRequest) (*pb.FleetResult, error) {
	code, name := strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if !fleetText(code, 64) || !fleetText(name, 100) || in.Enabled == nil {
		return nil, fleetBad
	}
	if err := f.lockConfig(ctx); err != nil {
		return nil, err
	}
	id := idgen.Device()
	_, err := f.Tx.ExecContext(ctx, `INSERT INTO device.device_capability(id,code,name,enabled) VALUES($1,$2,$3,$4)`, id, code, name, *in.Enabled)
	if err != nil {
		return nil, err
	}
	return &pb.FleetResult{Id: id, ChangedFields: []string{"code", "name", "enabled"}}, nil
}

// UpdateFleetCapability 修改名称及总开关，不抹掉已有默认和单机配置。
func (f Fleet) UpdateFleetCapability(ctx context.Context, in *pb.FleetCapabilityUpdateRequest) (*pb.FleetResult, error) {
	name := strings.TrimSpace(in.Name)
	if in.Id == nil || in.Enabled == nil || !fleetText(name, 100) {
		return nil, fleetBad
	}
	if err := f.lockConfig(ctx); err != nil {
		return nil, err
	}
	var oldName string
	var oldState bool
	if err := f.Tx.QueryRowContext(ctx, "SELECT name,enabled FROM device.device_capability WHERE id=$1 FOR UPDATE", *in.Id).Scan(&oldName, &oldState); err != nil {
		return nil, err
	}
	result := &pb.FleetResult{Id: *in.Id}
	if oldName != name {
		result.ChangedFields = append(result.ChangedFields, "name")
	}
	if oldState != *in.Enabled {
		result.ChangedFields = append(result.ChangedFields, "enabled")
	}
	if len(result.ChangedFields) > 0 {
		if _, err := f.Tx.ExecContext(ctx, "UPDATE device.device_capability SET name=$2,enabled=$3,updated_at=clock_timestamp() WHERE id=$1", *in.Id, name, *in.Enabled); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// GetFleetDefaults 允许读取已停用型号的历史设置。
func (f Fleet) GetFleetDefaults(ctx context.Context, in *pb.FleetTargetRequest) (*pb.FleetCapabilities, error) {
	if in.Id == nil {
		return nil, fleetBad
	}
	var present bool
	if err := f.Tx.QueryRowContext(ctx, "SELECT true FROM device.device_model WHERE id=$1", *in.Id).Scan(&present); err != nil {
		return nil, err
	}
	return f.capabilities(ctx, in.Id, nil)
}

// PreviewFleetDefault 在同一快照计算真正会改变能力的设备，不计入已有例外者。
func (f Fleet) PreviewFleetDefault(ctx context.Context, in *pb.FleetDefaultRequest) (*pb.FleetImpact, error) {
	if in.Id == nil || in.CapabilityId == nil || in.Enabled == nil {
		return nil, fleetBad
	}
	if err := f.lockConfig(ctx); err != nil {
		return nil, err
	}
	if err := f.requireModel(ctx, in.Id); err != nil {
		return nil, err
	}
	review := defaultReview{Actor: in.Access.ActorId, Model: *in.Id, Capability: *in.CapabilityId, Enabled: *in.Enabled}
	err := f.Tx.QueryRowContext(ctx, `SELECT c.enabled,coalesce(m.enabled,false) FROM device.device_capability c
 LEFT JOIN device.device_model_capability m ON m.capability_id=c.id AND m.model_id=$1 WHERE c.id=$2`, *in.Id, *in.CapabilityId).Scan(&review.Master, &review.Previous)
	if err != nil {
		return nil, err
	}
	if review.Master && review.Previous != review.Enabled {
		err = f.Tx.QueryRowContext(ctx, `SELECT ARRAY(SELECT id FROM device.device d WHERE model_id=$1 AND NOT EXISTS
   (SELECT FROM device.device_capability_override o WHERE o.device_id=d.id AND o.capability_id=$2) ORDER BY id)`, *in.Id, *in.CapabilityId).Scan(&review.Affected)
		if err != nil {
			return nil, err
		}
	}
	hash, err := fleetConfirmation(review)
	if err != nil {
		return nil, err
	}
	return &pb.FleetImpact{Affected: int64(len(review.Affected)), Confirmation: hash}, nil
}

// SetFleetDefault 在写入事务内重算影响集合，任何预览失效均须重新确认。
func (f Fleet) SetFleetDefault(ctx context.Context, in *pb.FleetConfirmDefaultRequest) (*pb.FleetResult, error) {
	impact, err := f.PreviewFleetDefault(ctx, &pb.FleetDefaultRequest{Access: in.Access, Id: in.Id, CapabilityId: in.CapabilityId, Enabled: in.Enabled})
	if err != nil {
		return nil, err
	}
	if impact.Confirmation != in.Confirmation {
		return nil, fleetMismatch
	}
	rows, err := f.Tx.ExecContext(ctx, `INSERT INTO device.device_model_capability AS mc(id,model_id,capability_id,enabled)
 VALUES($1,$2,$3,$4) ON CONFLICT (model_id,capability_id) DO UPDATE
 SET enabled=EXCLUDED.enabled,updated_at=clock_timestamp() WHERE mc.enabled<>EXCLUDED.enabled`, idgen.Device(), *in.Id, *in.CapabilityId, *in.Enabled)
	if err != nil {
		return nil, err
	}
	return fleetApplied(rows, *in.Id, "model_capability")
}

// fleetApplied 单条幂等语句未改变数据时只返回目标主键。
func fleetApplied(result sql.Result, id int64, field string) (*pb.FleetResult, error) {
	count, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	out := &pb.FleetResult{Id: id}
	if count > 0 {
		out.ChangedFields = []string{field}
	}
	return out, nil
}

// GetFleetCapabilities 读取一台设备的型号默认、覆盖依据及当前最终值。
func (f Fleet) GetFleetCapabilities(ctx context.Context, in *pb.FleetTargetRequest) (*pb.FleetCapabilities, error) {
	if err := fleetID(in.Access, in.Id); err != nil {
		return nil, err
	}
	model, _, err := f.lockDevice(ctx, *in.Id)
	if err != nil {
		return nil, err
	}
	return f.capabilities(ctx, model, in.Id)
}

// SetFleetOverride 单机覆盖必须有明确原因，总开关关闭时不能新增开启例外。
func (f Fleet) SetFleetOverride(ctx context.Context, in *pb.FleetOverrideRequest) (*pb.FleetResult, error) {
	if err := fleetID(in.Access, in.Id); err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(in.Reason)
	if in.Enabled == nil || in.CapabilityId == nil || !fleetText(reason, 512) {
		return nil, fleetBad
	}
	if err := f.lockConfig(ctx); err != nil {
		return nil, err
	}
	if _, _, err := f.lockDevice(ctx, *in.Id); err != nil {
		return nil, err
	}
	var master bool
	err := f.Tx.QueryRowContext(ctx, "SELECT enabled FROM device.device_capability WHERE id=$1 FOR SHARE", *in.CapabilityId).Scan(&master)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fleetMissing
	}
	if err != nil {
		return nil, err
	}
	if !master && *in.Enabled {
		return nil, fleetMismatch
	}
	result, err := f.Tx.ExecContext(ctx, `INSERT INTO device.device_capability_override AS o(id,device_id,capability_id,enabled,reason)
 VALUES($1,$2,$3,$4,$5) ON CONFLICT(device_id,capability_id) DO UPDATE SET
 enabled=EXCLUDED.enabled,reason=EXCLUDED.reason,updated_at=clock_timestamp()
 WHERE (o.enabled,o.reason) IS DISTINCT FROM (EXCLUDED.enabled,EXCLUDED.reason)`, idgen.Device(), *in.Id, *in.CapabilityId, *in.Enabled, reason)
	if err != nil {
		return nil, err
	}
	return fleetApplied(result, *in.Id, "capability_override")
}

// RemoveFleetOverride 删除单机覆盖，不复制删除时的默认值。
func (f Fleet) RemoveFleetOverride(ctx context.Context, in *pb.FleetResetRequest) (*pb.FleetResult, error) {
	if err := fleetID(in.Access, in.Id); err != nil {
		return nil, err
	}
	if in.CapabilityId == nil {
		return nil, fleetBad
	}
	if err := f.lockConfig(ctx); err != nil {
		return nil, err
	}
	if _, _, err := f.lockDevice(ctx, *in.Id); err != nil {
		return nil, err
	}
	result, err := f.Tx.ExecContext(ctx, "DELETE FROM device.device_capability_override WHERE device_id=$1 AND capability_id=$2", *in.Id, *in.CapabilityId)
	if err != nil {
		return nil, err
	}
	return fleetApplied(result, *in.Id, "capability_override")
}
