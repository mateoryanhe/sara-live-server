package controller

import (
	"context"

	"xr-game-server/core/httpserver"
	"xr-game-server/dto/usersegmentgreetscriptdto"
	"xr-game-server/module/usersegmentgreetscript"
)

const UserSegmentGreetScriptCMSUrl = "/userSegmentGreetScript"

type UserSegmentGreetScriptCMSController struct{}

func initUserSegmentGreetScriptCMSController() {
	httpserver.RegCMS(UserSegmentGreetScriptCMSUrl, &UserSegmentGreetScriptCMSController{})
}

func (c *UserSegmentGreetScriptCMSController) GetUserSegmentGreetScripts(ctx context.Context, req *usersegmentgreetscriptdto.GetUserSegmentGreetScriptsReq) (*usersegmentgreetscriptdto.GetUserSegmentGreetScriptsRes, error) {
	return usersegmentgreetscript.GetScripts(ctx, req)
}

func (c *UserSegmentGreetScriptCMSController) SaveUserSegmentGreetScripts(ctx context.Context, req *usersegmentgreetscriptdto.SaveUserSegmentGreetScriptsReq) (*usersegmentgreetscriptdto.SaveUserSegmentGreetScriptsRes, error) {
	return usersegmentgreetscript.SaveScripts(ctx, req)
}