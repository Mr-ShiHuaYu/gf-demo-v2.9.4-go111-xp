// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaOptions is the golang structure for table wa_options.
type WaOptions struct {
	Id        uint        `json:"id"        orm:"id"         description:""`     //
	Name      string      `json:"name"      orm:"name"       description:"键"`    // 键
	Value     string      `json:"value"     orm:"value"      description:"值"`    // 值
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"` // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"` // 更新时间
}
