// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaAdmins is the golang structure for table wa_admins.
type WaAdmins struct {
	Id        uint        `json:"id"        orm:"id"         description:"ID"`   // ID
	Username  string      `json:"username"  orm:"username"   description:"用户名"`  // 用户名
	Nickname  string      `json:"nickname"  orm:"nickname"   description:"昵称"`   // 昵称
	Password  string      `json:"password"  orm:"password"   description:"密码"`   // 密码
	Avatar    string      `json:"avatar"    orm:"avatar"     description:"头像"`   // 头像
	Email     string      `json:"email"     orm:"email"      description:"邮箱"`   // 邮箱
	Mobile    string      `json:"mobile"    orm:"mobile"     description:"手机"`   // 手机
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"` // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"` // 更新时间
	LoginAt   *gtime.Time `json:"loginAt"   orm:"login_at"   description:"登录时间"` // 登录时间
	Status    int         `json:"status"    orm:"status"     description:"禁用"`   // 禁用
}
