package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newCookieRouter(t *testing.T) (*gin.Engine, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	manager := NewJWTManager("testsecret-testsecret-testsecret", time.Hour)
	manager.SetCookieSettings(CookieSettings{SameSite: http.SameSiteLaxMode, AllowedOrigins: []string{"https://alsa-medic.vercel.app"}})

	token, _, err := manager.Generate("user-1", "persona-1", "a@b.mx")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	router := gin.New()
	router.Use(JWTMiddleware(manager))
	router.GET("/x", func(ctx *gin.Context) { ctx.Status(http.StatusOK) })
	router.POST("/x", func(ctx *gin.Context) { ctx.Status(http.StatusCreated) })

	return router, token
}

func call(router *gin.Engine, method string, headers map[string]string) int {
	req := httptest.NewRequest(method, "/x", nil)
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec.Code
}

func TestJWTMiddlewareAcceptsBearerWithoutOrigin(t *testing.T) {
	router, token := newCookieRouter(t)

	if code := call(router, http.MethodPost, map[string]string{"Authorization": "Bearer " + token}); code != http.StatusCreated {
		t.Fatalf("Bearer POST sin origen = %d, quiero 201", code)
	}
}

func TestJWTMiddlewareCookieRules(t *testing.T) {
	router, token := newCookieRouter(t)
	cookie := SessionCookieName + "=" + token
	origin := "https://alsa-medic.vercel.app"

	cases := []struct {
		name    string
		method  string
		headers map[string]string
		want    int
	}{
		{"GET con cookie", http.MethodGet, map[string]string{"Cookie": cookie}, http.StatusOK},
		{"POST con origen permitido", http.MethodPost, map[string]string{"Cookie": cookie, "Origin": origin}, http.StatusCreated},
		{"POST con Referer permitido y sin Origin", http.MethodPost, map[string]string{"Cookie": cookie, "Referer": origin + "/ventas"}, http.StatusCreated},
		{"POST sin Origin ni Referer", http.MethodPost, map[string]string{"Cookie": cookie}, http.StatusForbidden},
		{"POST con origen ajeno", http.MethodPost, map[string]string{"Cookie": cookie, "Origin": "https://evil.com"}, http.StatusForbidden},
		{"POST con Referer ajeno", http.MethodPost, map[string]string{"Cookie": cookie, "Referer": "https://evil.com/p"}, http.StatusForbidden},
		{"sin credenciales", http.MethodGet, nil, http.StatusUnauthorized},
		{"cookie inválida", http.MethodGet, map[string]string{"Cookie": SessionCookieName + "=basura"}, http.StatusUnauthorized},
	}

	for _, tc := range cases {
		if code := call(router, tc.method, tc.headers); code != tc.want {
			t.Errorf("%s = %d, quiero %d", tc.name, code, tc.want)
		}
	}
}
