package main

import (
	_ "demo1/internal/packed"

	"demo1/internal/cmd"

	"github.com/Mr-ShiHuaYu/gf/v2/os/gctx"
	_ "github.com/mattn/go-sqlite3"
	_ "github.com/Mr-ShiHuaYu/gf/contrib/drivers/sqlitecgo/v2"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
