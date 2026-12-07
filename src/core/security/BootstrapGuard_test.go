package security

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBootstrapGuard(t *testing.T) {
	gin.SetMode(gin.TestMode)
	denyAll := func(ctx *gin.Context) { ctx.AbortWithStatus(http.StatusUnauthorized) }

	cases := []struct {
		name  string
		empty bool
		err   error
		want  int
	}{
		{"sin usuarios deja crear el primero", true, nil, http.StatusCreated},
		{"con usuarios exige sesión", false, nil, http.StatusUnauthorized},
		{"si falla la consulta, cierra", false, errors.New("db caída"), http.StatusInternalServerError},
	}

	for _, tc := range cases {
		router := gin.New()
		guard := BootstrapGuard(denyAll, func(context.Context) (bool, error) { return tc.empty, tc.err })
		router.POST("/x", guard, func(ctx *gin.Context) { ctx.Status(http.StatusCreated) })

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/x", nil))
		if rec.Code != tc.want {
			t.Errorf("%s = %d, quiero %d", tc.name, rec.Code, tc.want)
		}
	}
}
