// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/Mr-ShiHuaYu/gf/v2/database/gdb"
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
)

// WaRolesDao is the data access object for the table wa_roles.
type WaRolesDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  WaRolesColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// WaRolesColumns defines and stores column names for the table wa_roles.
type WaRolesColumns struct {
	Id        string // 主键
	Name      string // 角色组
	Rules     string // 权限
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Pid       string // 父级
}

// waRolesColumns holds the columns for the table wa_roles.
var waRolesColumns = WaRolesColumns{
	Id:        "id",
	Name:      "name",
	Rules:     "rules",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Pid:       "pid",
}

// NewWaRolesDao creates and returns a new DAO object for table data access.
func NewWaRolesDao(handlers ...gdb.ModelHandler) *WaRolesDao {
	return &WaRolesDao{
		group:    "default",
		table:    "wa_roles",
		columns:  waRolesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *WaRolesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *WaRolesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *WaRolesDao) Columns() WaRolesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *WaRolesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *WaRolesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *WaRolesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
