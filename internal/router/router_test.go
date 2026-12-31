package router

import (
	"encoding/json"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	// NewNop 提供一个无需输出的日志器，
	engine := New(zap.NewNop())

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 %d，响应体 = %s",
			response.Code, http.StatusOK, response.Body.String())
	}

	// 把响应体解码后再检查 status。这样 JSON 的空格或换行变化也能通过。
	var body struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("解析健康检查响应失败: %v", err)
	}
	if body.Data != "ok" {
		t.Fatalf("响应中的 status = %q，期望 ok", body.Data)
	}
}

func TestRequestID(t *testing.T) {
	engine := New(zap.NewNop())

	// 连续向同一个 Gin 引擎发两次请求。
	// 每次都用新地请求和响应记录器，再比较两个响应里的 ID。
	var ids [2]string
	for i := range ids {
		request := httptest.NewRequest(http.MethodGet, "/health", nil)
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)

		ids[i] = response.Header().Get("X-Request-ID")
		if ids[i] == "" {
			t.Fatalf("第 %d 次响应缺少 X-Request-ID", i+1)
		}
	}
	if ids[0] == ids[1] {
		t.Fatalf("两次请求得到了相同的 ID: %q", ids[0])
	}
}
