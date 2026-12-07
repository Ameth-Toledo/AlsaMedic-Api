package docs

import (
	"reflect"
	"strings"
	"time"
)

type schema = map[string]any

var timeType = reflect.TypeOf(time.Time{})

// schemaOf describe un tipo Go como esquema JSON de OpenAPI usando las etiquetas `json`/`form`/`binding` de los DTO,
// así la documentación sale del mismo código que valida las peticiones.
func schemaOf(t reflect.Type, tag string, depth int) schema {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if depth > 5 {
		return schema{"type": "object"}
	}

	switch {
	case t == timeType:
		return schema{"type": "string", "format": "date-time"}
	case t.Kind() == reflect.String:
		return schema{"type": "string"}
	case t.Kind() == reflect.Bool:
		return schema{"type": "boolean"}
	case t.Kind() >= reflect.Int && t.Kind() <= reflect.Int64, t.Kind() >= reflect.Uint && t.Kind() <= reflect.Uint64:
		return schema{"type": "integer"}
	case t.Kind() == reflect.Float32 || t.Kind() == reflect.Float64:
		return schema{"type": "number"}
	case t.Kind() == reflect.Slice || t.Kind() == reflect.Array:
		return schema{"type": "array", "items": schemaOf(t.Elem(), tag, depth+1)}
	case t.Kind() == reflect.Map:
		return schema{"type": "object", "additionalProperties": true}
	case t.Kind() == reflect.Struct:
		return structSchema(t, tag, depth)
	default:
		return schema{}
	}
}

func structSchema(t reflect.Type, tag string, depth int) schema {
	properties := schema{}
	var required []string

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		name := strings.Split(field.Tag.Get(tag), ",")[0]
		if name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}

		property := schemaOf(field.Type, tag, depth+1)
		binding := field.Tag.Get("binding")
		if strings.Contains(binding, "uuid") {
			property["format"] = "uuid"
		}
		if strings.Contains(binding, "email") {
			property["format"] = "email"
		}
		if field.Type.Kind() == reflect.Pointer {
			property["nullable"] = true
		}
		properties[name] = property

		if hasRule(binding, "required") {
			required = append(required, name)
		}
	}

	result := schema{"type": "object", "properties": properties}
	if len(required) > 0 {
		result["required"] = required
	}

	return result
}

func hasRule(binding, rule string) bool {
	for _, part := range strings.Split(binding, ",") {
		if part == rule {
			return true
		}
	}

	return false
}

// queryParameters convierte los campos `form` de un DTO de consulta en parámetros de query.
func queryParameters(t reflect.Type) []any {
	var parameters []any

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		name := strings.Split(field.Tag.Get("form"), ",")[0]
		if !field.IsExported() || name == "" || name == "-" {
			continue
		}

		property := schemaOf(field.Type, "form", 0)
		if strings.Contains(field.Tag.Get("binding"), "uuid") {
			property["format"] = "uuid"
		}
		parameters = append(parameters, map[string]any{
			"name":     name,
			"in":       "query",
			"required": hasRule(field.Tag.Get("binding"), "required"),
			"schema":   property,
		})
	}

	return parameters
}
