// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// WaAdminRoles is the golang structure for table wa_admin_roles.
type WaAdminRoles struct {
	Id      int `json:"id"      orm:"id"       description:"主键"`    // 主键
	RoleId  int `json:"roleId"  orm:"role_id"  description:"角色id"`  // 角色id
	AdminId int `json:"adminId" orm:"admin_id" description:"管理员id"` // 管理员id
}
