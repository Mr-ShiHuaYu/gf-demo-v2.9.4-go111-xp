// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaUploads is the golang structure for table wa_uploads.
type WaUploads struct {
	Id          int         `json:"id"          orm:"id"           description:"主键"`     // 主键
	Name        string      `json:"name"        orm:"name"         description:"名称"`     // 名称
	Url         string      `json:"url"         orm:"url"          description:"文件"`     // 文件
	AdminId     int         `json:"adminId"     orm:"admin_id"     description:"管理员"`    // 管理员
	FileSize    int         `json:"fileSize"    orm:"file_size"    description:"文件大小"`   // 文件大小
	MimeType    string      `json:"mimeType"    orm:"mime_type"    description:"mime类型"` // mime类型
	ImageWidth  int         `json:"imageWidth"  orm:"image_width"  description:"图片宽度"`   // 图片宽度
	ImageHeight int         `json:"imageHeight" orm:"image_height" description:"图片高度"`   // 图片高度
	Ext         string      `json:"ext"         orm:"ext"          description:"扩展名"`    // 扩展名
	Storage     string      `json:"storage"     orm:"storage"      description:"存储位置"`   // 存储位置
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"上传时间"`   // 上传时间
	Category    string      `json:"category"    orm:"category"     description:"类别"`     // 类别
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`   // 更新时间
}
