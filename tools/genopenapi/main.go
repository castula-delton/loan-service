// Command genopenapi writes a deterministic OpenAPI document to api/openapi.json.
//
// The specification is built from plain maps so that encoding/json sorts object
// keys, which keeps the generated file stable across runs.
package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

func main() {
	spec := map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":   "Loan Service API",
			"version": "1.0.0",
		},
		"paths": map[string]any{
			"/healthz": map[string]any{
				"get": map[string]any{
					"operationId": "healthz",
					"responses": map[string]any{
						"200": map[string]any{"description": "Service is healthy"},
					},
				},
			},
			"/evaluate": map[string]any{
				"post": map[string]any{
					"operationId": "evaluateApplication",
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{"$ref": "#/components/schemas/Application"},
							},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "Evaluation result",
							"content": map[string]any{
								"application/json": map[string]any{
									"schema": map[string]any{"$ref": "#/components/schemas/Result"},
								},
							},
						},
						"400": map[string]any{"description": "Invalid request body"},
						"500": map[string]any{"description": "Evaluation failed"},
					},
				},
			},
		},
		"components": map[string]any{
			"schemas": map[string]any{
				"Application": map[string]any{
					"type":     "object",
					"required": []any{"applicant_id", "age", "requested_amount", "employment_years"},
					"properties": map[string]any{
						"applicant_id":     map[string]any{"type": "string"},
						"age":              map[string]any{"type": "integer"},
						"requested_amount": map[string]any{"type": "integer"},
						"employment_years": map[string]any{"type": "integer"},
					},
				},
				"Reason": map[string]any{
					"type":     "object",
					"required": []any{"code", "message"},
					"properties": map[string]any{
						"code":    map[string]any{"type": "string"},
						"message": map[string]any{"type": "string"},
					},
				},
				"Result": map[string]any{
					"type":     "object",
					"required": []any{"status"},
					"properties": map[string]any{
						"status": map[string]any{
							"type": "string",
							"enum": []any{"APPROVED", "DECLINED", "PENDING"},
						},
						"reasons": map[string]any{
							"type":  "array",
							"items": map[string]any{"$ref": "#/components/schemas/Reason"},
						},
						"score":        map[string]any{"type": "integer"},
						"score_source": map[string]any{"type": "string", "enum": []any{"live", "cache"}},
					},
				},
			},
		},
	}

	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		log.Fatalf("marshal spec: %v", err)
	}
	data = append(data, '\n')

	path := filepath.Join("api", "openapi.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatalf("create api dir: %v", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Fatalf("write spec: %v", err)
	}
}
