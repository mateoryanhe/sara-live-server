package httpserver

// RegAPIHandler 等裸 Handler 不会进入 GoFrame GetOpenApi(); 导出 App/Sofie 文档时在此补全 multipart 接口.

const (
	openAPISchemaLiveRoomDTO    = "xr-game-server.dto.liveroomdto."
	openAPISchemaUserInfoDTO    = "xr-game-server.dto.userinfodto."
	openAPISchemaShortVideoDTO  = "xr-game-server.dto.shortvideodto."
	openAPISchemaAnchorPhotoDTO = "xr-game-server.dto.anchorphotodto."
	openAPISchemaAnchorVideoDTO = "xr-game-server.dto.anchorvideodto."
	openAPISchemaCallDTO        = "xr-game-server.dto.calldto."
)

// MergeOpenApiRawHandlerRoutes 向 OpenAPI 文档补全裸 Handler 路由及对应 components.schemas.
func MergeOpenApiRawHandlerRoutes(doc map[string]any) error {
	if doc == nil {
		return nil
	}
	paths, _ := doc["paths"].(map[string]any)
	if paths == nil {
		paths = map[string]any{}
		doc["paths"] = paths
	}
	schemas := ensureOpenAPIComponentSchemas(doc)
	mergeCreateLiveRoomOpenAPI(paths, schemas)
	mergeUploadAvatarOpenAPI(paths, schemas)
	mergeSaveCallScreenshotOpenAPI(paths, schemas)
	mergeUploadOneToOneCoverOpenAPI(paths, schemas)
	mergeUploadAnchorPhotoOpenAPI(paths, schemas)
	mergeUploadAnchorVideoOpenAPI(paths, schemas)
	mergeAppPublishShortVideoOpenAPI(paths, schemas)
	return nil
}

func ensureOpenAPIComponentSchemas(doc map[string]any) map[string]any {
	components, _ := doc["components"].(map[string]any)
	if components == nil {
		components = map[string]any{}
		doc["components"] = components
	}
	schemas, _ := components["schemas"].(map[string]any)
	if schemas == nil {
		schemas = map[string]any{}
		components["schemas"] = schemas
	}
	return schemas
}

func mergeCreateLiveRoomOpenAPI(paths, schemas map[string]any) {
	reqName := openAPISchemaLiveRoomDTO + "CreateLiveRoomReq"
	resName := openAPISchemaLiveRoomDTO + "CreateLiveRoomRes"
	schemas[reqName] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title":                 openAPIStringProp("直播间标题"),
			"cover":                 openAPIBinaryProp("封面图片文件"),
			"notice":                openAPIStringProp("公告"),
			"category":              openAPIUintProp("分类(1=hot,2=game,5=语聊房,默认1)", "uint8"),
			"voiceChatMicMode":      openAPIUintProp("语聊上麦方式(1=自由,2=申请,3=房主单麦;category=5时有效,默认1)", "uint8"),
			"voiceChatMicSeatCount": openAPIUintProp("语聊麦位总数(含主播位;category=5时有效,2~25,0或不传=默认25)", "uint8"),
			"tagId":                 openAPIUintProp("直播间标签ID", "uint64"),
			"gameCodes":             openAPIStringProp("推荐游戏编码(可多次传 gameCodes 或 gameCodes[];仅 category=2 有效)"),
			"ticket":                openAPINumberProp("直播间来源视频通话门票价格(钻石)", "float64", 0),
			"billing":               openAPINumberProp("视频通话价格(每分钟钻石)", "float64", nil),
			"privateInviteType":     openAPIUintProp("视频通话邀请类型(1=接受所有人,3=拒绝所有人,0或不传时 category=1 默认3 其他默认1)", "uint8"),
		},
	}
	schemas[resName] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"roomId":  openAPIStringProp("直播间ID"),
			"guildId": openAPIStringProp("所属工会ID"),
		},
	}
	paths["/liveRoom/create"] = map[string]any{
		"post": openAPIMultipartPostOp(
			"创建直播间",
			[]string{"直播间"},
			"服务端 MultipartReader 流式解析(不经过 GoFrame Bind); 实际 Handler 为 handleCreateLiveRoom.",
			reqName,
			resName,
		),
	}
}

func mergeUploadAvatarOpenAPI(paths, schemas map[string]any) {
	reqName := openAPISchemaUserInfoDTO + "UploadAvatarReq"
	resName := openAPISchemaUserInfoDTO + "UploadAvatarRes"
	schemas[reqName] = map[string]any{
		"type":     "object",
		"required": []any{"file"},
		"properties": map[string]any{
			"file": openAPIBinaryProp("头像图片文件"),
		},
	}
	schemas[resName] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"avatar": openAPIStringProp("头像文件名"),
		},
	}
	paths["/userInfo/uploadAvatar"] = map[string]any{
		"post": openAPIMultipartPostOp(
			"上传用户头像",
			[]string{"用户基础信息"},
			"服务端 MultipartReader 流式解析; form 字段名须为 file.",
			reqName,
			resName,
		),
	}
}

func mergeSaveCallScreenshotOpenAPI(paths, schemas map[string]any) {
	reqName := openAPISchemaCallDTO + "SaveCallScreenshotReq"
	resName := openAPISchemaCallDTO + "SaveCallScreenshotRes"
	schemas[reqName] = map[string]any{
		"type":     "object",
		"required": []any{"orderId", "file"},
		"properties": map[string]any{
			"orderId": openAPIStringProp("通话订单ID"),
			"file":    openAPIBinaryProp("截屏图片文件"),
		},
	}
	schemas[resName] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"success":  map[string]any{"type": "boolean", "description": "校验通过并已交给协程池"},
			"orderId":  openAPIStringProp("通话订单ID"),
			"imageUrl": openAPIStringProp("即将写入的本周目录截屏地址"),
		},
	}
	paths["/call/saveCallScreenshot"] = map[string]any{
		"post": openAPIMultipartPostOp(
			"存储1v1通话截屏",
			[]string{"通话"},
			"multipart 字段 orderId 与 file。校验通过后把写云桶和入库丢进协程池，接口立即返回。",
			reqName,
			resName,
		),
	}
}

func mergeUploadOneToOneCoverOpenAPI(paths, schemas map[string]any) {
	resName := openAPISchemaLiveRoomDTO + "UploadOneToOneCoverRes"
	schemas["UploadOneToOneCoverReq"] = map[string]any{
		"type":     "object",
		"required": []any{"file"},
		"properties": map[string]any{
			"file": openAPIBinaryProp("1v1封面图片"),
		},
	}
	schemas[resName] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"url":   openAPIStringProp("1v1封面完整URL"),
			"cover": openAPIStringProp("1v1封面对象名(用于 createOneToOne)"),
		},
	}
	paths["/liveRoom/uploadOneToOneCover"] = map[string]any{
		"post": openAPIMultipartPostOp(
			"上传1v1房间封面(纯上传)",
			[]string{"直播间"},
			"仅主播;不写入头像/相册; form 字段名须为 file; 返回 url 与 cover 对象名.",
			"UploadOneToOneCoverReq",
			resName,
		),
	}
}

func mergeUploadAnchorPhotoOpenAPI(paths, schemas map[string]any) {
	reqName := openAPISchemaAnchorPhotoDTO + "UploadPhotoReq"
	resName := openAPISchemaAnchorPhotoDTO + "UploadPhotoRes"
	schemas[reqName] = map[string]any{
		"type":     "object",
		"required": []any{"file"},
		"properties": map[string]any{
			"file": openAPIBinaryProp("相册照片文件(可重复多个同名 file 字段一次传多张)"),
		},
	}
	schemas[resName] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"list": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id":    openAPIStringProp("照片ID"),
						"photo": openAPIStringProp("照片完整URL"),
					},
				},
			},
		},
	}
	paths["/anchorPhoto/upload"] = map[string]any{
		"post": openAPIMultipartPostOp(
			"上传主播相册照片(可多张)",
			[]string{"主播相册"},
			"服务端 MultipartReader 流式解析; form 字段名均为 file,可传多个; 每主播最多100张,超限整批失败.",
			reqName,
			resName,
		),
	}
}

func mergeUploadAnchorVideoOpenAPI(paths, schemas map[string]any) {
	reqName := openAPISchemaAnchorVideoDTO + "UploadVideoReq"
	resName := openAPISchemaAnchorVideoDTO + "UploadVideoRes"
	schemas[reqName] = map[string]any{
		"type":     "object",
		"required": []any{"file", "price"},
		"properties": map[string]any{
			"file":        openAPIBinaryProp("相册视频文件(mp4,仅1个)"),
			"price":       openAPINumberProp("钻石价格(0=免费)", "float64", nil),
			"description": openAPIStringProp("描述(可空,最多200字)"),
			"cover":       openAPIStringProp("封面(可空,原样存储)"),
			"fileType":    openAPIStringProp("文件类型(可空,原样存储)"),
			"duration":    openAPIStringProp("视频秒数(可空,原样解析,非法为0)"),
		},
	}
	schemas[resName] = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"id":          openAPIStringProp("视频ID"),
			"video":       openAPIStringProp("视频完整URL"),
			"cover":       openAPIStringProp("封面(原样返回)"),
			"fileType":    openAPIStringProp("文件类型(原样返回)"),
			"duration":    openAPIUintProp("视频秒数", "uint32"),
			"price":       openAPINumberProp("钻石价格", "float64", nil),
			"description": openAPIStringProp("描述(可空)"),
		},
	}
	paths["/anchorVideo/upload"] = map[string]any{
		"post": openAPIMultipartPostOp(
			"上传主播相册视频(单个)",
			[]string{"主播视频"},
			"multipart: file(仅1个)+price(必填)+description/cover/fileType/duration(可空); cover与fileType原样存储.",
			reqName,
			resName,
		),
	}
}

func mergeAppPublishShortVideoOpenAPI(paths, schemas map[string]any) {
	reqName := openAPISchemaShortVideoDTO + "AppPublishShortVideoReq"
	resName := openAPISchemaShortVideoDTO + "AppPublishShortVideoRes"
	schemas[reqName] = map[string]any{
		"type":     "object",
		"required": []any{"file"},
		"properties": map[string]any{
			"file":             openAPIBinaryProp("短视频文件(必填,仅支持 mp4)"),
			"previewFile":      openAPIBinaryProp("试看视频文件(可选,仅支持 mp4)"),
			"cover":            openAPIBinaryProp("封面图片(可选)"),
			"title":            openAPIStringProp("标题"),
			"isPaid":           openAPIUintProp("是否付费", "uint8"),
			"payDiamond":       openAPINumberProp("付费钻石", "float64", nil),
			"categoryId":       openAPIIntProp("分类ID"),
			"source":           openAPIUintProp("来源", "uint8"),
			"duration":         openAPIUintProp("时长(秒)", "uint32"),
			"freeWatchSeconds": openAPIUintProp("免费试看秒数", "uint32"),
		},
	}
	if _, ok := schemas[resName]; !ok {
		schemas[resName] = map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id":           openAPIStringProp("短视频 ID"),
				"video":        openAPIStringProp("视频完整URL"),
				"previewVideo": openAPIStringProp("试看视频完整URL,未上传时为空"),
				"cover":        openAPIStringProp("封面完整URL"),
			},
		}
	}
	paths["/shortVideo/appPublishShortVideo"] = map[string]any{
		"post": openAPIMultipartPostOp(
			"App流式上传并发布短视频",
			[]string{"短视频"},
			"服务端 MultipartReader 边读边写落盘; 不走 GoFrame Bind.",
			reqName,
			resName,
		),
	}
}

func openAPIMultipartPostOp(summary string, tags []string, description, reqSchema, resSchema string) map[string]any {
	tagSlice := make([]any, len(tags))
	for i, t := range tags {
		tagSlice[i] = t
	}
	op := map[string]any{
		"summary": summary,
		"tags":    tagSlice,
		"requestBody": map[string]any{
			"content": map[string]any{
				"multipart/form-data": map[string]any{
					"schema": map[string]any{
						"$ref":        "#/components/schemas/" + reqSchema,
						"description": "",
					},
				},
			},
		},
		"responses": map[string]any{
			"200": map[string]any{
				"description": "",
				"content": map[string]any{
					"application/json": map[string]any{
						"schema": map[string]any{
							"$ref":        "#/components/schemas/" + resSchema,
							"description": "",
						},
					},
				},
			},
		},
	}
	if description != "" {
		op["description"] = description
	}
	return op
}

func openAPIStringProp(description string) map[string]any {
	return map[string]any{
		"type":        "string",
		"format":      "string",
		"description": description,
	}
}

func openAPIBinaryProp(description string) map[string]any {
	return map[string]any{
		"type":        "string",
		"format":      "binary",
		"description": description,
	}
}

func openAPIUintProp(description, format string) map[string]any {
	return map[string]any{
		"type":        "integer",
		"format":      format,
		"description": description,
	}
}

func openAPIIntProp(description string) map[string]any {
	return map[string]any{
		"type":        "integer",
		"format":      "int",
		"description": description,
	}
}

func openAPINumberProp(description, format string, minimum any) map[string]any {
	prop := map[string]any{
		"type":        "number",
		"format":      format,
		"description": description,
	}
	if minimum != nil {
		prop["minimum"] = minimum
	}
	return prop
}
