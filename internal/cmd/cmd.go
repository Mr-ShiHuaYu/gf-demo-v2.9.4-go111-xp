package cmd

import (
	"context"
	"demo1/internal/controller/admin"
	"demo1/internal/controller/role"

	"github.com/Mr-ShiHuaYu/gf/v2/frame/g"
	"github.com/Mr-ShiHuaYu/gf/v2/net/ghttp"
	"github.com/Mr-ShiHuaYu/gf/v2/os/gcmd"
)

const (
	MySwaggerUITemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <meta name="description" content="SwaggerUI"/>
    <title>SwaggerUI</title>
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/5.10.5/swagger-ui.min.css" />
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/5.10.5/swagger-ui-bundle.js" crossorigin></script>
<script>
    window.onload = () => {
        window.ui = SwaggerUIBundle({
            url:    '{SwaggerUIDocUrl}',
            dom_id: '#swagger-ui',
        });
    };
</script>
</body>
</html>
`
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()
			s.Use(ghttp.MiddlewareHandlerResponse)
			s.SetNameToUriType(ghttp.UriTypeCamel)
			s.BindObject("/admin", admin.NewController())
			s.BindObject("/role", role.NewController())
			s.SetSwaggerUITemplate(MySwaggerUITemplate)
			s.SetServerRoot("public")
			s.Run()
			return nil
		},
	}
)
