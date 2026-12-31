package gin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shiningrush/droplet/core"
)

func TestWrapsExposesGinContext(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/books", nil)
	ctx.Set("locale", "zh-CN")

	called := false
	Wraps(func(dCtx core.Context) (interface{}, error) {
		called = true
		got, ok := dCtx.Get(gin.ContextKey).(*gin.Context)
		if !ok || got != ctx || got.GetString("locale") != "zh-CN" {
			t.Error("missing Gin context or middleware value")
		}
		if dCtx.Request() != ctx.Request {
			t.Error("original HTTP request changed")
		}
		return "ok", nil
	})(ctx)
	if !called {
		t.Fatal("handler was not called")
	}
}
