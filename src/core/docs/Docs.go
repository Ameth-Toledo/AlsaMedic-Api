// Package docs sirve la documentación interactiva (Swagger UI) en /docs.
// La especificación OpenAPI se arma al vuelo con las rutas registradas en Gin y los DTO reales,
// por lo que no se desactualiza cuando se agrega o cambia un endpoint.
package docs

import (
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// Options personaliza la portada de la documentación.
type Options struct {
	Title       string
	Version     string
	Description string
}

const apiPrefix = "/api/v1"

var (
	handlerPattern = regexp.MustCompile(`([A-Za-z]+)Controller\)?\.Handle`)
	pathParam      = regexp.MustCompile(`:([A-Za-z_]+)`)
)

// Register expone GET /docs (interfaz) y GET /docs/openapi.json (especificación).
// Debe llamarse después de registrar todas las rutas.
func Register(router *gin.Engine, options Options) {
	var (
		once sync.Once
		spec map[string]any
	)

	router.GET("/docs", func(ctx *gin.Context) {
		ctx.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; img-src 'self' data: https://cdn.jsdelivr.net; connect-src 'self'")
		ctx.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerPage(options.Title)))
	})
	router.GET("/docs/openapi.json", func(ctx *gin.Context) {
		once.Do(func() { spec = buildSpec(router.Routes(), options) })
		ctx.JSON(http.StatusOK, spec)
	})
}

func buildSpec(routes gin.RoutesInfo, options Options) map[string]any {
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		return routes[i].Method < routes[j].Method
	})

	paths := map[string]any{}
	for _, route := range routes {
		if !strings.HasPrefix(route.Path, apiPrefix+"/") || route.Method == http.MethodOptions {
			continue
		}

		controller := ""
		if match := handlerPattern.FindStringSubmatch(route.Handler); match != nil {
			controller = match[1]
		}

		openapiPath := pathParam.ReplaceAllString(route.Path, "{$1}")
		item, _ := paths[openapiPath].(map[string]any)
		if item == nil {
			item = map[string]any{}
			paths[openapiPath] = item
		}
		item[strings.ToLower(route.Method)] = operation(route, controller)
	}

	tagList := make([]any, 0, len(tags))
	for _, tag := range tags {
		tagList = append(tagList, map[string]any{"name": tag.Name, "description": tag.Description})
	}

	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       options.Title,
			"version":     options.Version,
			"description": options.Description,
		},
		"servers": []any{map[string]any{"url": "/"}},
		"tags":    tagList,
		"paths":   paths,
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"bearerAuth": map[string]any{"type": "http", "scheme": "bearer", "bearerFormat": "JWT"},
				"cookieAuth": map[string]any{"type": "apiKey", "in": "cookie", "name": "alsamedic_session"},
			},
			"schemas": map[string]any{
				"Error": map[string]any{
					"type":       "object",
					"properties": map[string]any{"error": map[string]any{"type": "string"}},
				},
			},
		},
	}
}

func operation(route gin.RouteInfo, controller string) map[string]any {
	operation := map[string]any{
		"tags":    []any{tagName(route.Path)},
		"summary": summary(controller, route),
		"responses": map[string]any{
			"2XX": map[string]any{"description": "Éxito"},
			"4XX": map[string]any{
				"description": "Error de validación, autenticación o regla de negocio; el motivo viene en `error`.",
				"content": map[string]any{"application/json": map[string]any{
					"schema": map[string]any{"$ref": "#/components/schemas/Error"},
				}},
			},
		},
	}

	var parameters []any
	for _, match := range pathParam.FindAllStringSubmatch(route.Path, -1) {
		parameters = append(parameters, map[string]any{
			"name": match[1], "in": "path", "required": true,
			"description": "UUID, o el folio (p. ej. VTA-0001, CRED-001) en ventas y créditos.",
			"schema":      map[string]any{"type": "string"},
		})
	}
	if query, ok := queries[controller]; ok {
		parameters = append(parameters, queryParameters(reflect.TypeOf(query))...)
	}
	parameters = append(parameters, extraQueries[controller]...)
	if len(parameters) > 0 {
		operation["parameters"] = parameters
	}

	if text, ok := descriptions[controller]; ok {
		operation["description"] = text
	}
	if field, ok := uploads[controller]; ok {
		operation["requestBody"] = map[string]any{
			"required": true,
			"content": map[string]any{"multipart/form-data": map[string]any{
				"schema": map[string]any{
					"type":     "object",
					"required": []string{"file"},
					"properties": map[string]any{
						"file": map[string]any{"type": "string", "format": "binary", "description": field},
					},
				},
			}},
		}
	}

	if body, ok := bodies[controller]; ok {
		operation["requestBody"] = map[string]any{
			"required": true,
			"content": map[string]any{"application/json": map[string]any{
				"schema": schemaOf(reflect.TypeOf(body), "json", 0),
			}},
		}
	}

	switch {
	case route.Path == apiPrefix+"/auth/login" || route.Path == apiPrefix+"/auth/logout":
		operation["security"] = []any{}
	case route.Method == http.MethodPost && (route.Path == apiPrefix+"/auth/register" || route.Path == apiPrefix+"/peoples"):
		operation["description"] = "Exige sesión. Solo se permite sin ella mientras no exista ningún usuario (alta del primer administrador)."
		operation["security"] = []any{map[string]any{"bearerAuth": []any{}}, map[string]any{"cookieAuth": []any{}}, map[string]any{}}
	default:
		operation["security"] = []any{map[string]any{"bearerAuth": []any{}}, map[string]any{"cookieAuth": []any{}}}
	}

	return operation
}

func tagName(path string) string {
	segment := strings.SplitN(strings.TrimPrefix(path, apiPrefix+"/"), "/", 2)[0]
	for _, tag := range tags {
		if tag.Key == segment {
			return tag.Name
		}
	}

	return segment
}

func summary(controller string, route gin.RouteInfo) string {
	if text, ok := summaries[controller]; ok {
		return text
	}
	for verb, translated := range verbs {
		if rest, found := strings.CutPrefix(controller, verb); found && rest != "" {
			if noun, ok := nouns[rest]; ok {
				return translated + " " + noun
			}
		}
	}
	if controller != "" {
		return controller
	}

	return route.Method + " " + route.Path
}

func swaggerPage(title string) string {
	return `<!DOCTYPE html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>` + title + ` · Documentación</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: "/docs/openapi.json",
        dom_id: "#swagger-ui",
        deepLinking: true,
        persistAuthorization: true,
        tagsSorter: "alpha"
      });
    };
  </script>
</body>
</html>`
}
