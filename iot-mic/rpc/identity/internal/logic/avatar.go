package logic

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"

	"github.com/BotterJohnson/iot-szld-mic/internal/avatarkey"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// avatarTarget 按是否显式指定目标选择权限，零值和负数均为合法账号 ID。
func avatarTarget(actor int64, target *int64, client string, update bool) (int64, string, error) {
	if client != "web" && (target == nil || client != "mini") {
		return 0, "", status.Error(codes.InvalidArgument, "头像入口无效")
	}
	if target == nil {
		return actor, "account.view", nil
	}
	if update {
		return *target, "user.update", nil
	}
	return *target, "user.read", nil
}

// readAvatar 同时读取头像键和地址，只有键的旧图保持私有，读取时不修改资料。
func readAvatar(ctx context.Context, q adminQuery, client string, id int64) (*pb.AvatarReply, error) {
	var reply pb.AvatarReply
	err := q.QueryRowContext(ctx, `SELECT COALESCE(p.avatar_key,''),COALESCE(p.avatar_url,'')
		FROM identity.sys_user u LEFT JOIN identity.sys_user_profile p
		ON (p.client,p.user_id)=(u.client,u.id) WHERE u.client=$1 AND u.id=$2`, client, id).Scan(&reply.ObjectKey, &reply.AvatarUrl)
	if err != nil {
		return nil, err
	}
	return &reply, nil
}

// lookupAvatar 上传预检复核管理范围且不返回原文件键，实际写入前还会在事务内重新授权。
func lookupAvatar(ctx context.Context, s *svc.ServiceContext, actor int64, target *int64, client string, update bool) (*pb.AvatarReply, error) {
	id, action, err := avatarTarget(actor, target, client, update)
	if err != nil {
		return nil, err
	}
	if err := adminRead(ctx, s, actor, action, client); err != nil {
		return nil, err
	}
	var q adminQuery = s.DB
	if update && target != nil {
		tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			return nil, adminError(err)
		}
		defer tx.Rollback()
		if err := checkGrantUser(ctx, tx, actor, client, id); err != nil {
			return nil, adminError(err)
		}
		q = tx
	}
	reply, err := readAvatar(ctx, q, client, id)
	if err != nil {
		return nil, adminError(err)
	}
	if update || reply.ObjectKey == "" {
		return &pb.AvatarReply{}, nil
	}
	if !avatarkey.Valid(client, id, reply.ObjectKey) {
		return nil, avatarFailure(ctx, errtrace.IdentityAvatarBindingInvalid)
	}
	if reply.AvatarUrl != "" {
		if _, err := avatarkey.Token(reply.AvatarUrl); err != nil {
			return nil, avatarFailure(ctx, errtrace.IdentityAvatarBindingInvalid)
		}
	}
	return reply, nil
}

// changeAvatar 网关仅传入平台上传结果，身份服务再次核对对象归属；nil 仅供独立移除接口使用。
func changeAvatar(ctx context.Context, s *svc.ServiceContext, actor int64, target *int64, client string, key *string) (*pb.AvatarReply, error) {
	id, action, err := avatarTarget(actor, target, client, true)
	if err != nil {
		return nil, err
	}
	if key != nil && !avatarkey.Valid(client, id, *key) {
		return nil, status.Error(codes.InvalidArgument, "头像对象键无效")
	}
	if target != nil {
		var reply *pb.AvatarReply
		// 管理员操作沿用管理写事务的权限、入口和授权上限校验。
		err = adminWrite(ctx, s, actor, action, client, func(tx *sql.Tx) error {
			if err := checkGrantUser(ctx, tx, actor, client, id); err != nil {
				return err
			}
			var saveErr error
			reply, saveErr = saveAvatar(ctx, tx, actor, client, id, key)
			return saveErr
		})
		if err != nil {
			return nil, err
		}
		return reply, nil
	}
	// 本人修改头像不改变授权，独立事务无需检查最后一名完整管理员。
	if s == nil || s.DB == nil {
		return nil, adminError(sql.ErrConnDone)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, adminError(err)
	}
	defer tx.Rollback()
	if err := requireAdminAction(ctx, tx, actor, action, client); err != nil {
		return nil, err
	}
	reply, err := saveAvatar(ctx, tx, actor, client, id, key)
	if err != nil {
		return nil, adminError(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, adminError(err)
	}
	return reply, nil
}

// saveAvatar 先锁账号再读取当前引用，使本人和管理员同时修改时按提交顺序判断幂等。
// 更换或移除在同一事务内撤销原地址，不删除文件。审计只标记字段变化，不含键和地址。
func saveAvatar(ctx context.Context, tx *sql.Tx, actor int64, client string, id int64, key *string) (*pb.AvatarReply, error) {
	var lockedID int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM identity.sys_user WHERE client=$1 AND id=$2 FOR UPDATE", client, id).Scan(&lockedID); err != nil {
		return nil, err
	}
	current, err := readAvatar(ctx, tx, client, id)
	if err != nil {
		return nil, err
	}
	if key != nil && current.ObjectKey == *key {
		return current, nil
	}
	reply := &pb.AvatarReply{}
	var result sql.Result
	if key == nil {
		result, err = tx.ExecContext(ctx, `UPDATE identity.sys_user_profile SET avatar_key=NULL,avatar_url=NULL,updated_by=$3,updated_at=now()
			WHERE client=$1 AND user_id=$2 AND (avatar_key IS NOT NULL OR avatar_url IS NOT NULL)`, client, id, actor)
	} else {
		reply.ObjectKey = *key
		// 公开令牌和对象键独立随机生成，路径不含入口、用户 ID 和存储信息。
		var token [32]byte
		rand.Read(token[:])
		reply.AvatarUrl, err = avatarkey.PublicURL(hex.EncodeToString(token[:]))
		if err != nil {
			return nil, avatarFailure(ctx, errtrace.IdentityAvatarOriginInvalid)
		}
		result, err = tx.ExecContext(ctx, `INSERT INTO identity.sys_user_profile(id,client,user_id,avatar_key,avatar_url,created_by,updated_by)
		VALUES($1,$2,$3,$4,$5,$6,$6)
		ON CONFLICT(user_id) DO UPDATE SET avatar_key=EXCLUDED.avatar_key,avatar_url=EXCLUDED.avatar_url,
			updated_by=EXCLUDED.updated_by,updated_at=now()`, newID(), client, id, *key, reply.AvatarUrl, actor)
	}
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 0 {
		reply.Change = &pb.AdminChange{ChangedFields: []string{"avatar"}}
	}
	return reply, nil
}
