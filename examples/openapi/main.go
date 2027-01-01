// Command openapi prints a complete example document without starting an HTTP server.
package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/lshaofan/go-framework/v2/pkg/openapi"
)

func main() {
	doc := openapi.NewDocument("Inventory", "1.0.0")
	doc["components"].(openapi.Schema)["schemas"].(openapi.Schema)["Item"] = openapi.Schema{
		"type": "object", "required": []string{"id", "name"},
		"properties": openapi.Schema{
			"id": openapi.Schema{"type": "string"}, "name": openapi.Schema{"type": "string"},
		},
	}
	item := openapi.Schema{"$ref": "#/components/schemas/Item"}
	doc["paths"].(openapi.Schema)["/items"] = openapi.Schema{
		"get": openapi.Schema{
			"operationId": "listItems",
			"responses": openapi.Schema{
				"200":     openapi.JSONResponse("商品列表", openapi.Success(openapi.Page(item, false))),
				"default": openapi.Schema{"$ref": "#/components/responses/Error"},
			},
		},
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		log.Fatal(err)
	}
}
