// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaRules is the golang structure for table wa_rules.
type WaRules struct {
	Id        uint        `json:"id"        orm:"id"         description:"主键"`   // 主键
	Title     string      `json:"title"     orm:"title"      description:"标题"`   // 标题
	Icon      string      `json:"icon"      orm:"icon"       description:"图标"`   // 图标
	Key       string      `json:"key"       orm:"key"        description:"标识"`   // 标识
	Pid       uint        `json:"pid"       orm:"pid"        description:"上级菜单"` // 上级菜单
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"` // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"` // 更新时间
	Href      string      `json:"href"      orm:"href"       description:"url"`  // url
	Type      int         `json:"type"      orm:"type"       description:"类型"`   // 类型
	Weight    int         `json:"weight"    orm:"weight"     description:"排序"`   // 排序
}
