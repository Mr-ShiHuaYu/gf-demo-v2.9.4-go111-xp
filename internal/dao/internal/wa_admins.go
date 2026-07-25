// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/Mr-ShiHuaYu/gf/v2/database/gdb"
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
)

// WaAdminsDao is the data access object for the table wa_admins.
type WaAdminsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  WaAdminsColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// WaAdminsColumns defines and stores column names for the table wa_admins.
type WaAdminsColumns struct {
	Id        string // ID
	Username  string // 用户名
	Nickname  string // 昵称
	Password  string // 密码
	Avatar    string // 头像
	Email     string // 邮箱
	Mobile    string // 手机
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	LoginAt   string // 登录时间
	Status    string // 禁用
}

// waAdminsColumns holds the columns for the table wa_admins.
var waAdminsColumns = WaAdminsColumns{
	Id:        "id",
	Username:  "username",
	Nickname:  "nickname",
	Password:  "password",
	Avatar:    "avatar",
	Email:     "email",
	Mobile:    "mobile",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	LoginAt:   "login_at",
	Status:    "status",
}

// NewWaAdminsDao creates and returns a new DAO object for table data access.
func NewWaAdminsDao(handlers ...gdb.ModelHandler) *WaAdminsDao {
	return &WaAdminsDao{
		group:    "default",
		table:    "wa_admins",
		columns:  waAdminsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *WaAdminsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *WaAdminsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *WaAdminsDao) Columns() WaAdminsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *WaAdminsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *WaAdminsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *WaAdminsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
