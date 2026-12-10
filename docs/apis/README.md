# API 文档

本文档由 `goctl api doc` 从各服务入口 `.api` 生成后人工润色，字段与类型以 `.api` 定义为准。

## 服务一览

| 服务 | 文档 | 默认端口 | 说明 |
|------|------|----------|------|
| system | [system.md](./system.md) | 8888 | 管理端底座（RBAC、审计、配置等） |
| portal | [portal.md](./portal.md) | 8890 | 门户端（注册、个人中心等） |
| demoservice | [demoservice.md](./demoservice.md) | 8889 | 扩服务示例（生产环境应限制访问） |

完整 URL 形态：`http://host:{port}/api/v1/...`

## 统一响应包络

除文件流 / 导出等特殊接口外，JSON 接口统一为：

```json
{
  "code": 200,
  "message": "成功",
  "data": { }
}
```

- 成功：`code = 200`，业务体在 `data`（各接口文档中的 Response 即 `data` 结构）。
- 业务失败：通常仍 HTTP 200，`code` 为业务错误码（如 400/401/403/-1），`message` 为可读错误；**`data` 恒为 `null`（字段常驻）**。
- 入参绑定失败：`code = 400`，`message = 请求参数无效`，`data: null`。

实现见 `common/response/response.go`。

| 场景 | HTTP | 体 |
|------|------|-----|
| 成功 JSON | 200 | `{ "code": 200, "message": "成功", "data": ... }` |
| 业务失败 / 鉴权失败 | 200 | `{ "code": 非200, "message": "...", "data": null }` |
| 入参绑定失败 | 200 | `{ "code": 400, "message": "请求参数无效", "data": null }` |
| 文件流 / CSV 导出 / 头像字节 | 200 | 原始字节，**不走**包络 |

## Swagger（默认关闭）

各服务可用 Swagger UI 调试（规范已按上述包络后处理，`message` 而非 goctl 默认 `msg`）。

| 项 | 说明 |
|----|------|
| 开关 | yaml `Swagger.Enabled`（默认 `false`）；或环境变量 `SYSTEM_SWAGGER_ENABLED` / `PORTAL_SWAGGER_ENABLED` / `DEMOSERVICE_SWAGGER_ENABLED` |
| UI | `http://host:{port}/swagger/` |
| 规范 | `http://host:{port}/swagger/doc.json` |
| 生产 | **务必关闭**；关闭时不注册路由 |
| Authorize | 填登录返回的**裸 token**，禁止加 `Bearer ` 前缀 |
| 重新生成 | `bash scripts/gen_swagger.sh`（goctl + 包络/流式后处理） |

## 鉴权约定

| 标注 | 含义 |
|------|------|
| 公开 | 无 `Auth` 中间件，可匿名访问（仍可能有限流） |
| Auth | 需登录 Token |
| Auth + OperLog | 需登录，并记录操作日志 |

敏感操作可能额外要求请求头 `X-Reauth-Ticket`（二次确认）。

## 分页惯例

列表类接口常见：

- 入参（form）：`page`、`page_size`（string），以及可选筛选字段
- 响应：`items`、`page`、`page_size`、`total`（多为 string）

## 重新生成提示

因部分 `desc/*.api` 交叉引用类型、单独解析会失败，需以入口 `.api`（带 import）为解析根，例如将 `desc` 置于扫描目录外再执行：

```bash
goctl api doc --dir <仅含入口.api的目录> --o /tmp/light-gozero-api-doc/<service>
```

润色结果以本目录为准，勿直接提交 goctl 碎文件。
