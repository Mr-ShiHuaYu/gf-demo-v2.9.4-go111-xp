// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/Mr-ShiHuaYu/gf/v2/database/gdb"
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
)

// WaRulesDao is the data access object for the table wa_rules.
type WaRulesDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  WaRulesColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// WaRulesColumns defines and stores column names for the table wa_rules.
type WaRulesColumns struct {
	Id        string // 主键
	Title     string // 标题
	Icon      string // 图标
	Key       string // 标识
	Pid       string // 上级菜单
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Href      string // url
	Type      string // 类型
	Weight    string // 排序
}

// waRulesColumns holds the columns for the table wa_rules.
var waRulesColumns = WaRulesColumns{
	Id:        "id",
	Title:     "title",
	Icon:      "icon",
	Key:       "key",
	Pid:       "pid",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Href:      "href",
	Type:      "type",
	Weight:    "weight",
}

// NewWaRulesDao creates and returns a new DAO object for table data access.
func NewWaRulesDao(handlers ...gdb.ModelHandler) *WaRulesDao {
	return &WaRulesDao{
		group:    "default",
		table:    "wa_rules",
		columns:  waRulesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *WaRulesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *WaRulesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *WaRulesDao) Columns() WaRulesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *WaRulesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *WaRulesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *WaRulesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
