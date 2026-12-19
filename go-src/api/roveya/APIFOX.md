# Roveya App → Apifox 导入

与 Sofie / Mivya 相同：**仅本地** `config/local` 开启独立 OpenAPI；测试 / 审核 / 正式配置**不要**加 `roveyaOpenapiPath`。

## 前置

1. 使用 `config/local` 启动 Go（默认端口 **9443**，见 `pub-tool/go-local/start.bat`）。
2. 确认 `config/local/config.yaml` 已配置：
   - `server.roveyaOpenapiPath`
   - `server.roveyaSwaggerPath`（浏览器预览，可选）

当前路径（与 Mivya 同前缀、不同后缀）：

| 用途 | 配置项 | 路径 |
| --- | --- | --- |
| OpenAPI JSON（Apifox 导入用） | `roveyaOpenapiPath` | `/f9acdb1da4ed11ecc115d613e291af14-roveya-api.json` |
| Swagger UI | `roveyaSwaggerPath` | `/f9acdb1da4ed11ecc115d613e291af14-roveya-swagger` |

## 方式一：Apifox 按 URL 导入（推荐）

1. Apifox → **项目设置** → **导入** → **OpenAPI** → **URL 导入**。
2. 填写（本地 HTTPS 自签证书需允许不安全或跳过校验）：

   `https://127.0.0.1:9443/f9acdb1da4ed11ecc115d613e291af14-roveya-api.json`

3. 建议单独建 **Roveya** 项目或独立分组，勿与旧 App / Sofie / Mivya 文档混在同一分组，避免路径冲突。
4. 导入后检查 `info.title` 为 **Roveya App API**，路径前缀均为 `/roveya/...`。

接口对照表见：`go-src/api/roveya/README.md`、`go-src/api/MIVYA_ROVEYA_MAPPING.md`。

## 方式二：先导出文件再导入

本地服务已启动时，在仓库根目录执行：

```bat
pub-tool\go-local\export-app-openapi.bat
```

会生成 `go-build\roveya-openapi.json`（同时导出旧 App / Sofie / Mivya）。Apifox 选 **文件导入** 选该 JSON。

## 文档说明

- 由 `api/roveya/openapi.go` 从**旧 App OpenAPI** 按 `openapi_map_gen.go` 克隆路径；请求体字段默认与旧接口一致。
- **标题类**接口在文档中将 `gameCode` 展示为 `titleCode`（路径 `POST /roveya/arcade/rvScanTitles`、`POST /roveya/arcade/rvLaunchTitle`）。
- **multipart**（创建房间、上传头像、短视频、通话截屏等）已并入 OpenAPI（`MergeOpenApiRawHandlerRoutes`），路径用 Roveya 新地址。
- 改接口映射后：先 `python go-src/api/sofie/gen_sofie.py`，再**重新导入** Apifox，否则仍是旧路径。

## 仅 Roveya、无旧路径

| 说明 | 方法 | 路径 |
| --- | --- | --- |
| AppsFlyer 购买阶段 | POST | `/roveya/trace/rvSignalAppsFlyerPurchaseStage` |

## 环境变量 / 服务器地址

Apifox 环境里可把 **前置 URL** 设为 `https://127.0.0.1:9443`（本地）或测试服域名；接口 path 已含 `/roveya/...`，勿重复加前缀。