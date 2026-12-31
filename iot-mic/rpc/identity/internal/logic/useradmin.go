package logic

import (
	"context"
	"database/sql"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// validUserMobile 只接受已规范化的数字号码，允许国际区号的加号，保留前导零。
func validUserMobile(mobile string) bool {
	digits := strings.TrimPrefix(mobile, "+")
	return digits != "" && len(mobile) <= 20 && strings.Trim(digits, "0123456789") == ""
}

// validUserFields 复用注册时的登录名约束，按库表字符数校验可选资料。
func validUserFields(client, username, display string, mobile *string, profile *pb.UserAdminProfile) bool {
	if client != "web" && client != "mini" || client == "web" && username == "" ||
		strings.TrimSpace(username) != username || utf8.RuneCountInString(username) > 64 ||
		strings.ContainsAny(username, "\x00\r\n") || strings.TrimSpace(display) == "" ||
		utf8.RuneCountInString(display) > 100 || strings.ContainsRune(display, 0) {
		return false
	}
	if mobile != nil && (*mobile != "" || client == "mini") && !validUserMobile(*mobile) {
		return false
	}
	if profile == nil {
		return true
	}
	for _, field := range []string{profile.RealName, profile.Email, profile.EmployeeNo, profile.DepartmentName, profile.JobTitle, profile.Remark} {
		if strings.ContainsRune(field, 0) {
			return false
		}
	}
	return utf8.RuneCountInString(profile.RealName) <= 100 && utf8.RuneCountInString(profile.Email) <= 254 &&
		utf8.RuneCountInString(profile.EmployeeNo) <= 64 && utf8.RuneCountInString(profile.DepartmentName) <= 128 &&
		utf8.RuneCountInString(profile.JobTitle) <= 100 && profile.AvatarKey == ""
}

// validUserPassword 与自助注册保持相同的密码边界。
func validUserPassword(value string) bool {
	return len(value) >= 12 && len(value) <= 256 && strings.TrimSpace(value) != ""
}

// saveUserProfile 与主账号共用事务，省略整份资料时保留原值，空字段存为 NULL。
// 头像仅由上传接口维护，插入和冲突更新均不涉及头像列。
func saveUserProfile(ctx context.Context, tx *sql.Tx, actorID int64, client string, id int64, p *pb.UserAdminProfile) error {
	if p == nil {
		return nil
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO identity.sys_user_profile
 (id,client,user_id,real_name,email,employee_no,department_name,job_title,remark,created_by,updated_by)
 VALUES ($1,$2,$3,NULLIF($4,''),NULLIF($5,''),NULLIF($6,''),NULLIF($7,''),NULLIF($8,''),NULLIF($9,''),$10,$10)
 ON CONFLICT (user_id) DO UPDATE SET real_name=excluded.real_name,
 email=excluded.email,employee_no=excluded.employee_no,department_name=excluded.department_name,
 job_title=excluded.job_title,remark=excluded.remark,updated_by=excluded.updated_by,updated_at=now()`,
		newID(), client, id, p.RealName, p.Email, p.EmployeeNo, p.DepartmentName, p.JobTitle, p.Remark, actorID)
	return err
}

// changeUserStatus 审批和普通启停分别核验动作，再共用授权范围与会话检查。
func changeUserStatus(ctx context.Context, s *svc.ServiceContext, actorID int64, client string, id int64, enabled, approve bool) (*pb.UserAdminWriteReply, error) {
	action := "user.status"
	if approve {
		action = "user.approve"
	}
	change := &pb.AdminChange{Summary: "账号状态无变化"}
	// 账号尚未启用时有效角色视图不含该用户，需独立检查直接和启用组的授权。
	err := adminWrite(ctx, s, actorID, action, client, func(tx *sql.Tx) error {
		if err := checkGrantUser(ctx, tx, actorID, client, id); err != nil {
			return err
		}
		var wasEnabled bool
		if err := tx.QueryRowContext(ctx, "SELECT enabled FROM identity.sys_user WHERE client=$1 AND id=$2 FOR UPDATE", client, id).Scan(&wasEnabled); err != nil {
			return err
		}
		if approve && wasEnabled {
			return status.Error(codes.FailedPrecondition, "账号已启用")
		}
		if wasEnabled != enabled {
			change.ChangedFields = []string{"enabled"}
			change.Summary = "账号状态 启用→禁用"
			if enabled {
				change.Summary = "账号状态 禁用→启用"
			}
		}
		if enabled {
			if err := requireAssignedRole(ctx, tx, client, id); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE identity.sys_user SET enabled=$1,updated_by=$2,updated_at=now()
 WHERE client=$3 AND id=$4`, enabled, actorID, client, id); err != nil {
			return err
		}
		if !enabled && client == "web" {
			// 撤销会话不可回滚，先排除停用最后一名有效管理员的操作。
			if err := requireRemainingAdmin(ctx, tx); err != nil {
				return err
			}
			return revokeUserSessions(ctx, s, id)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &pb.UserAdminWriteReply{Id: id, Change: change}, nil
}

// requireAssignedRole 只有已分配的启用角色才可用于启用账号，组层级不继承。
func requireAssignedRole(ctx context.Context, tx *sql.Tx, client string, id int64) error {
	var assigned bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM identity.sys_role r WHERE r.client=$1 AND r.enabled AND r.id IN (
 SELECT role_id FROM identity.sys_user_role WHERE client=$1 AND user_id=$2
 UNION ALL
 SELECT gr.role_id FROM identity.sys_user_group ug
 JOIN identity.sys_group g ON (g.client,g.id)=(ug.client,ug.group_id)
 JOIN identity.sys_group_role gr ON (gr.client,gr.group_id)=(g.client,g.id)
 WHERE g.enabled AND ug.client=$1 AND ug.user_id=$2))`, client, id).Scan(&assigned)
	if err != nil {
		return err
	}
	if !assigned {
		return status.Error(codes.FailedPrecondition, "启用前请先分配有效角色")
	}
	return nil
}

// revokeUserSessions 撤销失败必须阻止数据库提交，避免旧凭证继续访问。
func revokeUserSessions(ctx context.Context, s *svc.ServiceContext, id int64) error {
	if s.Sessions == nil || s.Sessions.RevokeUser(ctx, id) != nil {
		return status.Error(codes.Unavailable, "会话撤销失败")
	}
	return nil
}

// accountChanges 仅返回发生变化的字段名，不把手机号、资料原值和凭证写入审计。
func accountChanges(old *pb.UserAdminDetailReply, username, display string, mobile *string, p *pb.UserAdminProfile) *pb.AdminChange {
	change := &pb.AdminChange{}
	u := old.GetUser()
	if old == nil {
		change.ChangedFields = []string{"client", "enabled"}
		change.Summary = "新建禁用账号"
	}
	if u.GetUsername() != username {
		change.ChangedFields = append(change.ChangedFields, "username")
	}
	if u.GetDisplayName() != display {
		change.ChangedFields = append(change.ChangedFields, "displayName")
	}
	if mobile != nil && *mobile != u.GetMobile() {
		change.ChangedFields = append(change.ChangedFields, "mobile")
		if u.GetMobileVerified() {
			change.ChangedFields = append(change.ChangedFields, "mobileVerified")
			change.Summary = "手机号已变更，验证状态已清除"
		}
	}
	if p != nil {
		before := old.GetProfile()
		if before == nil {
			change.ChangedFields = append(change.ChangedFields, "profile")
		}
		if p.RealName != before.GetRealName() {
			change.ChangedFields = append(change.ChangedFields, "realName")
		}
		if p.Email != before.GetEmail() {
			change.ChangedFields = append(change.ChangedFields, "email")
		}
		if p.EmployeeNo != before.GetEmployeeNo() {
			change.ChangedFields = append(change.ChangedFields, "employeeNo")
		}
		if p.DepartmentName != before.GetDepartmentName() {
			change.ChangedFields = append(change.ChangedFields, "departmentName")
		}
		if p.JobTitle != before.GetJobTitle() {
			change.ChangedFields = append(change.ChangedFields, "jobTitle")
		}
		if p.Remark != before.GetRemark() {
			change.ChangedFields = append(change.ChangedFields, "remark")
		}
	}
	if change.Summary == "" {
		if len(change.ChangedFields) == 0 {
			change.Summary = "账号信息无变化"
		} else {
			change.Summary = "账号信息已更新"
		}
	}
	return change
}
