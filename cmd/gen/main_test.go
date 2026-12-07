package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelectSuccessSchema(t *testing.T) {
	s200 := &Schema{Ref: "#/definitions/A"}
	s201 := &Schema{Ref: "#/definitions/B"}
	s202 := &Schema{Ref: "#/definitions/C"}
	s206 := &Schema{Ref: "#/definitions/D"}
	s207 := &Schema{Ref: "#/definitions/E"}

	if got := selectSuccessSchema(map[string]Response{
		"200": {Schema: s200},
		"202": {Schema: s202},
	}); got != s200 {
		t.Fatalf("expected 200 to take precedence, got %#v", got)
	}

	if got := selectSuccessSchema(map[string]Response{
		"201": {Schema: s201},
		"202": {Schema: s202},
	}); got != s201 {
		t.Fatalf("expected 201 fallback, got %#v", got)
	}

	if got := selectSuccessSchema(map[string]Response{
		"202": {Schema: s202},
		"400": {Schema: s200},
	}); got != s202 {
		t.Fatalf("expected 202 fallback, got %#v", got)
	}

	if got := selectSuccessSchema(map[string]Response{"206": {Schema: s206}}); got != s206 {
		t.Fatalf("expected 206 fallback, got %#v", got)
	}

	if got := selectSuccessSchema(map[string]Response{"207": {Schema: s207}}); got != s207 {
		t.Fatalf("expected 207 fallback, got %#v", got)
	}

	if got := selectSuccessSchema(map[string]Response{"204": {}, "404": {Schema: s200}}); got != nil {
		t.Fatalf("expected nil for 204/404, got %#v", got)
	}
}

func TestSanitizersAndAdditionalProperties(t *testing.T) {
	if got := sanitizePkgName("Users & Groups"); got != "usersgroups" {
		t.Fatalf("sanitizePkgName = %q", got)
	}
	if got := sanitizeGoIdent("2fa_enabled"); got != "N2faEnabled" {
		t.Fatalf("sanitizeGoIdent = %q", got)
	}

	used := map[string]bool{}
	if got := safeParamName("headers", used); got != "pHeaders" {
		t.Fatalf("safeParamName(headers) = %q, want pHeaders", got)
	}
	if got := safeParamName("opts", used); got != "pOpts" {
		t.Fatalf("safeParamName(opts) = %q, want pOpts", got)
	}
	if got := safeParamName("type", used); got != "pType" {
		t.Fatalf("safeParamName(type) = %q, want pType", got)
	}

	var boolAP Schema
	if err := json.Unmarshal([]byte(`{"type":"object","additionalProperties":true}`), &boolAP); err != nil {
		t.Fatalf("unmarshal bool additionalProperties: %v", err)
	}
	if got := resolvePropertyType(boolAP, nil); got != "map[string]any" {
		t.Fatalf("bool additionalProperties resolved to %q, want map[string]any", got)
	}

	var typedAP Schema
	if err := json.Unmarshal([]byte(`{"type":"object","additionalProperties":{"$ref":"#/definitions/TypedValue"}}`), &typedAP); err != nil {
		t.Fatalf("unmarshal typed additionalProperties: %v", err)
	}
	if got := resolvePropertyType(typedAP, nil); got != "map[string]*TypedValue" {
		t.Fatalf("typed additionalProperties resolved to %q, want map[string]*TypedValue", got)
	}
}

func TestBuildStructsAndEndpoint(t *testing.T) {
	specJSON := `{
		"definitions": {
			"BaseItem": {
				"type": "object",
				"required": ["id"],
				"properties": {
					"id": {"type": "string"},
					"active": {"type": "boolean"}
				}
			},
			"ChildItem": {
				"allOf": [
					{"$ref": "#/definitions/BaseItem"},
					{
						"type": "object",
						"properties": {
							"attrs": {
								"type": "object",
								"additionalProperties": {"type": "integer", "format": "int64"}
							}
						}
					}
				]
			},
			"AsyncJob": {
				"type": "object",
				"properties": {
					"jobId": {"type": "string"}
				}
			}
		}
	}`

	var spec SwaggerSpec
	if err := json.Unmarshal([]byte(specJSON), &spec); err != nil {
		t.Fatalf("unmarshal spec: %v", err)
	}

	op := Operation{
		Tags:        []string{"Sample"},
		OperationID: "postSampleJob",
		Summary:     "Create sample job",
		Parameters: []Parameter{
			{Name: "itemId", In: "path", Required: true, Type: "string"},
			{Name: "force", In: "query", Required: false, Type: "boolean"},
			{Name: "Idempotency-Key", In: "header", Required: false, Type: "string"},
			{Name: "body", In: "body", Required: true, Schema: &Schema{Ref: "#/definitions/ChildItem"}},
		},
		Responses: map[string]Response{
			"202": {Schema: &Schema{Ref: "#/definitions/AsyncJob"}},
		},
	}

	ep, usedDefs := buildEndpoint("POST", "/api/v2/sample/{itemId}/jobs", op, spec.Definitions)
	if ep.ReturnType != "*AsyncJob" {
		t.Fatalf("ReturnType = %q, want *AsyncJob", ep.ReturnType)
	}
	if !ep.UsesHeaders || len(ep.OptionFields) != 2 {
		t.Fatalf("expected UsesHeaders=true and 2 OptionFields, got UsesHeaders=%v fields=%+v", ep.UsesHeaders, ep.OptionFields)
	}

	closure := expandDefinitionClosure(usedDefs, spec.Definitions)
	structs := buildStructs(closure, spec.Definitions)

	var child StructData
	for _, st := range structs {
		if st.GoName == "ChildItem" {
			child = st
		}
	}
	if len(child.Fields) != 3 {
		t.Fatalf("expected 3 fields on ChildItem, got %+v", child.Fields)
	}

	fieldByName := map[string]StructFieldData{}
	for _, f := range child.Fields {
		fieldByName[f.GoName] = f
	}
	if fieldByName["Id"].GoType != "string" || fieldByName["Id"].OmitEmpty {
		t.Fatalf("expected required Id string without omitempty, got %+v", fieldByName["Id"])
	}
	if fieldByName["Active"].GoType != "*bool" || !fieldByName["Active"].OmitEmpty {
		t.Fatalf("expected optional Active *bool with omitempty, got %+v", fieldByName["Active"])
	}
	if fieldByName["Attrs"].GoType != "map[string]int64" {
		t.Fatalf("expected Attrs map[string]int64, got %+v", fieldByName["Attrs"])
	}

	outDir := t.TempDir()
	ep.OptionsType = ep.FuncName + "Options"
	pkgData := PackageData{
		ModuleName:  "example.com/mod",
		PkgName:     "sample",
		UsesFmt:     true,
		UsesHTTP:    true,
		UsesStrings: true,
		Endpoints:   []EndpointData{ep},
		Structs:     structs,
	}
	modelsPath := filepath.Join(outDir, "models.go")
	opsPath := filepath.Join(outDir, "operations.go")
	if err := renderToFile(modelsPath, modelsTmpl, pkgData); err != nil {
		t.Fatalf("render models: %v", err)
	}
	if err := renderToFile(opsPath, operationsTmpl, pkgData); err != nil {
		t.Fatalf("render operations: %v", err)
	}
	opsBytes, err := os.ReadFile(opsPath)
	if err != nil {
		t.Fatalf("read rendered operations.go: %v", err)
	}
	if !strings.Contains(string(opsBytes), "DoJSONWithHeaders") {
		t.Fatalf("expected generated operations.go to call DoJSONWithHeaders")
	}
}
