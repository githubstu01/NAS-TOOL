# HalalCloud provider for NAS-TOOL

配置（可在环境变量或 nastool 配置中设置）:

- HALALCLOUD_API_KEY
- HALALCLOUD_API_SECRET
- HALALCLOUD_ENDPOINT (可选, 默认 openapi.2dland.cn)
- HALALCLOUD_TIMEOUT (可选, seconds)
- HALALCLOUD_CONFIG_FILE (可选, SDK token 存储文件)

集成说明:

1. 将 pkg/offline/provider/halalcloud 目录添加到仓库。
2. 在 go.mod 中添加依赖: github.com/halalcloud/golang-sdk-lite（请指定版本），并运行 `go mod tidy`。
3. 在 provider registry 中注册该 provider（已包含 registry 示例）。
4. 在 API 层新增创建任务、查询任务时支持 provider 参数并把 providerTaskID 保存到本地任务记录中。
5. 根据 halalcloud SDK 的具体类型替换 halacloud.go 中的 TODO（请求/响应的确切结构名与字段）。
6. 建议使用 webhook（如果提供方支持）或轮询 Worker 来同步任务状态。

安全与注意事项:

- 对用户提交的 URL 做 SSRF 校验/白名单。
- 不要将 provider secret 暴露到前端。
- 对文件名进行 sanitize，防止路径穿越。
- 添加重试与限速机制以防下载任务占满带宽。