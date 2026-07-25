// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/Mr-ShiHuaYu/gf/v2/database/gdb"
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
)

// WaUploadsDao is the data access object for the table wa_uploads.
type WaUploadsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  WaUploadsColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// WaUploadsColumns defines and stores column names for the table wa_uploads.
type WaUploadsColumns struct {
	Id          string // 主键
	Name        string // 名称
	Url         string // 文件
	AdminId     string // 管理员
	FileSize    string // 文件大小
	MimeType    string // mime类型
	ImageWidth  string // 图片宽度
	ImageHeight string // 图片高度
	Ext         string // 扩展名
	Storage     string // 存储位置
	CreatedAt   string // 上传时间
	Category    string // 类别
	UpdatedAt   string // 更新时间
}

// waUploadsColumns holds the columns for the table wa_uploads.
var waUploadsColumns = WaUploadsColumns{
	Id:          "id",
	Name:        "name",
	Url:         "url",
	AdminId:     "admin_id",
	FileSize:    "file_size",
	MimeType:    "mime_type",
	ImageWidth:  "image_width",
	ImageHeight: "image_height",
	Ext:         "ext",
	Storage:     "storage",
	CreatedAt:   "created_at",
	Category:    "category",
	UpdatedAt:   "updated_at",
}

// NewWaUploadsDao creates and returns a new DAO object for table data access.
func NewWaUploadsDao(handlers ...gdb.ModelHandler) *WaUploadsDao {
	return &WaUploadsDao{
		group:    "default",
		table:    "wa_uploads",
		columns:  waUploadsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *WaUploadsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *WaUploadsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *WaUploadsDao) Columns() WaUploadsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *WaUploadsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *WaUploadsDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *WaUploadsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
