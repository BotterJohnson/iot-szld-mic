package logic

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fleetTransaction 为每个独立业务方法建立一次事务，只有提交完成后才向调用方返回写入结果。
func fleetTransaction[Req, Reply any](ctx context.Context, s *svc.ServiceContext, access *pb.DeviceAccess, in *Req, run func(model.Fleet, context.Context, *Req) (*Reply, error)) (*Reply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少设备请求")
	}
	if access.GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "操作主体未授权")
	}
	if s == nil || s.DB == nil {
		return nil, status.Error(codes.Unavailable, "设备存储不可用")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fleetRPCError(err)
	}
	defer tx.Rollback()
	reply, err := run(model.Fleet{Tx: tx}, ctx, in)
	if err != nil {
		return nil, fleetRPCError(err)
	}
	if err = tx.Commit(); err != nil {
		return nil, fleetRPCError(err)
	}
	return reply, nil
}

// fleetRPCError 区分拒绝、冲突、缺失与存储异常，不传递原始 SQL 或未筛选的下游错误。
func fleetRPCError(err error) error {
	var pg *pgconn.PgError
	code := status.Code(err)
	switch {
	case errors.Is(err, sql.ErrNoRows) || code == codes.NotFound:
		return status.Error(codes.NotFound, "设备或配置不存在")
	case errors.Is(err, context.Canceled) || code == codes.Canceled:
		return status.Error(codes.Canceled, "设备请求已取消")
	case errors.Is(err, context.DeadlineExceeded) || code == codes.DeadlineExceeded:
		return status.Error(codes.DeadlineExceeded, "设备请求超时")
	case code == codes.PermissionDenied:
		return status.Error(code, "设备或字段授权不足")
	case code == codes.InvalidArgument:
		return status.Error(code, "设备请求参数错误")
	case code == codes.AlreadyExists:
		return status.Error(code, "设备或配置已存在")
	case code == codes.FailedPrecondition:
		return status.Error(code, "设备或配置已变化")
	case errors.As(err, &pg):
		switch pg.Code {
		case "23505":
			return status.Error(codes.AlreadyExists, "设备或配置已存在")
		case "23503", "40001", "40P01":
			return status.Error(codes.FailedPrecondition, "设备或配置已变化")
		case "23514", "22001":
			return status.Error(codes.InvalidArgument, "设备请求参数错误")
		}
	}
	return status.Error(codes.Unavailable, "设备档案暂不可用")
}
