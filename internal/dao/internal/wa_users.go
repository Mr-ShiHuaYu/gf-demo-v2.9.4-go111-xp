// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/Mr-ShiHuaYu/gf/v2/database/gdb"
	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
)

// WaUsersDao is the data access object for the table wa_users.
type WaUsersDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  WaUsersColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// WaUsersColumns defines and stores column names for the table wa_users.
type WaUsersColumns struct {
	Id        string // 主键
	Username  string // 用户名
	Nickname  string // 昵称
	Password  string // 密码
	Sex       string // 性别
	Avatar    string // 头像
	Email     string // 邮箱
	Mobile    string // 手机
	Level     string // 等级
	Birthday  string // 生日
	Money     string // 余额(元)
	Score     string // 积分
	LastTime  string // 登录时间
	LastIp    string // 登录ip
	JoinTime  string // 注册时间
	JoinIp    string // 注册ip
	Token     string // token
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Role      string // 角色
	Status    string // 禁用
}

// waUsersColumns holds the columns for the table wa_users.
var waUsersColumns = WaUsersColumns{
	Id:        "id",
	Username:  "username",
	Nickname:  "nickname",
	Password:  "password",
	Sex:       "sex",
	Avatar:    "avatar",
	Email:     "email",
	Mobile:    "mobile",
	Level:     "level",
	Birthday:  "birthday",
	Money:     "money",
	Score:     "score",
	LastTime:  "last_time",
	LastIp:    "last_ip",
	JoinTime:  "join_time",
	JoinIp:    "join_ip",
	Token:     "token",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Role:      "role",
	Status:    "status",
}

// NewWaUsersDao creates and returns a new DAO object for table data access.
func NewWaUsersDao(handlers ...gdb.ModelHandler) *WaUsersDao {
	return &WaUsersDao{
		group:    "default",
		table:    "wa_users",
		columns:  waUsersColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *WaUsersDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *WaUsersDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *WaUsersDao) Columns() WaUsersColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *WaUsersDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *WaUsersDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *WaUsersDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
