// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaAdmins is the golang structure of table wa_admins for DAO operations like Where/Data.
type WaAdmins struct {
	g.Meta    `orm:"table:wa_admins, do:true"`
	Id        interface{} // ID
	Username  interface{} // 用户名
	Nickname  interface{} // 昵称
	Password  interface{} // 密码
	Avatar    interface{} // 头像
	Email     interface{} // 邮箱
	Mobile    interface{} // 手机
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	LoginAt   *gtime.Time // 登录时间
	Status    interface{} // 禁用
}
