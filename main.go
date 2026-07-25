package main

import (
	_ "demo1/internal/packed"
	"demo1/internal/cmd"
	_ "github.com/Mr-ShiHuaYu/gf/contrib/drivers/mysql/v2"
	"github.com/Mr-ShiHuaYu/gf/v2/os/gctx"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
