// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaRoles is the golang structure of table wa_roles for DAO operations like Where/Data.
type WaRoles struct {
	g.Meta    `orm:"table:wa_roles, do:true"`
	Id        interface{} // 主键
	Name      interface{} // 角色组
	Rules     interface{} // 权限
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Pid       interface{} // 父级
}
