package admin

import (
	"demo1/internal/dao"
	"demo1/internal/model/do"
	"demo1/internal/model/entity"
	"fmt"
	"strings"

	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
	"github.com/Mr-ShiHuaYu/gf/v2/net/ghttp"
)

type Controller struct{}

func NewController() *Controller {
	return &Controller{}
}

func (c *Controller) Index(r *ghttp.Request) {
	_ = r.Response.WriteTpl("admin/index.html")
}

func (c *Controller) Select(r *ghttp.Request) {
	///admin/select?page=1&limit=10
	page := r.GetQuery("page", 1).Int()
	model := dao.WaAdmins.Ctx(r.Context())
	limit := r.GetQuery("limit", 10).Int()
	var admins []entity.WaAdmins
	var count int
	_ = model.Page(page, limit).ScanAndCount(&admins, &count, true)
	r.Response.WriteJsonExit(g.Map{
		"code":  0,
		"count": count,
		"data":  admins,
		"msg":   "ok",
	})
}

func (c *Controller) Update(r *ghttp.Request) {
	model := dao.WaAdmins.Ctx(r.Context())
	admins := do.WaAdmins{
		Nickname: "超级管理员",
	}
	result, _ := model.Where("id", 1).Update(admins)
	id, _ := result.LastInsertId()
	r.Response.WriteJsonExit(g.Map{
		"id": id,
	})
}

func (c *Controller) Get(r *ghttp.Request) {
	model := dao.WaAdmins.Ctx(r.Context())
	one := entity.WaAdmins{}
	_ = model.Where("id", 11).Scan(&one)
	r.Response.WriteJsonExit(one)
	//one, _ := model.One("id", 2)
	//if one.IsEmpty() {
	//	r.Response.WriteJsonExit(g.Map{
	//		"code": 1,
	//		"msg":  "not found",
	//	})
	//	return
	//}
	//r.Response.WriteJsonExit(one)
}

func (c *Controller) Insert(r *ghttp.Request) {
	fmt.Println("r.Method->", r.Method)
	if r.Method == "POST" {
		data := r.GetMap()
		delete(data, "id")
		fmt.Println(data)
		model := dao.WaAdmins.Ctx(r.Context())
		adminId, _ := model.InsertAndGetId(data)
		roleIdsStr := r.Get("roles").String()
		roleIds := strings.Split(roleIdsStr, ",")
		if len(roleIds) == 0 {
			r.Response.WriteJsonExit(g.Map{
				"code": 1,
				"msg":  "至少选择一个角色组",
			})
			return
		}
		ctx := dao.WaAdminRoles.Ctx(r.Context())
		_, _ = ctx.Where("admin_id", adminId).Delete()
		for _, roleId := range roleIds {
			_, _ = ctx.Insert(do.WaAdminRoles{
				AdminId: adminId,
				RoleId:  roleId,
			})
		}
		r.Response.WriteJsonExit(g.Map{
			"code": 0,
			"msg":  "ok",
			"data": g.Map{
				"id": adminId,
			},
		})
	}
	r.Response.WriteTpl("admin/insert.html")
}
