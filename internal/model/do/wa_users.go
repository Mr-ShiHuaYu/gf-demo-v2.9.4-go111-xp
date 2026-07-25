// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaUsers is the golang structure of table wa_users for DAO operations like Where/Data.
type WaUsers struct {
	g.Meta    `orm:"table:wa_users, do:true"`
	Id        interface{} // 主键
	Username  interface{} // 用户名
	Nickname  interface{} // 昵称
	Password  interface{} // 密码
	Sex       interface{} // 性别
	Avatar    interface{} // 头像
	Email     interface{} // 邮箱
	Mobile    interface{} // 手机
	Level     interface{} // 等级
	Birthday  *gtime.Time // 生日
	Money     interface{} // 余额(元)
	Score     interface{} // 积分
	LastTime  *gtime.Time // 登录时间
	LastIp    interface{} // 登录ip
	JoinTime  *gtime.Time // 注册时间
	JoinIp    interface{} // 注册ip
	Token     interface{} // token
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Role      interface{} // 角色
	Status    interface{} // 禁用
}
