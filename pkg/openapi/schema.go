// Package openapi builds OpenAPI 3.1 response components at generation time.
package openapi

// Schema is a JSON object in an OpenAPI document. The empty object accepts
// any value. Use Schema{"type":"null"} for an explicitly null result.
type Schema map[string]any

func nonNil(s Schema) Schema {
	if s == nil {
		return Schema{}
	}
	return s
}

func Envelope(result Schema, requireID bool) Schema {
	required := []string{"code", "message", "result"}
	if requireID {
		required = append(required, "request_id")
	}
	return Schema{"type": "object", "required": required, "properties": Schema{
		"code": Schema{"type": "integer"}, "message": Schema{"type": "string"},
		"result": nonNil(result), "request_id": Schema{"type": "string", "minLength": 1},
	}}
}

// Success describes a response with business code zero.
func Success(result Schema) Schema {
	s := Envelope(result, true)
	s["properties"].(Schema)["code"] = Schema{"type": "integer", "const": 0}
	return s
}

// Error describes the public api.Failure shape.
func Error() Schema {
	s := Envelope(Schema{"type": "null"}, true)
	p := s["properties"].(Schema)
	p["code"] = Schema{"type": "integer", "not": Schema{"const": 0}}
	p["error_detail"] = Schema{"type": "object", "required": []string{"reason", "retryable"}, "properties": Schema{
		"reason": Schema{"type": "string"}, "retryable": Schema{"type": "boolean"}, "suggestion": Schema{"type": "string"},
	}}
	return s
}

// Page describes an offset or cursor page without a response envelope.
func Page(item Schema, cursor bool) Schema {
	props := Schema{"data": Schema{"type": "array", "items": nonNil(item)}}
	keys := []string{"data"}
	if cursor {
		props["has_more"] = Schema{"type": "boolean"}
		props["next_cursor"] = Schema{"type": "string"}
		keys = append(keys, "has_more", "next_cursor")
	} else {
		for _, k := range []string{"total", "page", "page_size"} {
			props[k] = Schema{"type": "integer"}
			keys = append(keys, k)
		}
	}
	return Schema{"type": "object", "required": keys, "properties": props}
}

// JSONResponse returns an OpenAPI Response Object usable under an HTTP status.
func JSONResponse(description string, schema Schema) Schema {
	return Schema{
		"description": description,
		"headers":     Schema{"X-Request-ID": Schema{"required": true, "schema": Schema{"type": "string", "minLength": 1}}},
		"content":     Schema{"application/json": Schema{"schema": nonNil(schema)}},
	}
}

// NewDocument provides an OpenAPI 3.1 document with the standard failure
// envelope. Applications supply their own operation IDs, paths, scopes and DTOs.
// The document owns its maps and may be edited freely during generation.
func NewDocument(title, version string) Schema {
	return Schema{
		"openapi": "3.1.0",
		"info":    Schema{"title": title, "version": version},
		"paths":   Schema{},
		"components": Schema{
			"schemas": Schema{"Error": Error()},
			"responses": Schema{
				"Error": JSONResponse("请求失败", Schema{"$ref": "#/components/schemas/Error"}),
			},
		},
	}
}
