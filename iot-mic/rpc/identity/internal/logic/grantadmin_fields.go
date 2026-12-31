package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/internal/grantfields"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// validateGrantFields 只接受当前目录的明确级别，旧编码映射不能用于新增授权。
func validateGrantFields(in *pb.GrantAdminReplaceFieldsRequest) error {
	if in.GetRules() == nil {
		return status.Error(codes.InvalidArgument, "缺少字段规则")
	}
	seen := make(map[string]bool, len(in.Rules.Fields))
	for _, field := range in.Rules.Fields {
		code, level := field.GetCode(), field.GetAccessLevel()
		if seen[code] || (level != "read" && level != "write") || !grantfields.Allowed(code, level == "write") {
			return status.Error(codes.InvalidArgument, "字段规则错误")
		}
		if in.Client == "mini" && level == "write" && code != "name" && code != "is_wifi_config" {
			return status.Error(codes.InvalidArgument, "小程序字段不可写")
		}
		seen[code] = true
	}
	return nil
}

// readGrantFields 只列出显式授权，保留原始旧编码供管理员核对。
func readGrantFields(ctx context.Context, q adminQuery, client string, roleID int64) (*pb.GrantAdminFieldsReply, error) {
	rows, err := q.QueryContext(ctx, `SELECT f.field_code,f.access_level
 FROM identity.sys_role r LEFT JOIN identity.sys_role_field f
 ON (r.client,r.id)=(f.client,f.role_id) WHERE r.client=$1 AND r.id=$2 ORDER BY f.field_code`, client, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.GrantAdminFieldsReply{}
	found := false
	for rows.Next() {
		found = true
		var code, level sql.NullString
		if err := rows.Scan(&code, &level); err != nil {
			return nil, err
		}
		if code.Valid {
			out.Fields = append(out.Fields, &pb.GrantAdminField{Code: code.String, AccessLevel: level.String})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, sql.ErrNoRows
	}
	return out, nil
}

// saveGrantFields 替换当前目录及明确映射的规则，未映射的存量授权原样保留。
func saveGrantFields(ctx context.Context, tx *sql.Tx, in *pb.GrantAdminReplaceFieldsRequest) error {
	existing, err := readGrantFields(ctx, tx, in.Client, in.RoleId)
	if err != nil {
		return err
	}
	var managed []string
	for _, field := range existing.Fields {
		if grantfields.Allowed(grantfields.Canonical(field.Code), false) {
			managed = append(managed, field.Code)
		}
	}
	if len(managed) > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM identity.sys_role_field
   WHERE client=$1 AND role_id=$2 AND field_code=ANY($3::text[])`, in.Client, in.RoleId, managed); err != nil {
			return err
		}
	}
	for _, field := range in.Rules.Fields {
		if _, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_role_field(id,client,role_id,field_code,access_level,created_by,updated_by)
   VALUES ($1,$2,$3,$4,$5,$6,$6)`, newID(), in.Client, in.RoleId, field.Code, field.AccessLevel, in.ActorId); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE identity.sys_role SET updated_by=$3,updated_at=now() WHERE client=$1 AND id=$2`, in.Client, in.RoleId, in.ActorId)
	return err
}
