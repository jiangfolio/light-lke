package swaggerui

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest"
)

const (
	pathUI      = "/swagger/"
	pathIndex   = "/swagger/index.html"
	pathDocJSON = "/swagger/doc.json"
)

// Register 在 enabled 时挂载 Swagger UI 与规范 JSON；关闭时不注册任何路由。
func Register(server *rest.Server, enabled bool, docJSON []byte) {
	// 1. 生产默认关闭：不暴露文档端点
	if !enabled || server == nil || len(docJSON) == 0 {
		return
	}

	// 2. 提供 OpenAPI/Swagger JSON（已按本仓库包络后处理）
	server.AddRoutes([]rest.Route{
		{
			Method: http.MethodGet,
			Path:   pathDocJSON,
			Handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				_, _ = w.Write(docJSON)
			},
		},
		{
			Method:  http.MethodGet,
			Path:    pathUI,
			Handler: serveIndex,
		},
		{
			Method:  http.MethodGet,
			Path:    pathIndex,
			Handler: serveIndex,
		},
	})
}

func serveIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexHTML))
}

// indexHTML 使用 CDN 加载 swagger-ui，规范地址为同源 /swagger/doc.json。
const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <title>API Swagger</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css" />
  <style>body{margin:0} .topbar{display:none}</style>
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js" crossorigin></script>
<script>
window.onload = function () {
  window.ui = SwaggerUIBundle({
    url: "/swagger/doc.json",
    dom_id: "#swagger-ui",
    deepLinking: true,
    presets: [SwaggerUIBundle.presets.apis],
    layout: "BaseLayout"
  });
};
</script>
</body>
</html>
`
