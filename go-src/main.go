package main

import (
	"xr-game-server/api/mivya"
	"xr-game-server/api/roveya"
	"xr-game-server/api/sofie"
	"xr-game-server/controller"
	"xr-game-server/core"
	"xr-game-server/core/shutdown"
	"xr-game-server/core/startup"
	"xr-game-server/core/xrpool"
	"xr-game-server/dao"
	"xr-game-server/entity"
	"xr-game-server/module"

	"github.com/gogf/gf/v2/os/gctx"
)

func main() {
	ctx := gctx.New()
	defer xrpool.RecoverMain(ctx, "main")

	startup.MarkBegin()
	//底层框架初始化
	core.Init()
	//数据库表结构初始化
	entity.Init()
	//数据库组件初始化
	dao.Init()
	//service模块初始化
	module.Init()
	sofie.Init()
	mivya.Init()
	roveya.Init()
	controller.Init()
	//阻塞 main,等待进程退出(GF 信号处理与热重启).
	shutdown.ListenShutdown()
}
