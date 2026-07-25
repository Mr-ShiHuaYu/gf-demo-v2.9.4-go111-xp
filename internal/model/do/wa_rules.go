// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaRules is the golang structure of table wa_rules for DAO operations like Where/Data.
type WaRules struct {
	g.Meta    `orm:"table:wa_rules, do:true"`
	Id        interface{} // 主键
	Title     interface{} // 标题
	Icon      interface{} // 图标
	Key       interface{} // 标识
	Pid       interface{} // 上级菜单
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Href      interface{} // url
	Type      interface{} // 类型
	Weight    interface{} // 排序
}
