// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
)

// WaAdminRoles is the golang structure of table wa_admin_roles for DAO operations like Where/Data.
type WaAdminRoles struct {
	g.Meta  `orm:"table:wa_admin_roles, do:true"`
	Id      interface{} // 主键
	RoleId  interface{} // 角色id
	AdminId interface{} // 管理员id
}
