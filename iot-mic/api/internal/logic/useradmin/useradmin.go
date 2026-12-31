package useradmin

import (
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// userItem 仅拷贝账号列表允许下发的字段，编号保留完整十进制。
func userItem(u *identity.UserAdminItem) types.UserAdminItem {
	return types.UserAdminItem{Id: strconv.FormatInt(u.Id, 10), Client: u.Client, Username: u.Username, DisplayName: u.DisplayName, Mobile: u.Mobile, Enabled: u.Enabled, MobileVerified: u.MobileVerified}
}

// profileInput 省略资料时保持空指针，由身份服务保留原资料。
func profileInput(p *types.UserAdminProfile) *identity.UserAdminProfile {
	if p == nil {
		return nil
	}
	// 头像对象键只由独立上传接口写入。
	return &identity.UserAdminProfile{RealName: p.RealName, Email: p.Email, EmployeeNo: p.EmployeeNo, DepartmentName: p.DepartmentName, JobTitle: p.JobTitle, Remark: p.Remark}
}

// profileOutput 管理备注仅出现在受保护的管理详情中。
func profileOutput(p *identity.UserAdminProfile) *types.UserAdminProfile {
	if p == nil {
		return nil
	}
	return &types.UserAdminProfile{RealName: p.RealName, AvatarKey: p.AvatarKey, Email: p.Email, EmployeeNo: p.EmployeeNo, DepartmentName: p.DepartmentName, JobTitle: p.JobTitle, Remark: p.Remark}
}
