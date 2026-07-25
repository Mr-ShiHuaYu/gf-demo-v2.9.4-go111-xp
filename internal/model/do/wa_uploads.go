// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
	"github.com/Mr-ShiHuaYu/gf/v2/os/gtime"
)

// WaUploads is the golang structure of table wa_uploads for DAO operations like Where/Data.
type WaUploads struct {
	g.Meta      `orm:"table:wa_uploads, do:true"`
	Id          interface{} // 主键
	Name        interface{} // 名称
	Url         interface{} // 文件
	AdminId     interface{} // 管理员
	FileSize    interface{} // 文件大小
	MimeType    interface{} // mime类型
	ImageWidth  interface{} // 图片宽度
	ImageHeight interface{} // 图片高度
	Ext         interface{} // 扩展名
	Storage     interface{} // 存储位置
	CreatedAt   *gtime.Time // 上传时间
	Category    interface{} // 类别
	UpdatedAt   *gtime.Time // 更新时间
}
