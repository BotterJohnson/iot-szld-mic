package docs

import (
	"net/http/httptest"
	"testing"
)

// TestIsolation 验证关闭内部文档后无法从开放入口读取内部契约或其他文件。
func TestIsolation(t *testing.T) {
	h := Handler(false, true)
	for _, path := range []string{"/swagger/", "/swagger/swagger.json", "/open/swagger/internal/swagger.json", "/open/swagger/../../swagger/internal/swagger.json", "/open/swagger/secret.yaml"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}
