package openapi

import "testing"

func TestSchemas(t *testing.T) {
	x := Envelope(Schema{"$ref": "#/components/schemas/Item"}, true)
	p := x["properties"].(Schema)
	if len(x["required"].([]string)) != 4 || p["result"].(Schema)["$ref"] != "#/components/schemas/Item" || p["data"] != nil || p["code"].(Schema)["type"] != "integer" {
		t.Fatal(x)
	}
	if Error()["properties"].(Schema)["result"].(Schema)["type"] != "null" {
		t.Fatal("3.1 uses null")
	}
}
func TestOperationResponse(t *testing.T) {
	op := JSONResponse("列表", Success(Page(Schema{"type": "string"}, true)))
	if op["headers"].(Schema)["X-Request-ID"] == nil || op["content"].(Schema)["application/json"] == nil {
		t.Fatal(op)
	}
}

func TestSchemaNilIsUnconstrained(t *testing.T) {
	s := Success(nil)["properties"].(Schema)["result"].(Schema)
	if s == nil {
		t.Errorf("nil schema serializes as invalid JSON Schema null")
	}
	items := Page(nil, false)["properties"].(Schema)["data"].(Schema)["items"].(Schema)
	if items == nil {
		t.Errorf("missing item schema")
	}
}

func TestDocument(t *testing.T) {
	doc := NewDocument("Inventory", "1.0.0")
	if doc["openapi"] != "3.1.0" || doc["info"].(Schema)["version"] != "1.0.0" || doc["paths"].(Schema) == nil {
		t.Fatalf("invalid document %v", doc)
	}
	first := doc["components"].(Schema)["schemas"].(Schema)
	first["Error"].(Schema)["type"] = "invalid"
	if NewDocument("Other", "1.0.1")["components"].(Schema)["schemas"].(Schema)["Error"].(Schema)["type"] != "object" {
		t.Fatal("shared mutable schema")
	}
}
