// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaUsers is the golang structure for table wa_users.
type WaUsers struct {
	Id        uint        `json:"id"        orm:"id"         description:"主键"`    // 主键
	Username  string      `json:"username"  orm:"username"   description:"用户名"`   // 用户名
	Nickname  string      `json:"nickname"  orm:"nickname"   description:"昵称"`    // 昵称
	Password  string      `json:"password"  orm:"password"   description:"密码"`    // 密码
	Sex       string      `json:"sex"       orm:"sex"        description:"性别"`    // 性别
	Avatar    string      `json:"avatar"    orm:"avatar"     description:"头像"`    // 头像
	Email     string      `json:"email"     orm:"email"      description:"邮箱"`    // 邮箱
	Mobile    string      `json:"mobile"    orm:"mobile"     description:"手机"`    // 手机
	Level     int         `json:"level"     orm:"level"      description:"等级"`    // 等级
	Birthday  *gtime.Time `json:"birthday"  orm:"birthday"   description:"生日"`    // 生日
	Money     float64     `json:"money"     orm:"money"      description:"余额(元)"` // 余额(元)
	Score     int         `json:"score"     orm:"score"      description:"积分"`    // 积分
	LastTime  *gtime.Time `json:"lastTime"  orm:"last_time"  description:"登录时间"`  // 登录时间
	LastIp    string      `json:"lastIp"    orm:"last_ip"    description:"登录ip"`  // 登录ip
	JoinTime  *gtime.Time `json:"joinTime"  orm:"join_time"  description:"注册时间"`  // 注册时间
	JoinIp    string      `json:"joinIp"    orm:"join_ip"    description:"注册ip"`  // 注册ip
	Token     string      `json:"token"     orm:"token"      description:"token"` // token
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`  // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`  // 更新时间
	Role      int         `json:"role"      orm:"role"       description:"角色"`    // 角色
	Status    int         `json:"status"    orm:"status"     description:"禁用"`    // 禁用
}
