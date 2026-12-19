package roveya

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRewriteOpenAPIRefsRenamesGameCode(t *testing.T) {
	schemas := map[string]any{
		"xr-game-server.dto.gameplatformdto.AppGameStartReq": map[string]any{
			"type":     "object",
			"required": []any{"gameCode"},
			"properties": map[string]any{
				"gameCode": map[string]any{
					"type":        "string",
					"description": "游戏编码(对应第三方 gameId)",
				},
			},
		},
	}
	op := map[string]any{
		"requestBody": map[string]any{
			"content": map[string]any{
				"application/json": map[string]any{
					"schema": map[string]any{
						"$ref": "#/components/schemas/xr-game-server.dto.gameplatformdto.AppGameStartReq",
					},
				},
			},
		},
	}
	renames := map[string]string{"gameCode": "titleCode"}
	rewriteOpenAPIRefs(op, schemas, "/roveya/arcade/rvLaunchTitle", renames, map[string]string{})

	reqRef := op["requestBody"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)["$ref"].(string)
	if reqRef != "#/components/schemas/roveya_arcade_rvLaunchTitle_AppTitleStartReq" {
		t.Fatalf("request $ref = %q", reqRef)
	}
	props := schemas["roveya_arcade_rvLaunchTitle_AppTitleStartReq"].(map[string]any)["properties"].(map[string]any)
	if _, ok := props["gameCode"]; ok {
		t.Fatal("gameCode still present")
	}
	doc := map[string]any{
		"paths": map[string]any{
			"/roveya/arcade/rvLaunchTitle": map[string]any{"post": op},
		},
		"components": map[string]any{"schemas": schemas},
	}
	pruneRoveyaOpenAPIComponents(doc)
	raw, _ := json.Marshal(doc["components"].(map[string]any)["schemas"])
	if strings.Contains(string(raw), "gameCode") {
		t.Fatalf("pruned schemas still contain gameCode: %s", raw)
	}
}

func TestArcadeTitlesOpenAPIRouteMapped(t *testing.T) {
	for _, route := range openAPIDocRoutes {
		if route.OldPath == "/game/appGameList" &&
			route.NewPath == "/roveya/arcade/rvScanTitles" &&
			route.OldMethod == "post" {
			return
		}
	}
	t.Fatal("roveya openapi map missing appGameList -> rvScanTitles")
}

func TestCallScreenshotOpenAPIRouteMapped(t *testing.T) {
	for _, route := range openAPIDocRoutes {
		if route.OldPath == "/call/saveCallScreenshot" &&
			route.NewPath == "/roveya/callpad/rvStoreDirectShot" &&
			route.OldMethod == "post" {
			return
		}
	}
	t.Fatal("roveya openapi map missing saveCallScreenshot")
}