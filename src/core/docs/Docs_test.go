package docs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeController struct{}

func (fakeController) Handle(ctx *gin.Context) { ctx.Status(http.StatusOK) }

// Los nombres deben terminar en "Controller" para que el resumen y el cuerpo se detecten como en la app real.
type CreateClientController struct{}

func (CreateClientController) Handle(ctx *gin.Context) { ctx.Status(http.StatusOK) }

type ListMovementsController struct{}

func (ListMovementsController) Handle(ctx *gin.Context) { ctx.Status(http.StatusOK) }

type CreateSaleController struct{}

func (CreateSaleController) Handle(ctx *gin.Context) { ctx.Status(http.StatusOK) }

type ImportLegacyBackupController struct{}

func (ImportLegacyBackupController) Handle(ctx *gin.Context) { ctx.Status(http.StatusOK) }

type LoginController struct{}

func (LoginController) Handle(ctx *gin.Context) { ctx.Status(http.StatusOK) }

func TestSpecBuiltFromRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	api := router.Group("/api/v1")
	api.POST("/clients", (&CreateClientController{}).Handle)
	api.GET("/inventory/movements", (&ListMovementsController{}).Handle)
	api.POST("/auth/login", (&LoginController{}).Handle)
	api.POST("/migrations", (&ImportLegacyBackupController{}).Handle)
	api.GET("/sales/:id", fakeController{}.Handle)
	api.POST("/sales", (&CreateSaleController{}).Handle)
	Register(router, Options{Title: "T", Version: "1"})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/docs/openapi.json", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("openapi.json = %d", rec.Code)
	}

	var spec struct {
		Paths map[string]map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}

	if _, ok := spec.Paths["/docs"]; ok {
		t.Error("la documentación no debe documentarse a sí misma")
	}
	if _, ok := spec.Paths["/api/v1/sales/{id}"]["get"]["parameters"]; !ok {
		t.Error("el parámetro :id debe volverse {id} con su definición")
	}
	create := spec.Paths["/api/v1/clients"]["post"]
	if create["summary"] != "Crear cliente" {
		t.Errorf("resumen = %v", create["summary"])
	}
	if _, ok := create["requestBody"]; !ok {
		t.Error("crear cliente debe documentar su cuerpo")
	}
	if security, _ := spec.Paths["/api/v1/auth/login"]["post"]["security"].([]any); len(security) != 0 {
		t.Error("login es público: security debe ir vacío")
	}
	if _, ok := spec.Paths["/api/v1/inventory/movements"]["get"]["parameters"]; !ok {
		t.Error("el filtro product_id de movimientos debe aparecer")
	}

	// La migración recibe un archivo: debe documentarse como multipart con el campo file y sus dos filtros.
	migration := spec.Paths["/api/v1/migrations"]["post"]
	upload := migration["requestBody"].(map[string]any)["content"].(map[string]any)["multipart/form-data"].(map[string]any)["schema"].(map[string]any)
	if file := upload["properties"].(map[string]any)["file"].(map[string]any); file["format"] != "binary" {
		t.Errorf("file debe ser binario; trae %v", file)
	}
	if params, _ := migration["parameters"].([]any); len(params) != 2 {
		t.Errorf("la migración debe documentar dry_run y replace; trae %v", migration["parameters"])
	}
	if migration["summary"] != "Migrar el respaldo del sistema anterior (.json)" || migration["description"] == nil {
		t.Errorf("resumen o descripción de la migración incorrectos: %v", migration["summary"])
	}

	// Los renglones anidados deben usar los nombres JSON (product_id), no los de Go (ProductID).
	concepts := spec.Paths["/api/v1/sales"]["post"]["requestBody"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)["properties"].(map[string]any)["concepts"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)
	if _, ok := concepts["product_id"]; !ok {
		t.Errorf("concepts debe documentar product_id; trae %v", concepts)
	}

	page := httptest.NewRecorder()
	router.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/docs", nil))
	if page.Code != http.StatusOK || page.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Errorf("/docs = %d %s", page.Code, page.Header().Get("Content-Type"))
	}
}
