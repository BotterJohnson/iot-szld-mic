package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"github.com/zeromicro/go-zero/rest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	grpcstatus "google.golang.org/grpc/status"
)

// TestAvatarRequiresSession 确认六个头像管理入口先验会话，未登录时不解析正文或请求下游。
func TestAvatarRequiresSession(t *testing.T) {
	// 不配置下游客户端，任何意外分派都会触发错误响应。
	app := buildHTTP(t, newGateway(testConfig(t), func(config.Config) *svc.ServiceContext { return &svc.ServiceContext{} }))
	for _, path := range []string{"/api/v1/account/avatar", "/api/v1/identity/users/42/avatar?client=web"} {
		for _, method := range []string{"GET", "POST", "DELETE"} {
			w := httptest.NewRecorder()
			app.Serve(w, httptest.NewRequest(method, path, nil))
			if w.Code != 401 || w.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Errorf("%s %s 未登录得到 %d", method, path, w.Code)
			}
		}
	}
}

// 测试只使用合成的媒体地址，方便在日志中逐项检查敏感值。
const (
	avatarToken  = "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"
	avatarPath   = "/media/avatars/" + avatarToken
	avatarOrigin = "https://avatars.example.test"
	avatarURL    = avatarOrigin + avatarPath
)

// avatarIdentity 模拟当前绑定，捕获身份服务收到的主体、目标及上传预检。
type avatarIdentity struct {
	identityStub
	key        string
	url        string
	nextURL    string
	resolve    *identity.ResolveAvatarRequest
	resolved   *identity.ResolveAvatarReply
	resolveErr error
	get        *identity.GetAvatarRequest
	set        *identity.SetAvatarRequest
	remove     *identity.RemoveAvatarRequest
	denied     bool
	bindErr    error
}

// TestAvatarWrongScope 即使有另一套头像权限，也不能跨越本人和管理入口。
func TestAvatarWrongScope(t *testing.T) {
	app, id, files := avatarGateway(t, "user.read", "user.update")
	for _, path := range []string{"/api/v1/account/avatar", "/api/v1/identity/users/9/avatar?client=web"} {
		for _, method := range []string{"GET", "POST", "DELETE"} {
			if w := adminRequest(app, method, path, ""); w.Code != 403 {
				t.Fatalf("未拦截权限错配 %s %s %d", method, path, w.Code)
			}
		}
		id.session.Profile.Permissions = []string{"account.view"}
	}
	if id.get != nil || id.remove != nil || files.store != nil {
		t.Fatal("权限错配时仍调用头像服务")
	}
}

// GetAvatar 仅在读取时返回当前对象键和地址，上传前可以拒绝超范围管理。
func (s *avatarIdentity) GetAvatar(_ context.Context, in *identity.GetAvatarRequest, _ ...grpc.CallOption) (*identity.AvatarReply, error) {
	s.get = in
	if s.denied {
		return nil, status.ErrForbidden
	}
	if in.ForUpdate {
		return &identity.AvatarReply{}, nil
	}
	return &identity.AvatarReply{ObjectKey: s.key, AvatarUrl: s.url}, nil
}

// SetAvatar 绑定已存储对象并返回实际变动。
func (s *avatarIdentity) SetAvatar(_ context.Context, in *identity.SetAvatarRequest, _ ...grpc.CallOption) (*identity.AvatarReply, error) {
	if s.bindErr != nil {
		return nil, s.bindErr
	}
	s.set, s.key, s.url = in, in.ObjectKey, s.nextURL
	id := in.ActorId
	if in.TargetId != nil {
		id = *in.TargetId
	}
	s.resolved = &identity.ResolveAvatarReply{Client: in.Client, TargetId: id, ObjectKey: s.key}
	return &identity.AvatarReply{ObjectKey: s.key, AvatarUrl: s.url, Change: &identity.AdminChange{Summary: "已设置头像"}}, nil
}

// RemoveAvatar 解除当前绑定，保留对象内容。
func (s *avatarIdentity) RemoveAvatar(_ context.Context, in *identity.RemoveAvatarRequest, _ ...grpc.CallOption) (*identity.AvatarReply, error) {
	s.remove, s.key, s.url, s.resolved = in, "", "", nil
	return &identity.AvatarReply{Change: &identity.AdminChange{Summary: "已移除头像"}}, nil
}

// ResolveAvatar 仅当前绑定的令牌可换取平台内部定位信息。
func (s *avatarIdentity) ResolveAvatar(_ context.Context, in *identity.ResolveAvatarRequest, _ ...grpc.CallOption) (*identity.ResolveAvatarReply, error) {
	s.resolve = in
	if s.resolveErr != nil {
		return nil, s.resolveErr
	}
	if s.url != avatarOrigin+"/media/avatars/"+in.Token || s.resolved == nil {
		return nil, grpcstatus.Error(codes.NotFound, "SECRET_TOKEN")
	}
	return s.resolved, nil
}

// avatarPlatform 模拟平台上传和读取，不依赖真实存储或数据库。
type avatarPlatform struct {
	auditStub
	key      string
	store    *platform.StoreAvatarRequest
	read     *platform.ReadAvatarRequest
	errStore error
	errRead  error
	media    string
}

// RecordLogin 仅确认虚构账号的登录审计，供共用资料接口测试。
func (s *avatarPlatform) RecordLogin(context.Context, *platform.RecordLoginRequest, ...grpc.CallOption) (*platform.AuditReply, error) {
	return &platform.AuditReply{}, nil
}

// StoreAvatar 记录原始文件并由平台决定最终对象键。
func (s *avatarPlatform) StoreAvatar(_ context.Context, in *platform.StoreAvatarRequest, _ ...grpc.CallOption) (*platform.StoredAvatar, error) {
	s.store = in
	return &platform.StoredAvatar{ObjectKey: s.key, MediaType: "image/png", Size: int64(len(in.Content))}, s.errStore
}

// ReadAvatar 仅返回最近一次写入平台的文件。
func (s *avatarPlatform) ReadAvatar(_ context.Context, in *platform.ReadAvatarRequest, _ ...grpc.CallOption) (*platform.AvatarContent, error) {
	s.read = in
	return &platform.AvatarContent{Content: s.store.GetContent(), MediaType: s.media}, s.errRead
}

// avatarGateway 通过正式路由和中间件构造进程内头像测试环境。
func avatarGateway(t *testing.T, permissions ...string) (*rest.Serverless, *avatarIdentity, *avatarPlatform) {
	t.Helper()
	t.Setenv("IOT_AVATAR_PUBLIC_URL", avatarOrigin)
	id, files := &avatarIdentity{nextURL: avatarURL}, &avatarPlatform{media: "image/png"}
	id.session = &identity.SessionReply{Profile: &identity.Profile{UserId: 9, Permissions: permissions}}
	// 只替换身份和平台 RPC 客户端。
	server := newGateway(testConfig(t), func(config.Config) *svc.ServiceContext { return &svc.ServiceContext{Identity: id, Platform: files} })
	return buildHTTP(t, server), id, files
}

// avatarPNG 在有效小图中插入带正确校验和的文本块，以准确测试文件边界。
func avatarPNG(t *testing.T, size int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	base := buf.Bytes()
	chunk := bytes.Repeat([]byte{'a'}, size-len(base))
	binary.BigEndian.PutUint32(chunk, uint32(len(chunk)-12))
	copy(chunk[4:], "tEXtcomment\x00SECRET_CONTENT")
	binary.BigEndian.PutUint32(chunk[len(chunk)-4:], crc32.ChecksumIEEE(chunk[4:len(chunk)-4]))
	data := append(append(base[:len(base)-12:len(base)-12], chunk...), base[len(base)-12:]...)
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	return data
}

// avatarUpload 构造真实文件表单，故意使用与图片实际格式无关的文件名。
func avatarUpload(t *testing.T, path string, data []byte, fields ...string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, field := range fields {
		part, err := form.CreateFormFile(field, "SECRET_NAME.jpg")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", path, &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	r.Header.Set("Authorization", "Bearer SECRET_TOKEN")
	r.Header.Set("X-Actor-ID", "42")
	return r
}

// TestAvatarLifecycle 逐个验证两套真实路由的完整上限上传、读取、审计及移除。
func TestAvatarLifecycle(t *testing.T) {
	picture := avatarPNG(t, 5<<20)
	// avatarCase 列出可信会话和显式管理目标的预期差异。
	type avatarCase struct {
		path, client, key, read, write string
		id                             int64
		self                           bool
	}
	for _, tc := range []avatarCase{
		{"/api/v1/account/avatar", "web", "avatars/web/9/abcdef1234567890abcdef1234567890", "account.view", "account.view", 9, true},
		{"/api/v1/identity/users/0/avatar?client=mini", "mini", "avatars/mini/0/abcdef1234567890abcdef1234567890", "user.read", "user.update", 0, false},
	} {
		app, id, files := avatarGateway(t, tc.read, tc.write, "mini.manage")
		logs := captureLogs(t)
		files.key = tc.key
		w := httptest.NewRecorder()
		app.Serve(w, avatarUpload(t, tc.path, picture, "file"))
		checkAvatarLink(t, w, avatarURL)
		if id.actions[0].Action != tc.write || !id.get.GetForUpdate() || id.get.ActorId != 9 || id.get.Client != tc.client || (id.get.TargetId == nil) != tc.self || id.get.GetTargetId() != 0 ||
			files.store.GetActorId() != 9 || files.store.TargetId != tc.id || files.store.Client != tc.client || !bytes.Equal(files.store.Content, picture) ||
			id.set.GetObjectKey() != tc.key || id.set.ActorId != 9 || id.set.Client != tc.client || (id.set.TargetId == nil) != tc.self || id.set.GetTargetId() != 0 {
			t.Fatal("上传预检、文件内容或绑定目标不一致")
		}
		w = adminRequest(app, "GET", tc.path, "")
		checkAvatarLink(t, w, avatarURL)
		if id.actions[1].Action != tc.read || id.get.ForUpdate || id.get.ActorId != 9 || id.get.Client != tc.client || (id.get.TargetId == nil) != tc.self || id.get.GetTargetId() != 0 || files.read != nil {
			t.Fatalf("读取响应或目标异常 %d", w.Code)
		}
		w = readAvatarMedia(t, app, avatarPath, "", 200)
		if id.resolve.GetToken() != avatarToken || files.read.GetObjectKey() != tc.key || files.read.TargetId != tc.id || files.read.Client != tc.client || w.Header().Get("Content-Type") != "image/png" || !bytes.Equal(w.Body.Bytes(), picture) {
			t.Fatal("未按令牌返回当前账号的完整头像")
		}
		w = adminRequest(app, "DELETE", tc.path, "")
		var reply types.AvatarResponse
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &reply) != nil || reply.Data.HasAvatar || id.actions[2].Action != tc.write || strings.Contains(w.Body.String(), "avatarUrl") ||
			id.remove.GetActorId() != 9 || id.remove.Client != tc.client || (id.remove.TargetId == nil) != tc.self || id.remove.GetTargetId() != 0 {
			t.Fatalf("移除结果异常 %d", w.Code)
		}
		files.read = nil
		readAvatarMedia(t, app, avatarPath, "", 404)
		if adminRequest(app, "GET", tc.path, "").Code != 404 || files.read != nil {
			t.Fatal("未设置头像仍访问了对象存储")
		}
		if len(files.records) != 2 || files.records[0].ChangeSummary != "已设置头像" || files.records[1].ChangeSummary != "已移除头像" ||
			files.records[0].ResourceId == nil || *files.records[0].ResourceId != tc.id || strings.Contains(logs.String(), "SECRET_") || strings.Contains(logs.String(), tc.key) || strings.Contains(logs.String(), avatarToken) {
			t.Fatal("审计缺失或日志泄露了敏感信息")
		}
	}
}

// checkAvatarLink 核验管理入口只返回当前绑定的规范长期地址。
func checkAvatarLink(t *testing.T, w *httptest.ResponseRecorder, want string) {
	t.Helper()
	var result types.AvatarLinkResponse
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") || w.Header().Get("Cache-Control") != "private, no-store" ||
		json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Code != 0 || !result.Data.HasAvatar || strings.Contains(w.Body.String(), "objectKey") ||
		!strings.Contains(w.Body.String(), "avatarUrl") || !strings.Contains(w.Body.String(), "avatarExpiresAt") ||
		result.Data.AvatarUrl != want || result.Data.AvatarExpiresAt != 0 {
		t.Fatalf("头像地址或缓存控制不符合契约，HTTP %d", w.Code)
	}
	checkTrace(t, result.TraceId)
}

// readAvatarMedia 使用无凭证的浏览器图片请求，核对缓存、嗅探保护及失败脱敏。
func readAvatarMedia(t *testing.T, app *rest.Serverless, path, body string, want int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	app.Serve(w, httptest.NewRequest("GET", path, strings.NewReader(body)))
	if w.Code != want || w.Header().Get("Cache-Control") != "private, no-store" || w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("原图响应头或状态错误，得到 %d，期望 %d", w.Code, want)
	}
	if want != 200 {
		var reply types.AvatarResponse
		if json.Unmarshal(w.Body.Bytes(), &reply) != nil || reply.Code != want || strings.Contains(w.Body.String(), "SECRET_") || strings.Contains(w.Body.String(), avatarToken) || strings.Contains(w.Body.String(), "avatars/") {
			t.Fatal("原图失败未按契约脱敏")
		}
		checkTrace(t, reply.TraceId)
	}
	return w
}

// TestAvatarLinkBinding 验证写权限不授予旧图读取权，绑定失败不发布新链接，换图后旧地址失效。
func TestAvatarLinkBinding(t *testing.T) {
	const path = "/api/v1/identity/users/42/avatar?client=web"
	const old = "avatars/web/42/00000000000000000000000000000001"
	app, id, files := avatarGateway(t, "user.update")
	logs := captureLogs(t)
	id.key = old
	files.key = "avatars/web/42/00000000000000000000000000000002"
	if adminRequest(app, "GET", path, "").Code != 403 || id.get != nil {
		t.Fatal("仅有更新权限却能访问旧头像")
	}
	// 每次上传均单独建立表单，请求中不带对象键。
	post := func(want int) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		app.Serve(w, avatarUpload(t, path, avatarPNG(t, 256), "file"))
		if w.Code != want || want != 200 && (strings.Contains(w.Body.String(), avatarToken) || strings.Contains(w.Body.String(), files.key) || strings.Contains(w.Body.String(), "SECRET_")) {
			t.Fatalf("绑定响应状态错误或泄露链接，HTTP %d", w.Code)
		}
		return w
	}
	id.bindErr = status.ErrForbidden
	post(403)
	if id.key != old {
		t.Fatal("拒绝绑定后原图被替换")
	}
	id.bindErr = nil
	checkAvatarLink(t, post(200), avatarURL)
	readAvatarMedia(t, app, avatarPath, "", 200)
	id.nextURL = avatarOrigin + "/media/avatars/" + strings.Repeat("b", 64)
	files.key = "avatars/web/42/00000000000000000000000000000003"
	checkAvatarLink(t, post(200), id.nextURL)
	files.read = nil
	readAvatarMedia(t, app, avatarPath, "", 404)
	if id.key != files.key || files.read != nil || strings.Contains(logs.String(), avatarToken) || strings.Contains(logs.String(), files.key) {
		t.Fatal("绑定结果错误或日志泄露链接")
	}
	for _, invalid := range []string{"", "https://other.example.test" + avatarPath, avatarURL + "?x=1", avatarURL + "#more", avatarURL + "a"} {
		id.nextURL = invalid
		post(503)
	}
}

// TestAvatarLegacyLink 旧头像未生成公开地址时仍允许授权账号确认已绑定，不主动公开。
func TestAvatarLegacyLink(t *testing.T) {
	app, id, files := avatarGateway(t, "account.view")
	id.key = "avatars/web/9/abcdef1234567890abcdef1234567890"
	checkAvatarLink(t, adminRequest(app, "GET", "/api/v1/account/avatar", ""), "")
	if id.set != nil || files.read != nil || files.store != nil {
		t.Fatal("旧图被自动发布或触发额外读写")
	}
}

// TestAvatarMediaIsolation 额外参数、编码别名和伪造令牌不得触发平台读取。
func TestAvatarMediaIsolation(t *testing.T) {
	app, id, files := avatarGateway(t)
	logs := captureLogs(t)
	for _, path := range []string{"/media/avatars/42", avatarPath + "?id=9", avatarPath + "?key=SECRET_KEY", avatarPath + "?", avatarPath + "/", avatarPath + "1", avatarPath[:len(avatarPath)-1], "/media/avatars/" + strings.ToUpper(avatarToken), "/media/avatars/%61" + avatarToken[1:]} {
		readAvatarMedia(t, app, path, "", 404)
	}
	readAvatarMedia(t, app, avatarPath, "SECRET_BODY", 404)
	if id.resolve != nil || files.read != nil || len(id.actions) != 0 {
		t.Fatal("非法链接意外进入身份或平台服务")
	}
	readAvatarMedia(t, app, avatarPath, "", 404)
	if id.resolve.GetToken() != avatarToken || files.read != nil || strings.Contains(logs.String(), avatarToken) || strings.Contains(logs.String(), "SECRET_") || !strings.Contains(logs.String(), "[HTTP] GET /media/avatars/:token 404") {
		t.Fatal("未按令牌解析，或访问记录未脱敏")
	}
	id.resolveErr = grpcstatus.Error(codes.Unavailable, "SECRET_RESOLVE")
	readAvatarMedia(t, app, avatarPath, "", 503)
	id.resolveErr = nil
	id.url = avatarURL
	id.resolved = &identity.ResolveAvatarReply{TargetId: 9, Client: "web", ObjectKey: "avatars/web/42/abcdef1234567890abcdef1234567890"}
	readAvatarMedia(t, app, avatarPath, "", 503)
	if files.read != nil {
		t.Fatal("跨账号对象进入平台读取")
	}
	id.resolved.TargetId = 42
	files.errRead = grpcstatus.Error(codes.NotFound, "SECRET_STORAGE")
	readAvatarMedia(t, app, avatarPath, "", 404)
	files.errRead = nil
	files.store = &platform.StoreAvatarRequest{Content: avatarPNG(t, 256)}
	files.media = "image/jpeg"
	readAvatarMedia(t, app, avatarPath, "", 503)
	files.media = "image/png"
	files.store.Content = avatarPNG(t, 5<<20+1)
	readAvatarMedia(t, app, avatarPath, "", 503)
	if strings.Contains(logs.String(), avatarToken) || strings.Contains(logs.String(), "SECRET_") || strings.Contains(logs.String(), id.resolved.ObjectKey) {
		t.Fatal("媒体访问错误日志泄露敏感值")
	}
}

// TestProfileAvatar 对登录、恢复和本人资料逐一核验头像权限与非阻断式降级。
func TestProfileAvatar(t *testing.T) {
	app, id, files := avatarGateway(t, "account.view")
	logs := captureLogs(t)
	id.result = "success"
	id.session.AccessToken = "SECRET_ACCESS"
	id.session.SessionToken = "SECRET_COOKIE"
	id.session.AccessExpiresAt = time.Now().Unix() + 900
	id.session.SessionExpiresAt = time.Now().Unix() + 28800
	const key = "avatars/web/9/abcdef1234567890abcdef1234567890"
	for _, scenario := range []string{"present", "absent", "no_permission", "lookup_denied", "legacy", "invalid_origin", "other_user"} {
		id.session.Profile.Permissions = []string{"account.view"}
		id.key = key
		id.denied = scenario == "lookup_denied"
		id.url = avatarURL
		switch scenario {
		case "invalid_origin":
			id.url = "https://other.example.test" + avatarPath
		case "absent":
			id.key, id.url = "", ""
		case "no_permission":
			id.session.Profile.Permissions = nil
		case "legacy":
			id.url = ""
		case "other_user":
			id.key = strings.Replace(key, "/9/", "/42/", 1)
		}
		for _, action := range []string{"login", "restore", "me"} {
			id.get = nil
			w := httptest.NewRecorder()
			var profile types.Profile
			if action == "me" {
				w = adminRequest(app, "GET", "/api/v1/account/me", "")
				var body types.ProfileResponse
				if json.Unmarshal(w.Body.Bytes(), &body) != nil {
					t.Fatal("本人资料响应结构错误")
				}
				profile = body.Data
			} else {
				r := authRequest("login", loginJSON)
				if action == "restore" {
					r = authRequest("restore", "")
					r.Header.Set("Cookie", "iot_session=SECRET_COOKIE")
				}
				app.Serve(w, r)
				var body types.SessionResponse
				if json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Data.AccessToken != "SECRET_ACCESS" {
					t.Fatalf("%s 失败阻断会话", scenario)
				}
				profile = body.Data.Profile
			}
			if w.Code != 200 || profile.UserId != "9" || w.Header().Get("Cache-Control") != "private, no-store" || !strings.Contains(w.Body.String(), "avatarUrl") || !strings.Contains(w.Body.String(), "avatarExpiresAt") {
				t.Fatalf("%s %s 资料或响应头错误", scenario, action)
			}
			if scenario == "no_permission" && id.get != nil || id.get != nil && (id.get.TargetId != nil || id.get.Client != "web" || id.get.ActorId != 9 || id.get.ForUpdate) {
				t.Fatal("头像查询权限或主体错误")
			}
			if scenario == "present" {
				if id.get == nil || profile.AvatarUrl != avatarURL || profile.AvatarExpiresAt != 0 || files.read != nil {
					t.Fatal("本人头像链接与绑定结果不一致")
				}
			} else if profile.AvatarUrl != "" || profile.AvatarExpiresAt != 0 {
				t.Fatalf("%s %s 未安全降级", scenario, action)
			}
		}
	}
	if strings.Contains(logs.String(), "SECRET_") || strings.Contains(logs.String(), key) || strings.Contains(logs.String(), avatarToken) {
		t.Fatal("资料包含的凭据或头像链接进入日志")
	}
}

// TestAvatarUploadBoundary 验证文件单独限长，分块、空文件、多字段和伪造格式均不能绕过检查。
func TestAvatarUploadBoundary(t *testing.T) {
	const path = "/api/v1/account/avatar"
	app, id, files := avatarGateway(t, "account.view")
	picture := avatarPNG(t, 256)
	large := avatarUpload(t, path, avatarPNG(t, 5<<20+1), "file")
	large.ContentLength = -1
	for _, r := range []*http.Request{
		large, avatarUpload(t, path, nil, "file"), avatarUpload(t, path, picture, "file", "file"),
		avatarUpload(t, path, picture, "file", "objectKey"), avatarUpload(t, path, []byte("<svg/>"), "file"),
		avatarUpload(t, path+"?objectKey=other", picture, "file"), avatarUpload(t, path, picture, "other"),
	} {
		w := httptest.NewRecorder()
		app.Serve(w, r)
		if w.Code != 400 || files.store != nil || id.set != nil {
			t.Fatalf("非法上传未被拦截 %d", w.Code)
		}
	}
	r := avatarUpload(t, path, picture, "file")
	r.ContentLength = 6<<20 + 1
	w := httptest.NewRecorder()
	app.Serve(w, r)
	if w.Code != 413 || files.store != nil {
		t.Fatalf("路由上限未生效 %d", w.Code)
	}
}

// TestAvatarPermissionsAndFailures 验证缺少授权、存储失败及错误归属均不能替换现有头像。
func TestAvatarPermissionsAndFailures(t *testing.T) {
	const path = "/api/v1/identity/users/42/avatar?client=mini"
	app, id, files := avatarGateway(t, "user.read", "user.update")
	logs := captureLogs(t)
	picture := avatarPNG(t, 256)
	// 上传每次使用独立的新请求，避免重复利用已消费的正文。
	post := func() int {
		w := httptest.NewRecorder()
		app.Serve(w, avatarUpload(t, path, picture, "file"))
		if strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatal("响应泄露了内部信息")
		}
		return w.Code
	}
	if post() != 403 || adminRequest(app, "GET", path, "").Code != 403 || adminRequest(app, "DELETE", path, "").Code != 403 || id.get != nil || id.remove != nil {
		t.Fatal("未拦截缺少小程序管理权限的访问")
	}
	id.session.Profile.Permissions = append(id.session.Profile.Permissions, "mini.manage")
	for _, suffix := range []string{"&client=web", "&key=other", "&id=2"} {
		if adminRequest(app, "GET", path+suffix, "").Code != 400 {
			t.Fatal("接受了未声明或重复的查询参数")
		}
	}
	id.denied = true
	if post() != 403 || files.store != nil {
		t.Fatal("管理范围预检失败仍上传")
	}
	id.denied = false
	files.errStore = grpcstatus.Error(codes.InvalidArgument, "SECRET_DECODE")
	if post() != 400 || id.set != nil {
		t.Fatal("图片解码失败仍绑定")
	}
	files.errStore = grpcstatus.Error(codes.Unavailable, "SECRET_STORAGE")
	if post() != 503 || id.set != nil {
		t.Fatal("对象存储失败仍绑定")
	}
	files.errStore = nil
	files.key = "avatars/mini/43/abcdef1234567890abcdef1234567890"
	if post() != 503 || id.set != nil || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("跨账号绑定或泄露敏感信息")
	}
}

// TestAvatarFailureTrace 核对本地失败只记一次访问，操作审计与响应共用追踪号且不泄露原文。
func TestAvatarFailureTrace(t *testing.T) {
	const path = "/api/v1/account/avatar"
	app, id, files := avatarGateway(t, "account.view")
	logs := captureLogs(t)
	picture := avatarPNG(t, 256)
	// failureCase 列出原有的错误响应和内部应识别的不同失败原因。
	type failureCase struct {
		request *http.Request
		reason  string
	}
	for _, tc := range []failureCase{
		{avatarUpload(t, path, nil, "file"), "gateway_avatar_empty"},
		{avatarUpload(t, path, picture, "other"), "gateway_avatar_field"},
		{avatarUpload(t, path, picture, "file", "file"), "gateway_avatar_multiple"},
		{avatarUpload(t, path, []byte("SECRET_BODY"), "file"), "gateway_avatar_format"},
	} {
		logs.Reset()
		files.records = nil
		w := httptest.NewRecorder()
		app.Serve(w, tc.request)
		var response types.AvatarResponse
		if w.Code != 400 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Code != 400 || response.Message != "请求参数错误" || strings.Contains(w.Body.String(), tc.reason) {
			t.Fatalf("公开错误发生变化，HTTP %d", w.Code)
		}
		checkTrace(t, response.TraceId)
		if len(files.records) != 1 || files.records[0].RequestId != response.TraceId || files.records[0].ReasonCode != tc.reason || files.records[0].Result != "failure" || files.store != nil || id.set != nil {
			t.Fatalf("未准确审计 %s", tc.reason)
		}
		verifyGatewayTrace(t, logs.Bytes(), response.TraceId, path, tc.reason)
	}
}

// verifyGatewayTrace 只核验日志公开的固定字段，不在失败时转储原始日志。
func verifyGatewayTrace(t *testing.T, logs []byte, traceID, path, reason string) {
	t.Helper()
	if bytes.Contains(logs, []byte("SECRET_")) {
		t.Fatal("日志包含敏感信息")
	}
	// entry 仅读取访问记录的追踪信息，忽略独立的管理端动作审计。
	type entry struct {
		Event, Content, Trace, Service, Method, Route, Reason string
		HTTPStatus                                            int
		DurationMs                                            *float64
	}
	count := 0
	for _, line := range bytes.Split(bytes.TrimSpace(logs), []byte("\n")) {
		var record entry
		if json.Unmarshal(line, &record) != nil || record.Event != "http_access" {
			continue
		}
		count++
		if record.Trace != traceID || record.Content != "[HTTP] POST "+path+" 400" || record.Service != "gateway" || record.Method != "POST" || record.Route != path || record.Reason != reason || record.HTTPStatus != 400 || record.DurationMs == nil || *record.DurationMs < 0 {
			t.Fatalf("访问记录未关联 %s", reason)
		}
	}
	if count != 1 {
		t.Fatalf("访问记录条数 %d，期望 1", count)
	}
}

// TestAvatarRPCFailureTrace 验证平台错误穿过客户端拦截器后留存实际方法和审计原因，不被后续审计故障覆盖。
func TestAvatarRPCFailureTrace(t *testing.T) {
	const path = "/api/v1/account/avatar"
	app, id, files := avatarGateway(t, "account.view")
	logs := captureLogs(t)
	// 只模拟线上传输的尾部元数据，实际调用客户端拦截器提取受信的白名单原因。
	invoke := func(_ context.Context, _ string, _, _ any, _ *grpc.ClientConn, opts ...grpc.CallOption) error {
		for _, opt := range opts {
			if trailer, ok := opt.(grpc.TrailerCallOption); ok {
				*trailer.TrailerAddr = metadata.Pairs("x-failure-reason", "avatar_side_limit")
			}
		}
		return grpcstatus.Error(codes.InvalidArgument, "SECRET_PLATFORM")
	}
	client := errtrace.UnaryClient(&pb.Platform_ServiceDesc)
	files.errStore = client(context.Background(), pb.Platform_StoreAvatar_FullMethodName, nil, nil, nil, invoke)
	files.err = grpcstatus.Error(codes.Unavailable, "SECRET_AUDIT")
	logs.Reset()
	w := httptest.NewRecorder()
	app.Serve(w, avatarUpload(t, path, avatarPNG(t, 256), "file"))
	var response types.AvatarResponse
	if w.Code != 400 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Message != "请求参数错误" || strings.Contains(w.Body.String(), "SECRET_") || id.set != nil {
		t.Fatal("平台失败后改变了公开响应或绑定了头像")
	}
	verifyGatewayTrace(t, logs.Bytes(), response.TraceId, path, "avatar_side_limit")
	if len(files.records) != 1 || files.records[0].ReasonCode != "avatar_side_limit" || files.records[0].RequestId != response.TraceId || !strings.Contains(logs.String(), pb.Platform_StoreAvatar_FullMethodName) {
		t.Fatal("平台首因或实际失败方法丢失")
	}
}
