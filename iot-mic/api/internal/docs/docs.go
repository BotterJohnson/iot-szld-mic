package docs

import (
	"io"
	"net/http"
)

// Handler 只允许读取列明的文档与资源，两个开关独立控制页面和 JSON。
func Handler(internal, open bool) http.Handler {
	files := map[string]string{}
	for prefix, name := range map[string]string{"/swagger/": "internal", "/open/swagger/": "open"} {
		if (name == "internal" && !internal) || (name == "open" && !open) {
			continue
		}
		files[prefix] = "index"
		files[prefix+"swagger.json"] = "swagger/" + name + "/swagger.json"
		for _, asset := range []string{"swagger-ui.css", "swagger-ui-bundle.js"} {
			files[prefix+asset] = "swagger/ui/" + asset
		}
	}
	// 对外路径从固定清单匹配，禁止用请求路径拼接本地文件名。
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, ok := files[r.URL.Path]
		if !ok || (r.Method != "GET" && r.Method != "HEAD") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if file == "index" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, index)
			return
		}
		http.ServeFile(w, r, file)
	})
}

const index = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<title>设备云接口文档</title><link rel="stylesheet" href="./swagger-ui.css"></head>
<body style="margin:0"><div id="swagger-ui"></div>
<script src="./swagger-ui-bundle.js"></script>
<script>SwaggerUIBundle({dom_id:"#swagger-ui",url:"./swagger.json",validatorUrl:null,filter:true,deepLinking:true,docExpansion:"list",queryConfigEnabled:false})</script></body></html>`
