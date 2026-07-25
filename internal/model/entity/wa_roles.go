// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaRoles is the golang structure for table wa_roles.
type WaRoles struct {
	Id        uint        `json:"id"        orm:"id"         description:"主键"`   // 主键
	Name      string      `json:"name"      orm:"name"       description:"角色组"`  // 角色组
	Rules     string      `json:"rules"     orm:"rules"      description:"权限"`   // 权限
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"` // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"` // 更新时间
	Pid       uint        `json:"pid"       orm:"pid"        description:"父级"`   // 父级
}
