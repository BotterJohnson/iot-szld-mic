package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zeromicro/go-zero/rest"
)

// swaggerSpec 仅解析对照所需的 Swagger 2.0 字段，路径、方法和状态码由契约决定。
type swaggerSpec struct {
	// 每条路径下按请求方法区分参数、认证和响应。
	Paths map[string]map[string]struct {
		Tags        []string
		Consumes    []string
		Produces    []string
		Description string
		// 参数需要区分登录正文、会话 Cookie 和可选的退出令牌。
		Parameters []struct {
			Name, In, Type string
			Required       bool
			Enum           []string
		}
		Security []map[string][]string
		// 按状态码核对响应头、类型和示例。
		Responses map[string]struct {
			Description string
			// 仅提取成功或失败响应的类型引用。
			Schema struct {
				Type string
				Ref  string `json:"$ref"`
			}
			// 响应头区分服务端设置的 Cookie 和 JSON 内容。
			Headers map[string]struct{ Type string }
			// 不同操作的示例结构不同，仅在探活检查中按四个获准字段严格解码。
			Examples map[string]json.RawMessage
		}
	}
	Security []map[string][]string
	// 鉴权声明包含实际请求头名和传递位置。
	SecurityDefinitions map[string]struct{ Name, In, Type string }
	// 每个定义同时校验必填字段与字段类型。
	Definitions map[string]struct {
		Required []string
		// 对照关键字段的类型，避免大整数账号被传成数字。
		Properties map[string]struct{ Type string }
	}
}

// checkHealthDoc 对照实际探活约定，只有存活检查不依赖下游，因此不能列出 503。
func checkHealthDoc(t *testing.T, spec swaggerSpec, path, tag, name string) {
	t.Helper()
	op := spec.Paths[path]["get"]
	if !slices.Equal(op.Tags, []string{tag}) || len(op.Parameters) != 0 || len(op.Security) != 0 || len(spec.Security) != 0 {
		t.Fatalf("%s 的分组、参数或匿名访问声明与探活契约不符", path)
	}
	def := spec.Definitions[name]
	slices.Sort(def.Required)
	if strings.Join(def.Required, ",") != "code,message,ready,traceId" || len(def.Properties) != 4 ||
		def.Properties["code"].Type != "integer" || def.Properties["message"].Type != "string" ||
		def.Properties["ready"].Type != "boolean" || def.Properties["traceId"].Type != "string" {
		t.Fatalf("%s 必填字段或类型不符", name)
	}
	codes := []string{"200", "503"}
	if path == "/health/live" {
		codes = codes[:1]
	}
	if len(op.Responses) != len(codes) {
		t.Fatalf("%s 响应状态码不符，期望 %v", path, codes)
	}
	for _, status := range codes {
		response := op.Responses[status]
		if response.Schema.Ref != "#/definitions/"+name {
			t.Fatalf("%s HTTP %s 未引用 %s", path, status, name)
		}
		code, message := 0, "OK"
		if status == "503" {
			code, message = 503, "服务暂不可用"
		}
		// 使用指针区分零值和示例缺少字段。
		var example struct {
			Code    *int
			Message string
			Ready   *bool
			TraceID string
		}
		decoder := json.NewDecoder(bytes.NewReader(response.Examples["application/json"]))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&example); err != nil {
			t.Fatalf("%s HTTP %s 响应示例不符 %v", path, status, err)
		}
		if example.Code == nil || *example.Code != code || example.Message != message || example.Ready == nil || *example.Ready != (code == 0) {
			t.Fatalf("%s HTTP %s 缺少正确的响应示例", path, status)
		}
		checkTrace(t, example.TraceID)
	}
}

// checkCaptchaDoc 图形仅给出一次性编号、图片与有效期，校验随登录或注册提交。
func checkCaptchaDoc(t *testing.T, spec swaggerSpec) {
	t.Helper()
	op := spec.Paths["/api/v1/auth/captcha"]["get"]
	if len(op.Security) != 0 || len(op.Parameters) != 2 || op.Responses["200"].Schema.Ref != "#/definitions/CaptchaResponse" {
		t.Fatal("图形验证应允许匿名按用途取图")
	}
	purpose, previous := op.Parameters[0], op.Parameters[1]
	if purpose.Name != "purpose" {
		purpose, previous = previous, purpose
	}
	if purpose.Name != "purpose" || purpose.In != "query" || !purpose.Required || !slices.Equal(purpose.Enum, []string{"login", "register"}) ||
		previous.Name != "previousId" || previous.In != "query" || previous.Required {
		t.Fatal("图形验证须声明必填用途和可选旧图编号")
	}
	if op.Responses["429"].Schema.Ref != "#/definitions/BusinessError" {
		t.Fatal("图形验证缺少限流响应")
	}
	fields := spec.Definitions["CaptchaData"].Properties
	if len(fields) != 3 || fields["challengeId"].Type != "string" || fields["image"].Type != "string" || fields["expiresAt"].Type != "integer" {
		t.Fatal("图形验证响应字段超出约定或类型不符")
	}
	point := spec.Definitions["CaptchaPoint"]
	if len(point.Required) != 2 || point.Properties["x"].Type != "integer" || point.Properties["y"].Type != "integer" {
		t.Fatal("验证码横纵坐标都必须是整数")
	}
	for action, name := range map[string]string{"login": "LoginRequest", "register": "RegisterRequest"} {
		req := spec.Definitions[name]
		if !slices.Contains(req.Required, "challengeId") || !slices.Contains(req.Required, "points") || req.Properties["points"].Type != "array" {
			t.Fatalf("%s 缺少必填图形验证字段", name)
		}
		if spec.Paths["/api/v1/auth/"+action]["post"].Responses["400"].Description != "图形验证失败，请重试" {
			t.Fatalf("%s 应使用统一图形验证失败提示", action)
		}
	}
}

// checkRegistrationDoc 注册只接收账号、两次密码和图形验证，成功后不能返回令牌、分配角色或写入会话。
func checkRegistrationDoc(t *testing.T, spec swaggerSpec) {
	t.Helper()
	op := spec.Paths["/api/v1/auth/register"]["post"]
	if len(op.Security) != 0 || len(op.Parameters) != 1 || op.Parameters[0].In != "body" || !op.Parameters[0].Required {
		t.Fatal("自助注册须允许匿名提交必填 JSON 正文")
	}
	req := spec.Definitions["RegisterRequest"]
	slices.Sort(req.Required)
	if strings.Join(req.Required, ",") != "challengeId,confirmPassword,password,points,username" || len(req.Properties) != 5 {
		t.Fatal("注册请求字段或必填声明不符")
	}
	result := spec.Definitions["RegisterData"].Properties
	if op.Responses["200"].Schema.Ref != "#/definitions/RegisterResponse" || len(result) != 1 || result["pendingApproval"].Type != "boolean" {
		t.Fatal("注册结果只能返回待审批标记")
	}
	for _, status := range []string{"400", "403", "409", "429", "500", "503", "504"} {
		if op.Responses[status].Schema.Ref != "#/definitions/BusinessError" {
			t.Fatalf("注册缺少 HTTP %s 错误契约", status)
		}
	}
	for code, response := range op.Responses {
		if _, writes := response.Headers["Set-Cookie"]; writes {
			t.Fatalf("注册 HTTP %s 不应修改 Cookie", code)
		}
	}
}

// checkAvatarDocs 校验持链读取原图与受保护的头像管理接口，管理入口仅从查询参数选择目标端。
func checkAvatarDocs(t *testing.T, spec swaggerSpec) {
	t.Helper()
	media := spec.Paths["/media/avatars/{token}"]
	read := media["get"]
	if len(media) != 1 || len(read.Security) != 0 || len(read.Parameters) != 1 {
		t.Fatal("头像资源只允许凭路径令牌读取")
	}
	token := read.Parameters[0]
	if token.Name != "token" || token.In != "path" || token.Type != "string" || !token.Required {
		t.Error("头像资源需要唯一的必填路径令牌")
	}
	if read.Responses["200"].Schema.Type != "file" || !slices.Equal(read.Produces, []string{"image/jpeg", "image/png", "image/webp", "application/json"}) {
		t.Error("头像资源成功时应直接返回图片")
	}
	for _, code := range []string{"404", "500", "503", "504"} {
		if read.Responses[code].Schema.Ref != "#/definitions/BusinessError" {
			t.Errorf("头像资源缺少 HTTP %s 错误契约", code)
		}
	}
	for _, path := range []string{"/api/v1/account/avatar", "/api/v1/identity/users/{id}/avatar"} {
		admin := strings.Contains(path, "{id}")
		for _, method := range []string{"get", "post", "delete"} {
			op := spec.Paths[path][method]
			if !reflect.DeepEqual(op.Security, []map[string][]string{{"Bearer": {}}}) {
				t.Errorf("%s %s 未要求 Bearer", method, path)
			}
			want := map[string]string{}
			if admin {
				want["id"], want["client"] = "path:string", "query:string"
			}
			if method == "post" {
				want["file"] = "formData:file"
				if !slices.Equal(op.Consumes, []string{"multipart/form-data"}) || op.Responses["413"].Description == "" || op.Responses["413"].Schema.Ref != "" {
					t.Errorf("%s 文件上传应声明 multipart 和无正文的超限响应", path)
				}
			}
			for _, p := range op.Parameters {
				if !p.Required || want[p.Name] != p.In+":"+p.Type {
					t.Errorf("%s %s 参数不符 %s", method, path, p.Name)
				}
				delete(want, p.Name)
			}
			if len(want) != 0 {
				t.Errorf("%s %s 缺少参数 %v", method, path, want)
			}
			if method != "delete" {
				if op.Responses["200"].Schema.Ref != "#/definitions/AvatarLinkResponse" || !slices.Equal(op.Produces, []string{"application/json"}) {
					t.Errorf("%s %s 应返回 JSON 头像链接", method, path)
				}
			} else if op.Responses["200"].Schema.Ref != "#/definitions/AvatarResponse" {
				t.Errorf("%s %s 未声明头像变更结果", method, path)
			}
			if method == "get" && op.Responses["404"].Schema.Ref != "#/definitions/BusinessError" {
				t.Errorf("%s 未声明无头像响应", path)
			}
			if op.Responses["401"].Schema.Ref != "#/definitions/BusinessError" {
				t.Errorf("%s %s 缺少凭证错误结构", method, path)
			}
		}
	}
	if fields := spec.Definitions["AvatarData"].Properties; len(fields) != 1 || fields["hasAvatar"].Type != "boolean" {
		t.Error("移除头像只能返回是否已设置头像")
	}
	fields := spec.Definitions["AvatarLinkData"].Properties
	if len(fields) != 3 || fields["hasAvatar"].Type != "boolean" || fields["avatarUrl"].Type != "string" || fields["avatarExpiresAt"].Type != "integer" {
		t.Error("头像链接结果缺少是否设置、长期地址或兼容过期字段")
	}
	profile := spec.Definitions["Profile"].Properties
	if profile["avatarUrl"].Type != "string" || profile["avatarExpiresAt"].Type != "integer" {
		t.Error("本人资料未声明长期头像地址和兼容过期字段")
	}
}

// checkIdentityDocs 核对管理接口的鉴权、资源编号、统一错误及各模块代表路由。
func checkIdentityDocs(t *testing.T, spec swaggerSpec) {
	t.Helper()
	const prefix = "/api/v1/identity/"
	for _, resource := range []string{"users", "groups", "roles", "menus", "permissions", "roles/{id}/device-scope", "roles/{id}/fields", "device-options", "field-options", "mini/operations"} {
		if _, ok := spec.Paths[prefix+resource]["get"]; !ok {
			t.Errorf("管理文档缺少 GET %s%s", prefix, resource)
		}
	}
	if _, ok := spec.Paths[prefix+"permission-preview"]["post"]; !ok {
		t.Error("管理文档缺少权限预览")
	}
	for path, methods := range spec.Paths {
		if !strings.HasPrefix(path, prefix) {
			continue
		}
		for method, op := range methods {
			if !reflect.DeepEqual(op.Security, []map[string][]string{{"Bearer": {}}}) {
				t.Errorf("%s %s 必须携带 Bearer 令牌", method, path)
			}
			hasID := false
			for _, p := range op.Parameters {
				if p.In == "path" {
					hasID = p.Name == "id" && p.Required && p.Type == "string"
				}
			}
			if hasID != strings.Contains(path, "{id}") {
				t.Errorf("%s %s 路径编号必须为必填字符串", method, path)
			}
			name := strings.TrimPrefix(op.Responses["200"].Schema.Ref, "#/definitions/")
			fields := spec.Definitions[name].Properties
			if _, ok := fields["data"]; !ok || len(fields) != 4 || fields["code"].Type != "integer" || fields["message"].Type != "string" || fields["traceId"].Type != "string" {
				t.Errorf("%s %s 缺少统一成功响应", method, path)
			}
			if conflict, ok := op.Responses["409"]; ok && conflict.Description != "业务冲突" {
				t.Errorf("%s %s 冲突文案应与网关一致", method, path)
			}
			for _, status := range []string{"401", "403", "500", "503", "504"} {
				if op.Responses[status].Schema.Ref != "#/definitions/BusinessError" {
					t.Errorf("%s %s 缺少 HTTP %s 错误响应", method, path, status)
				}
			}
		}
	}
}

// checkDeviceQueryDocs 检查管理端设备查询动作、分页默认值和按权限省略的字段。
func checkDeviceQueryDocs(t *testing.T, spec swaggerSpec) {
	t.Helper()
	for path, result := range map[string]string{"/api/v1/devices": "DeviceListResponse", "/api/v1/devices/{id}": "DeviceDetailResponse"} {
		op := spec.Paths[path]["get"]
		if !reflect.DeepEqual(op.Security, []map[string][]string{{"Bearer": {}}}) ||
			op.Responses["200"].Schema.Ref != "#/definitions/"+result ||
			op.Responses["403"].Schema.Ref != "#/definitions/BusinessError" {
			t.Errorf("%s 设备查询鉴权或返回类型错误", path)
		}
		if result == "DeviceDetailResponse" {
			if len(op.Parameters) != 1 || op.Parameters[0].In != "path" || op.Parameters[0].Name != "id" ||
				!op.Parameters[0].Required || op.Parameters[0].Type != "string" || op.Responses["404"].Schema.Ref != "#/definitions/BusinessError" {
				t.Error("设备详情需要路径主键和统一的不存在响应")
			}
		} else {
			if len(op.Parameters) != 3 {
				t.Error("设备列表只接受关键词和分页")
			}
			for _, param := range op.Parameters {
				if param.In != "query" || param.Required {
					t.Errorf("列表参数 %s 必须是可选的查询参数", param.Name)
				}
			}
		}
	}
	for _, name := range []string{"DeviceSummary", "DeviceDetailData"} {
		if !slices.Equal(spec.Definitions[name].Required, []string{"id"}) {
			t.Errorf("%s 只有设备主键始终可见", name)
		}
	}
}

// checkCatalogDocs 核对目录各动作的独立权限、成功类型、可选筛选项和冲突响应。
func checkCatalogDocs(t *testing.T, spec swaggerSpec) {
	t.Helper()
	for _, resource := range []string{"products", "models", "hardware"} {
		path := "/api/v1/device-catalog/" + resource
		list := spec.Paths[path]["get"]
		response, count := "CatalogListResponse", 4
		if resource == "models" {
			response, count = "CatalogModelListResponse", 5
		}
		if !strings.Contains(list.Description, "device_catalog.read") || len(list.Parameters) != count ||
			!reflect.DeepEqual(list.Security, []map[string][]string{{"Bearer": {}}}) ||
			list.Responses["200"].Schema.Ref != "#/definitions/"+response {
			t.Errorf("%s 查询契约错误", path)
		}
		for _, p := range list.Parameters {
			if p.Required || p.In != "query" {
				t.Errorf("%s 筛选参数 %s 应为可选查询参数", path, p.Name)
			}
		}
		for suffix, method := range map[string]string{"": "post", "/{id}": "put", "/{id}/status": "put"} {
			write := spec.Paths[path+suffix][method]
			if !strings.Contains(write.Description, "device_catalog.write") ||
				!reflect.DeepEqual(write.Security, []map[string][]string{{"Bearer": {}}}) ||
				write.Responses["200"].Schema.Ref != "#/definitions/CatalogWriteResponse" ||
				write.Responses["409"].Schema.Ref != "#/definitions/BusinessError" {
				t.Errorf("%s %s 目录写入契约错误", method, path+suffix)
			}
		}
	}
}

// TestSwaggerContracts 双向核对正式路由与全量文档。仅开放文档按审核清单限制路径、方法和定义。
func TestSwaggerContracts(t *testing.T) {
	t.Chdir("..")
	server := testGatewayWithDocs(t, &probes{}, true, true)
	app := buildHTTP(t, server)
	var all, open swaggerSpec
	for path, spec := range map[string]*swaggerSpec{"/swagger/swagger.json": &all, "/open/swagger/swagger.json": &open} {
		if err := json.Unmarshal(requestDocument(t, app, "GET", path, true), spec); err != nil {
			t.Fatal(err)
		}
	}
	registered := make(map[string]int)
	// go-zero 路由参数写成 :id，goctl 生成 Swagger 时写成 {id}。
	parameter := regexp.MustCompile(`/:([^/]+)`)
	for _, route := range server.Routes() {
		path := parameter.ReplaceAllString(route.Path, "/{$1}")
		registered[strings.ToLower(route.Method)+" "+path]++
	}
	for path, methods := range all.Paths {
		if path == "/test/devices" || path == "/panic" {
			t.Fatalf("测试路由出现在正式契约中 %s", path)
		}
		for method := range methods {
			key := method + " " + path
			if registered[key] != 1 {
				t.Fatalf("%s 注册了 %d 次", key, registered[key])
			}
			delete(registered, key)
		}
	}
	if len(registered) != 0 {
		t.Fatalf("存在未记录的正式路由 %v", registered)
	}
	checkCaptchaDoc(t, all)
	checkIdentityDocs(t, all)
	checkDeviceQueryDocs(t, all)
	checkCatalogDocs(t, all)
	checkAvatarDocs(t, all)
	checkRegistrationDoc(t, all)
	bearer := all.SecurityDefinitions["Bearer"]
	if bearer.Name != "Authorization" || bearer.In != "header" || bearer.Type != "apiKey" || len(open.SecurityDefinitions) != 0 {
		t.Fatal("管理端 Bearer 鉴权声明错误或被发布到开放文档")
	}
	if _, found := all.Definitions["LoginRecord"].Properties["sourceNetwork"]; found ||
		all.Definitions["LoginRecordWithSource"].Properties["sourceNetwork"].Type != "string" ||
		all.Definitions["Profile"].Properties["userId"].Type != "string" || len(all.Definitions["SessionData"].Properties) != 4 {
		t.Fatal("管理端登录来源、账号或会话字段与授权范围不符")
	}
	// 按业务动作比对方法、访问边界与响应类型。
	for _, action := range []struct{ method, path, result string }{
		{"post", "/api/v1/auth/login", "SessionResponse"},
		{"post", "/api/v1/auth/restore", "SessionResponse"},
		{"post", "/api/v1/auth/logout", "LogoutResponse"},
		{"get", "/api/v1/account/me", "ProfileResponse"},
		{"get", "/api/v1/account/login-records", "LoginRecordsResponse"},
		{"get", "/api/v1/account/login-records/sources", "LoginRecordSourcesResponse"},
	} {
		op := all.Paths[action.path][action.method]
		if op.Responses["200"].Schema.Ref != "#/definitions/"+action.result {
			t.Fatalf("%s %s 未声明 %s", action.method, action.path, action.result)
		}
		if op.Responses["401"].Schema.Ref != "#/definitions/BusinessError" || op.Responses["403"].Schema.Ref != "#/definitions/BusinessError" {
			t.Fatalf("%s 未声明凭证或权限错误结构", action.path)
		}
		if action.method == "get" {
			if !reflect.DeepEqual(op.Security, []map[string][]string{{"Bearer": {}}}) || len(op.Parameters) != 0 {
				t.Fatalf("%s 需要 Bearer，且不接收客户端提交的账号", action.path)
			}
			if action.path == "/api/v1/account/me" && strings.Contains(op.Description, "account.view") {
				t.Fatal("读取本人会话身份不应要求额外账号权限")
			}
			continue
		}
		if len(op.Security) != 0 {
			t.Fatalf("%s 不要求 Bearer", action.path)
		}
		if action.path == "/api/v1/auth/restore" {
			for code, response := range op.Responses {
				if _, writes := response.Headers["Set-Cookie"]; writes {
					t.Fatalf("恢复会话 HTTP %s 不应修改 Cookie", code)
				}
			}
		} else if op.Responses["200"].Headers["Set-Cookie"].Type != "string" {
			t.Fatalf("%s 需由服务端设置或清除 Cookie", action.path)
		}
		if action.path == "/api/v1/auth/login" {
			if len(op.Parameters) != 1 || op.Parameters[0].In != "body" || !op.Parameters[0].Required {
				t.Fatal("登录缺少必填正文")
			}
		} else if len(op.Parameters) == 0 || op.Parameters[0].In != "header" || op.Parameters[0].Name != "Cookie" || !op.Parameters[0].Required {
			t.Fatalf("%s 缺少必填会话 Cookie", action.path)
		}
	}
	const public = "/open/v1/health"
	if len(open.Paths) != 1 || len(open.Paths[public]) != 1 || len(open.Definitions) != 1 ||
		!reflect.DeepEqual(open.Paths[public]["get"], all.Paths[public]["get"]) ||
		!reflect.DeepEqual(open.Definitions["OpenStatus"], all.Definitions["OpenStatus"]) {
		t.Fatal("开放文档超出审核范围或与全量文档不一致")
	}
	checkHealthDoc(t, open, public, "外部集成", "OpenStatus")
	checkHealthDoc(t, all, public, "外部集成", "OpenStatus")
	checkHealthDoc(t, all, "/health/live", "网关", "InternalStatus")
	checkHealthDoc(t, all, "/health/ready", "网关", "InternalStatus")
	for service, tag := range map[string]string{
		"identity": "身份与权限", "device": "设备管理", "rhythm": "律动与处方", "platform": "平台公共能力", "integration": "外部集成",
	} {
		checkHealthDoc(t, all, "/health/services/"+service, tag, "InternalStatus")
	}
}

// requestDocument 通过网关的未匹配路由分支请求文档，同时检查关闭时的 HTTP 状态。
func requestDocument(t *testing.T, app *rest.Serverless, method, path string, enabled bool) []byte {
	t.Helper()
	w := httptest.NewRecorder()
	app.Serve(w, httptest.NewRequest(method, path, nil))
	want := http.StatusNotFound
	if enabled {
		want = http.StatusOK
	}
	if w.Code != want {
		t.Fatalf("%s %s 返回 %d，期望 %d", method, path, w.Code, want)
	}
	if enabled && w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%s %s 未禁止缓存", method, path)
	}
	return w.Body.Bytes()
}

// TestSwaggerSwitches 从模块根读取实际离线资源，验证开关、方法和目录边界，探活不受开关影响。
func TestSwaggerSwitches(t *testing.T) {
	t.Chdir("..")
	for _, switches := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
		internal, open := switches[0], switches[1]
		var p probes
		app := buildHTTP(t, testGatewayWithDocs(t, &p, internal, open))
		checkHealth(t, app, "/health/live", 200)
		checkHealth(t, app, "/open/v1/health", 200)
		p.checkCalls(t, "文档开关", [5]int32{0, 0, 0, 0, 1})
		// 每个文档入口独立映射其目录和开关。
		for _, doc := range []struct {
			prefix, dir string
			enabled     bool
		}{{"/swagger/", "internal", internal}, {"/open/swagger/", "open", open}} {
			for resource, file := range map[string]string{
				"":                     "",
				"swagger.json":         "swagger/" + doc.dir + "/swagger.json",
				"swagger-ui.css":       "swagger/ui/swagger-ui.css",
				"swagger-ui-bundle.js": "swagger/ui/swagger-ui-bundle.js",
			} {
				path := doc.prefix + resource
				requestDocument(t, app, "POST", path, false)
				requestDocument(t, app, "HEAD", path, doc.enabled)
				body := requestDocument(t, app, "GET", path, doc.enabled)
				if !doc.enabled {
					continue
				}
				if resource == "" {
					for _, marker := range []string{"SwaggerUIBundle", "./swagger.json", "./swagger-ui.css", "./swagger-ui-bundle.js", "queryConfigEnabled:false"} {
						if !bytes.Contains(body, []byte(marker)) {
							t.Fatalf("%s 缺少 %s", path, marker)
						}
					}
				} else if expected, err := os.ReadFile(file); err != nil || len(expected) == 0 || !bytes.Equal(body, expected) {
					t.Fatalf("%s 未提供对应文件 %s，读取错误 %v", path, file, err)
				}
			}
			for _, suffix := range []string{"LICENSE", "internal/swagger.json", "../internal/swagger.json", "%2e%2e%2finternal%2fswagger.json"} {
				requestDocument(t, app, "GET", doc.prefix+suffix, false)
			}
		}
	}
}
