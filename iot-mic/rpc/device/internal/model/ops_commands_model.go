package model

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// CommandReservation 仅向首次成功登记请求的调用者返回可发送的设备编号。
type CommandReservation struct {
	No      string
	Fresh   bool
	Command *pb.OpsCommand
}

const commandColumns = `id,request_id,command,status,created_at,sent_at,ack_at,
    CASE WHEN reason IN ('outcome_unknown','gateway_failed','ack_timeout') THEN reason END`

// readCommand 只透出稳定失败分类，不暴露通信网关或设备原始返回。
func readCommand(row interface{ Scan(...any) error }) (*pb.OpsCommand, error) {
	c := &pb.OpsCommand{}
	var created time.Time
	var sent, ack sql.NullTime
	if err := row.Scan(&c.Id, &c.RequestId, &c.Command, &c.Status, &created, &sent, &ack, &c.Reason); err != nil {
		return nil, err
	}
	c.CreatedAtMs = created.UnixMilli()
	c.SentAtMs = opsMillis(sent)
	c.AckAtMs = opsMillis(ack)
	return c, nil
}

// Reserve 先按稳定请求号占位，分派必须在事务提交之后进行。冲突时绝不重发。
func (o Operations) Reserve(ctx context.Context, id, actor int64, requestID, command string) (*CommandReservation, error) {
	// 旧模式与启停指令保持原有的能力编码规则。
	return o.reserveCommand(ctx, id, actor, requestID, command, func() error {
		code := "run_control"
		if strings.HasPrefix(command, "mode:") {
			code = "mode_control"
		}
		var enabled bool
		if err := o.Tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM device.effective_device_capability
        WHERE device_id=$1 AND code=$2 AND enabled)`, id, code).Scan(&enabled); err != nil {
			return err
		}
		if !enabled {
			return ErrOpsConflict
		}
		return nil
	})
}

// reserveCommand 持有设备行锁时先读取已有流水，仅首次预留前按指令类型复核实时能力。
func (o Operations) reserveCommand(ctx context.Context, id, actor int64, requestID, command string, check func() error) (*CommandReservation, error) {
	var no, state string
	if err := o.Tx.QueryRowContext(ctx, "SELECT device_no,status FROM device.device WHERE id=$1 FOR UPDATE", id).Scan(&no, &state); err != nil {
		return nil, err
	}
	prior, err := readCommand(o.Tx.QueryRowContext(ctx, `SELECT `+commandColumns+` FROM device.command_log
        WHERE request_id=$1 AND device_id=$2 AND operator_id=$3 AND command=$4`, requestID, id, actor, command))
	if err == nil {
		return &CommandReservation{Command: prior}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if state != "enabled" {
		return nil, ErrOpsConflict
	}
	if err := check(); err != nil {
		return nil, err
	}
	c, err := readCommand(o.Tx.QueryRowContext(ctx, `INSERT INTO device.command_log
        (id,device_id,request_id,command,operator_id,status,reason) VALUES ($1,$2,$3,$4,$5,'queued','outcome_unknown')
        ON CONFLICT(request_id) DO NOTHING RETURNING `+commandColumns, idgen.Device(), id, requestID, command, actor))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOpsConflict
	}
	if err != nil {
		return nil, err
	}
	return &CommandReservation{No: no, Command: c, Fresh: true}, nil
}

// Settle 发送和应答都必须有网关证据。超时可被真实延迟应答纠正，已确认结果不可逆转。
func (o Operations) Settle(ctx context.Context, in *pb.OpsReceipt) (bool, error) {
	prior, err := readCommand(o.Tx.QueryRowContext(ctx, `SELECT `+commandColumns+` FROM device.command_log
        WHERE request_id=$1 AND device_id=(SELECT id FROM device.device WHERE lower(device_no)=lower($2)) FOR UPDATE`, in.RequestId, in.DeviceNo))
	if err != nil {
		return false, err
	}
	if !matchCommandReceipt(prior.Command, in) || in.SentAtMs != nil && *in.SentAtMs < prior.CreatedAtMs {
		return false, ErrOpsConflict
	}
	if prior.Status == in.Status || prior.Status == "ack" || prior.Status == "failed" || prior.Status == "timeout" && in.Status != "ack" {
		return false, nil
	}
	if prior.SentAtMs != nil && in.SentAtMs != nil && *prior.SentAtMs != *in.SentAtMs {
		return false, ErrOpsConflict
	}
	var sent, ack *time.Time
	if in.SentAtMs != nil {
		stamp := time.UnixMilli(*in.SentAtMs)
		sent = &stamp
	}
	if in.AckAtMs != nil {
		stamp := time.UnixMilli(*in.AckAtMs)
		ack = &stamp
	}
	_, err = o.Tx.ExecContext(ctx, `UPDATE device.command_log SET status=$2,sent_at=coalesce(sent_at,$3),ack_at=$4,
        reason=CASE WHEN $2='failed' THEN 'gateway_failed' WHEN $2='timeout' THEN 'ack_timeout' END WHERE id=$1`, prior.Id, in.Status, sent, ack)
	return err == nil, err
}

// Commands 在单台获准设备中按稳定请求号回查或分页读取指令。
func (o Operations) Commands(ctx context.Context, id int64, requestID string, page, size int32) (*pb.OpsCommandList, error) {
	result := &pb.OpsCommandList{}
	const where = ` FROM device.command_log WHERE device_id=$1 AND ($2::text='' OR request_id=$2)`
	if err := o.Tx.QueryRowContext(ctx, "SELECT count(*)"+where, id, requestID).Scan(&result.Total); err != nil {
		return nil, err
	}
	rows, err := o.Tx.QueryContext(ctx, "SELECT "+commandColumns+where+" ORDER BY created_at DESC,id DESC LIMIT $3 OFFSET $4", id, requestID, size, int64(page-1)*int64(size))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c, err := readCommand(rows)
		if err != nil {
			return nil, err
		}
		result.Items = append(result.Items, c)
	}
	return result, rows.Err()
}
