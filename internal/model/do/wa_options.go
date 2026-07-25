// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaOptions is the golang structure of table wa_options for DAO operations like Where/Data.
type WaOptions struct {
	g.Meta    `orm:"table:wa_options, do:true"`
	Id        interface{} //
	Name      interface{} // 键
	Value     interface{} // 值
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}
