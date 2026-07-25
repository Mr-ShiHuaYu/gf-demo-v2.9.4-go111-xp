package role

import (
	"demo1/internal/dao"
	"demo1/internal/model/entity"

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
	id := r.Get("id")
	roleIds := g.Slice{1, 2, 3, 4, 5} // TODO Auth::getScopeRoleIds(true);
	if id.IsEmpty() {
		var roles []entity.WaRoles
		dao.WaRoles.Ctx(r.Context()).Where("id in (?)", roleIds).Scan(&roles)
		formattedItems := g.Slice{}
		for _, role := range roles {
			formattedItems = append(formattedItems, g.Map{
				"value": role.Id,
				"name":  role.Name,
			})
		}
		r.Response.WriteJsonExit(g.Map{
			"code": 0,
			"msg":  "success",
			"data": formattedItems,
		})
	}
}
