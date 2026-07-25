// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/Mr-ShiHuaYu/gf/v2/database/gdb"
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
)

// WaOptionsDao is the data access object for the table wa_options.
type WaOptionsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  WaOptionsColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// WaOptionsColumns defines and stores column names for the table wa_options.
type WaOptionsColumns struct {
	Id        string //
	Name      string // 键
	Value     string // 值
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
}

// waOptionsColumns holds the columns for the table wa_options.
var waOptionsColumns = WaOptionsColumns{
	Id:        "id",
	Name:      "name",
	Value:     "value",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewWaOptionsDao creates and returns a new DAO object for table data access.
func NewWaOptionsDao(handlers ...gdb.ModelHandler) *WaOptionsDao {
	return &WaOptionsDao{
		group:    "default",
		table:    "wa_options",
		columns:  waOptionsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *WaOptionsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *WaOptionsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *WaOptionsDao) Columns() WaOptionsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *WaOptionsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *WaOptionsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *WaOptionsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
