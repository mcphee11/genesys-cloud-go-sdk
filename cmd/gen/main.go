package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

// --- Minimal Swagger 2.0 Schema Types ---

type SwaggerSpec struct {
	Paths       map[string]map[string]Operation `json:"paths"`
	Definitions map[string]Schema               `json:"definitions"`
}

type Operation struct {
	Tags        []string            `json:"tags"`
	OperationID string              `json:"operationId"`
	Summary     string              `json:"summary"`
	Description string              `json:"description"`
	Deprecated  bool                `json:"deprecated"`
	Parameters  []Parameter         `json:"parameters"`
	Responses   map[string]Response `json:"responses"`
}

type Parameter struct {
	Name     string  `json:"name"`
	In       string  `json:"in"` // "path", "query", "body", "header"
	Required bool    `json:"required"`
	Type     string  `json:"type"`
	Format   string  `json:"format"`
	Schema   *Schema `json:"schema"`
	Items    *Items  `json:"items"`
}

type Response struct {
	Description string  `json:"description"`
	Schema      *Schema `json:"schema"`
}

type Schema struct {
	Ref                  string                `json:"$ref"`
	Type                 string                `json:"type"`
	Format               string                `json:"format"`
	Items                *Schema               `json:"items"`
	Properties           map[string]Schema     `json:"properties"`
	Required             []string              `json:"required"`
	AdditionalProperties *AdditionalProperties `json:"additionalProperties"`
	AllOf                []Schema              `json:"allOf"`
	Enum                 []any                 `json:"enum"`
}

// AdditionalProperties handles Swagger 2.0 additionalProperties which can be
// either a boolean or a Schema object.
type AdditionalProperties struct {
	Schema *Schema
}

func (a *AdditionalProperties) UnmarshalJSON(data []byte) error {
	var b bool
	if err := json.Unmarshal(data, &b); err == nil {
		return nil
	}
	var s Schema
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	a.Schema = &s
	return nil
}

type Items struct {
	Type   string `json:"type"`
	Format string `json:"format"`
	Ref    string `json:"$ref"`
}

// --- Intermediate Model for Templates ---

type PagedData struct {
	FuncName              string
	PageNumberRequired    bool
	PageNumberOptionField string
	PageNumberOptionType  string // "*int" or "int"
	HasPageCount          bool
	PageCountIsPtr        bool
	HasPageNumberField    bool
	PageNumberFieldIsPtr  bool
}

type EndpointData struct {
	FuncName            string
	Method              string
	Path                string
	PathParams          []ParamData
	RequiredQueryParams []ParamData
	OptionsType         string
	OptionFields        []OptionFieldData
	UsesHeaders         bool
	BodyType            string // empty if no body
	ReturnType          string // empty if 204/no content
	DocLines            []string
	Deprecated          bool
	Paged               *PagedData
}

type ParamData struct {
	GoName   string
	WireName string
	GoType   string
	ElemType string
	IsSlice  bool
	Required bool
}

type OptionFieldData struct {
	Kind     string // "query" or "header"
	GoName   string
	WireName string
	GoType   string
	ElemType string
	IsSlice  bool
}

type StructFieldData struct {
	GoName    string
	JSONName  string
	GoType    string
	OmitEmpty bool
}

type StructData struct {
	GoName string
	Fields []StructFieldData
}

type PackageData struct {
	ModuleName  string
	PkgName     string
	UsesFmt     bool
	UsesHTTP    bool
	UsesStrings bool
	Endpoints   []EndpointData
	Structs     []StructData
}

func main() {
	specPath := flag.String("spec", "swagger.json", "path to Genesys Cloud swagger.json")
	outDir := flag.String("out", "./sdk", "output directory for generated SDK")
	moduleName := flag.String("module", "github.com/mcphee11/genesys-cloud-go-sdk", "Go module path")
	tagsCSV := flag.String("tags", "", "comma-separated Swagger tags to generate (empty = all)")
	flag.Parse()

	raw, err := os.ReadFile(*specPath)
	if err != nil {
		fatalf("read spec: %v", err)
	}

	var spec SwaggerSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		fatalf("parse spec: %v", err)
	}

	allowedTags := parseTagFilter(*tagsCSV)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatalf("mkdir out: %v", err)
	}

	if err := writeClientPackage(filepath.Join(*outDir, "client"), *moduleName); err != nil {
		fatalf("write client package: %v", err)
	}

	opsByTag := make(map[string][]EndpointData)
	refsByTag := make(map[string]map[string]bool)

	paths := make([]string, 0, len(spec.Paths))
	for path := range spec.Paths {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	for _, path := range paths {
		methods := spec.Paths[path]
		methodNames := make([]string, 0, len(methods))
		for method := range methods {
			methodNames = append(methodNames, method)
		}
		sort.Strings(methodNames)

		for _, method := range methodNames {
			op := methods[method]
			httpMethod := strings.ToUpper(method)
			if !isHTTPMethod(httpMethod) {
				continue
			}

			tag := "default"
			if len(op.Tags) > 0 {
				tag = op.Tags[0]
			}
			if len(allowedTags) > 0 && !allowedTags[strings.ToLower(tag)] {
				continue
			}

			pkgName := sanitizePkgName(tag)
			if refsByTag[pkgName] == nil {
				refsByTag[pkgName] = make(map[string]bool)
			}

			ep, usedDefs := buildEndpoint(httpMethod, path, op, spec.Definitions)
			opsByTag[pkgName] = append(opsByTag[pkgName], ep)
			for defName := range usedDefs {
				refsByTag[pkgName][defName] = true
			}
		}
	}

	pkgNames := make([]string, 0, len(opsByTag))
	for pkgName := range opsByTag {
		pkgNames = append(pkgNames, pkgName)
	}
	sort.Strings(pkgNames)

	for _, pkgName := range pkgNames {
		endpoints := opsByTag[pkgName]
		closure := expandDefinitionClosure(refsByTag[pkgName], spec.Definitions)
		structs := buildStructs(closure, spec.Definitions)

		structByName := make(map[string]StructData, len(structs))
		reservedNames := make(map[string]bool, len(structs)+len(endpoints)*2)
		for _, st := range structs {
			structByName[st.GoName] = st
			reservedNames[st.GoName] = true
		}

		// Pass 1: assign names to all real endpoints and option structs first so
		// generated *AllPages helpers never steal an existing operation name.
		for i := range endpoints {
			name := endpoints[i].FuncName
			for reservedNames[name] {
				name = name + "Op"
			}
			endpoints[i].FuncName = name
			reservedNames[name] = true

			if len(endpoints[i].OptionFields) > 0 {
				optsName := name + "Options"
				for reservedNames[optsName] {
					optsName += "Opts"
				}
				endpoints[i].OptionsType = optsName
				reservedNames[optsName] = true
			}
		}

		// Pass 2: attach consistent *AllPages pagination helpers without colliding
		// with real symbols.
		for i := range endpoints {
			endpoints[i].Paged = detectPagedEndpoint(endpoints[i], structByName)
			if endpoints[i].Paged != nil {
				allName := endpoints[i].FuncName + "AllPages"
				for reservedNames[allName] {
					allName += "Op"
				}
				endpoints[i].Paged.FuncName = allName
				reservedNames[allName] = true
			}
		}

		var usesFmt, usesHTTP, usesStrings bool
		for _, ep := range endpoints {
			if len(ep.PathParams) > 0 {
				usesFmt = true
				usesStrings = true
			}
			for _, qp := range ep.RequiredQueryParams {
				if qp.IsSlice && qp.ElemType != "string" {
					usesFmt = true
				} else if !qp.IsSlice && qp.GoType != "string" {
					usesFmt = true
				}
			}
			for _, opt := range ep.OptionFields {
				if opt.Kind == "header" {
					usesHTTP = true
					continue
				}
				if opt.IsSlice && opt.ElemType != "string" {
					usesFmt = true
				} else if !opt.IsSlice && opt.GoType != "*string" && opt.GoType != "string" {
					usesFmt = true
				}
			}
		}

		sort.Slice(endpoints, func(i, j int) bool {
			return endpoints[i].FuncName < endpoints[j].FuncName
		})
		sort.Slice(structs, func(i, j int) bool {
			return structs[i].GoName < structs[j].GoName
		})

		pkgDir := filepath.Join(*outDir, pkgName)
		if err := os.MkdirAll(pkgDir, 0o755); err != nil {
			fatalf("mkdir %s: %v", pkgDir, err)
		}

		data := PackageData{
			ModuleName:  *moduleName,
			PkgName:     pkgName,
			UsesFmt:     usesFmt,
			UsesHTTP:    usesHTTP,
			UsesStrings: usesStrings,
			Endpoints:   endpoints,
			Structs:     structs,
		}

		if err := renderToFile(filepath.Join(pkgDir, "models.go"), modelsTmpl, data); err != nil {
			fatalf("render %s models: %v", pkgName, err)
		}
		if err := renderToFile(filepath.Join(pkgDir, "operations.go"), operationsTmpl, data); err != nil {
			fatalf("render %s operations: %v", pkgName, err)
		}
	}

	fmt.Printf("Generated %d domain packages into %s\n", len(opsByTag), *outDir)
}

func detectPagedEndpoint(ep EndpointData, structByName map[string]StructData) *PagedData {
	if ep.Method != "GET" || !strings.HasPrefix(ep.ReturnType, "*") {
		return nil
	}

	retStructName := strings.TrimPrefix(ep.ReturnType, "*")
	st, ok := structByName[retStructName]
	if !ok {
		return nil
	}

	var hasEntities, hasPageCount, pageCountIsPtr, hasPageNumField, pageNumFieldIsPtr bool
	for _, f := range st.Fields {
		switch f.JSONName {
		case "entities":
			if strings.HasPrefix(f.GoType, "[]") {
				hasEntities = true
			}
		case "pageCount":
			switch f.GoType {
			case "int":
				hasPageCount = true
				pageCountIsPtr = false
			case "*int":
				hasPageCount = true
				pageCountIsPtr = true
			}
		case "pageNumber":
			switch f.GoType {
			case "int":
				hasPageNumField = true
				pageNumFieldIsPtr = false
			case "*int":
				hasPageNumField = true
				pageNumFieldIsPtr = true
			}
		}
	}

	if !hasEntities || !hasPageCount {
		return nil
	}

	for _, qp := range ep.RequiredQueryParams {
		if qp.WireName == "pageNumber" && qp.GoType == "int" {
			return &PagedData{
				PageNumberRequired:   true,
				HasPageCount:         hasPageCount,
				PageCountIsPtr:       pageCountIsPtr,
				HasPageNumberField:   hasPageNumField,
				PageNumberFieldIsPtr: pageNumFieldIsPtr,
			}
		}
	}

	for _, opt := range ep.OptionFields {
		if opt.Kind == "query" && opt.WireName == "pageNumber" && (opt.GoType == "*int" || opt.GoType == "int") {
			return &PagedData{
				PageNumberRequired:    false,
				PageNumberOptionField: opt.GoName,
				PageNumberOptionType:  opt.GoType,
				HasPageCount:          hasPageCount,
				PageCountIsPtr:        pageCountIsPtr,
				HasPageNumberField:    hasPageNumField,
				PageNumberFieldIsPtr:  pageNumFieldIsPtr,
			}
		}
	}

	return nil
}

func buildEndpoint(method, path string, op Operation, defs map[string]Schema) (EndpointData, map[string]bool) {
	usedDefs := make(map[string]bool)
	usedParams := make(map[string]bool)
	usedOptFields := make(map[string]bool)

	ep := EndpointData{
		FuncName:   sanitizeGoIdent(op.OperationID),
		Method:     method,
		Path:       path,
		DocLines:   buildDocLines(op.Summary, op.Description),
		Deprecated: op.Deprecated,
	}
	if ep.FuncName == "" {
		ep.FuncName = sanitizeGoIdent(method + "_" + path)
	}

	for _, p := range op.Parameters {
		switch p.In {
		case "path":
			ep.PathParams = append(ep.PathParams, ParamData{
				GoName:   safeParamName(p.Name, usedParams),
				WireName: p.Name,
				GoType:   swaggerPrimitiveToGo(p.Type, p.Format),
				Required: true,
			})
		case "query":
			isSlice := p.Type == "array" && p.Items != nil
			elemType := ""
			goType := swaggerPrimitiveToGo(p.Type, p.Format)
			if isSlice {
				elemType = swaggerPrimitiveToGo(p.Items.Type, p.Items.Format)
				goType = "[]" + elemType
			}
			if p.Required {
				ep.RequiredQueryParams = append(ep.RequiredQueryParams, ParamData{
					GoName:   safeParamName(p.Name, usedParams),
					WireName: p.Name,
					GoType:   goType,
					ElemType: elemType,
					IsSlice:  isSlice,
					Required: true,
				})
			} else {
				optType := goType
				if !isSlice && isScalarGoType(optType) {
					optType = "*" + optType
				}
				ep.OptionFields = append(ep.OptionFields, OptionFieldData{
					Kind:     "query",
					GoName:   safeOptionFieldName(p.Name, usedOptFields),
					WireName: p.Name,
					GoType:   optType,
					ElemType: elemType,
					IsSlice:  isSlice,
				})
			}
		case "header":
			ep.UsesHeaders = true
			goType := swaggerPrimitiveToGo(p.Type, p.Format)
			if isScalarGoType(goType) {
				goType = "*" + goType
			}
			ep.OptionFields = append(ep.OptionFields, OptionFieldData{
				Kind:     "header",
				GoName:   safeOptionFieldName(p.Name, usedOptFields),
				WireName: p.Name,
				GoType:   goType,
			})
		case "body":
			if p.Schema != nil {
				ep.BodyType = resolveSchemaGoType(p.Schema, defs, usedDefs)
			}
		}
	}

	if schema := selectSuccessSchema(op.Responses); schema != nil {
		ep.ReturnType = resolveSchemaGoType(schema, defs, usedDefs)
	}

	return ep, usedDefs
}

func buildDocLines(summary, description string) []string {
	s := strings.TrimSpace(summary)
	d := strings.TrimSpace(description)

	var combined string
	switch {
	case s != "" && d != "":
		if strings.HasPrefix(d, s) {
			combined = d
		} else {
			combined = s + "\n\n" + d
		}
	case s != "":
		combined = s
	case d != "":
		combined = d
	}

	if combined == "" {
		return nil
	}

	rawLines := strings.Split(strings.ReplaceAll(combined, "\r\n", "\n"), "\n")
	lines := make([]string, 0, len(rawLines))
	prevBlank := false

	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if len(lines) > 0 && !prevBlank {
				lines = append(lines, "")
				prevBlank = true
			}
			continue
		}
		lines = append(lines, trimmed)
		prevBlank = false
	}

	return lines
}

// selectSuccessSchema picks the primary 2xx response schema, falling back to
// 201/202/206/207 (or any other 2xx code) when 200 is absent or has no body.
func selectSuccessSchema(responses map[string]Response) *Schema {
	for _, code := range []string{"200", "201", "202", "206", "207"} {
		if resp, ok := responses[code]; ok && resp.Schema != nil {
			return resp.Schema
		}
	}

	var extra []string
	for code, resp := range responses {
		if strings.HasPrefix(code, "2") && resp.Schema != nil {
			extra = append(extra, code)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		return responses[extra[0]].Schema
	}
	return nil
}

func resolveSchemaGoType(s *Schema, defs map[string]Schema, usedDefs map[string]bool) string {
	if s == nil {
		return "any"
	}
	if s.Ref != "" {
		defName := refToName(s.Ref)
		usedDefs[defName] = true
		return "*" + sanitizeGoIdent(defName)
	}
	if s.Type == "array" && s.Items != nil {
		return "[]" + resolveSchemaGoType(s.Items, defs, usedDefs)
	}
	if s.AdditionalProperties != nil && s.AdditionalProperties.Schema != nil {
		return "map[string]" + resolveSchemaGoType(s.AdditionalProperties.Schema, defs, usedDefs)
	}
	return swaggerPrimitiveToGo(s.Type, s.Format)
}

func expandDefinitionClosure(seeds map[string]bool, defs map[string]Schema) map[string]bool {
	visited := make(map[string]bool)
	queue := make([]string, 0, len(seeds))
	for name := range seeds {
		if !visited[name] {
			visited[name] = true
			queue = append(queue, name)
		}
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		schema, ok := defs[curr]
		if !ok {
			continue
		}

		for _, childRef := range collectSchemaRefs(schema) {
			if !visited[childRef] {
				visited[childRef] = true
				queue = append(queue, childRef)
			}
		}
	}
	return visited
}

func collectSchemaRefs(s Schema) []string {
	var refs []string
	if s.Ref != "" {
		refs = append(refs, refToName(s.Ref))
	}
	if s.Items != nil {
		refs = append(refs, collectSchemaRefs(*s.Items)...)
	}
	if s.AdditionalProperties != nil && s.AdditionalProperties.Schema != nil {
		refs = append(refs, collectSchemaRefs(*s.AdditionalProperties.Schema)...)
	}
	for _, prop := range s.Properties {
		refs = append(refs, collectSchemaRefs(prop)...)
	}
	for _, sub := range s.AllOf {
		refs = append(refs, collectSchemaRefs(sub)...)
	}
	return refs
}

func buildStructs(defNames map[string]bool, defs map[string]Schema) []StructData {
	sortedDefs := make([]string, 0, len(defNames))
	for defName := range defNames {
		sortedDefs = append(sortedDefs, defName)
	}
	sort.Strings(sortedDefs)

	var out []StructData
	for _, defName := range sortedDefs {
		schema, ok := defs[defName]
		if !ok {
			continue
		}

		reqSet := make(map[string]bool)
		collectRequiredSet(schema, defs, reqSet)

		fieldsMap := make(map[string]StructFieldData)
		collectProperties(schema, defs, reqSet, fieldsMap)

		fields := make([]StructFieldData, 0, len(fieldsMap))
		for _, f := range fieldsMap {
			fields = append(fields, f)
		}
		sort.Slice(fields, func(i, j int) bool {
			return fields[i].GoName < fields[j].GoName
		})

		out = append(out, StructData{
			GoName: sanitizeGoIdent(defName),
			Fields: fields,
		})
	}
	return out
}

func collectRequiredSet(s Schema, defs map[string]Schema, reqSet map[string]bool) {
	for _, sub := range s.AllOf {
		if sub.Ref != "" {
			if parent, ok := defs[refToName(sub.Ref)]; ok {
				collectRequiredSet(parent, defs, reqSet)
			}
		}
		collectRequiredSet(sub, defs, reqSet)
	}
	for _, name := range s.Required {
		reqSet[name] = true
	}
}

func collectProperties(s Schema, defs map[string]Schema, reqSet map[string]bool, fields map[string]StructFieldData) {
	for _, sub := range s.AllOf {
		if sub.Ref != "" {
			if parent, ok := defs[refToName(sub.Ref)]; ok {
				collectProperties(parent, defs, reqSet, fields)
			}
		}
		collectProperties(sub, defs, reqSet, fields)
	}

	propNames := make([]string, 0, len(s.Properties))
	for propName := range s.Properties {
		propNames = append(propNames, propName)
	}
	sort.Strings(propNames)

	for _, propName := range propNames {
		propSchema := s.Properties[propName]
		goName := sanitizeGoIdent(propName)
		if goName == "" {
			continue
		}
		goType := resolvePropertyType(propSchema, defs)
		required := reqSet[propName]
		if !required && isScalarGoType(goType) {
			goType = "*" + goType
		}
		fields[goName] = StructFieldData{
			GoName:    goName,
			JSONName:  propName,
			GoType:    goType,
			OmitEmpty: !required,
		}
	}
}

func resolvePropertyType(s Schema, defs map[string]Schema) string {
	if s.Ref != "" {
		return "*" + sanitizeGoIdent(refToName(s.Ref))
	}
	if s.Type == "array" && s.Items != nil {
		return "[]" + resolvePropertyType(*s.Items, defs)
	}
	if s.AdditionalProperties != nil && s.AdditionalProperties.Schema != nil {
		return "map[string]" + resolvePropertyType(*s.AdditionalProperties.Schema, defs)
	}
	if s.Type == "object" {
		return "map[string]any"
	}
	return swaggerPrimitiveToGo(s.Type, s.Format)
}

func isScalarGoType(goType string) bool {
	switch goType {
	case "bool", "int", "int64", "float32", "float64", "string":
		return true
	default:
		return false
	}
}

func swaggerPrimitiveToGo(swaggerType, format string) string {
	switch swaggerType {
	case "integer":
		if format == "int64" {
			return "int64"
		}
		return "int"
	case "number":
		if format == "float" {
			return "float32"
		}
		return "float64"
	case "boolean":
		return "bool"
	case "string":
		return "string"
	case "object", "":
		return "map[string]any"
	default:
		return "any"
	}
}

func refToName(ref string) string {
	parts := strings.Split(ref, "/")
	return parts[len(parts)-1]
}

func parseTagFilter(csv string) map[string]bool {
	out := make(map[string]bool)
	for _, part := range strings.Split(csv, ",") {
		t := strings.TrimSpace(strings.ToLower(part))
		if t != "" {
			out[t] = true
		}
	}
	return out
}

func isHTTPMethod(m string) bool {
	switch m {
	case "GET", "POST", "PUT", "PATCH", "DELETE":
		return true
	default:
		return false
	}
}

func sanitizePkgName(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(raw) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if s == "" {
		return "api"
	}
	return s
}

func sanitizeGoIdent(raw string) string {
	var b strings.Builder
	upperNext := true
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			if upperNext {
				b.WriteString(strings.ToUpper(string(r)))
				upperNext = false
			} else {
				b.WriteRune(r)
			}
		} else {
			upperNext = true
		}
	}
	res := b.String()
	if res == "" {
		return "Field"
	}
	if res[0] >= '0' && res[0] <= '9' {
		return "N" + res
	}
	return res
}

func sanitizeGoParam(raw string) string {
	ident := sanitizeGoIdent(raw)
	if ident == "" {
		return "param"
	}
	param := strings.ToLower(ident[:1]) + ident[1:]
	if isGoKeyword(param) {
		return "p" + ident
	}
	return param
}

func safeParamName(raw string, used map[string]bool) string {
	name := sanitizeGoParam(raw)
	switch name {
	case "ctx", "c", "path", "query", "headers", "opts", "url", "out", "body":
		name = "p" + strings.ToUpper(name[:1]) + name[1:]
	}
	base := name
	i := 2
	for used[name] {
		name = fmt.Sprintf("%s%d", base, i)
		i++
	}
	used[name] = true
	return name
}

func safeOptionFieldName(raw string, used map[string]bool) string {
	name := sanitizeGoIdent(raw)
	base := name
	i := 2
	for used[name] {
		name = fmt.Sprintf("%s%d", base, i)
		i++
	}
	used[name] = true
	return name
}

func isGoKeyword(s string) bool {
	switch s {
	case "break", "case", "chan", "const", "continue",
		"default", "defer", "else", "fallthrough", "for",
		"func", "go", "goto", "if", "import",
		"interface", "map", "package", "range", "return",
		"select", "struct", "switch", "type", "var":
		return true
	default:
		return false
	}
}

func renderToFile(path, tmplText string, data any) error {
	tmpl, err := template.New("gen").Parse(tmplText)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}
	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		_ = os.WriteFile(path, buf.Bytes(), 0o644)
		return fmt.Errorf("gofmt %s: %w", path, err)
	}
	return os.WriteFile(path, formatted, 0o644)
}

func fatalf(msg string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+msg+"\n", args...)
	os.Exit(1)
}

// --- Runtime Client Package (Zero External Dependencies) ---

func writeClientPackage(dir, moduleName string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	_ = moduleName
	return os.WriteFile(filepath.Join(dir, "client.go"), []byte(clientGoSource), 0o644)
}

const clientGoSource = `package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const DefaultRegion = "mypurecloud.com"

type Config struct {
	Region         string // e.g., "mypurecloud.com", "mypurecloud.com.au", "usw2.pure.cloud"
	BaseURL        string // optional override; defaults to "https://api." + region
	AuthURL        string // optional override; defaults to "https://login." + region + "/oauth/token"
	ClientID       string
	ClientSecret   string
	MaxRetries     int
	MaxConcurrency int
	HTTPClient     *http.Client
}

type Client struct {
	cfg      Config
	http     *http.Client
	authHTTP *http.Client
	mu       sync.RWMutex
	token    string
	expiry   time.Time
	sem      chan struct{}
}

// Ptr returns a pointer to v, useful for setting optional fields.
func Ptr[T any](v T) *T {
	return &v
}

// Deref returns *p when p is non-nil, or the zero value of T otherwise.
func Deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("genesys api error: status %d: %s", e.StatusCode, e.Body)
}

func RegionURLs(region string) (baseURL, authURL string) {
	r := strings.TrimSpace(region)
	r = strings.TrimPrefix(r, "https://")
	r = strings.TrimPrefix(r, "http://")
	r = strings.TrimPrefix(r, "api.")
	r = strings.TrimPrefix(r, "login.")
	r = strings.TrimSuffix(r, "/")
	if r == "" {
		r = DefaultRegion
	}
	return "https://api." + r, "https://login." + r + "/oauth/token"
}

func New(cfg Config) *Client {
	region := cfg.Region
	if region == "" {
		region = DefaultRegion
	}
	derivedBase, derivedAuth := RegionURLs(region)

	if cfg.BaseURL == "" {
		cfg.BaseURL = derivedBase
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.AuthURL == "" {
		cfg.AuthURL = derivedAuth
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 4
	}
	if cfg.MaxConcurrency <= 0 {
		cfg.MaxConcurrency = 16
	}

	c := &Client{
		cfg: cfg,
		sem: make(chan struct{}, cfg.MaxConcurrency),
	}

	baseTransport := http.DefaultTransport
	timeout := 30 * time.Second
	var jar http.CookieJar
	var checkRedirect func(*http.Request, []*http.Request) error
	if cfg.HTTPClient != nil {
		if cfg.HTTPClient.Transport != nil {
			baseTransport = cfg.HTTPClient.Transport
		}
		if cfg.HTTPClient.Timeout > 0 {
			timeout = cfg.HTTPClient.Timeout
		}
		jar = cfg.HTTPClient.Jar
		checkRedirect = cfg.HTTPClient.CheckRedirect
	}

	c.authHTTP = &http.Client{
		Timeout:       timeout,
		Transport:     baseTransport,
		Jar:           jar,
		CheckRedirect: checkRedirect,
	}
	c.http = &http.Client{
		Timeout:       timeout,
		Transport:     &resilientTransport{client: c, base: baseTransport},
		Jar:           jar,
		CheckRedirect: checkRedirect,
	}
	return c
}

func (c *Client) getToken(ctx context.Context, forceRefresh bool, staleToken string) (string, error) {
	c.mu.RLock()
	if !forceRefresh && c.token != "" && time.Now().Add(30*time.Second).Before(c.expiry) {
		tok := c.token
		c.mu.RUnlock()
		return tok, nil
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	if !forceRefresh && c.token != "" && time.Now().Add(30*time.Second).Before(c.expiry) {
		return c.token, nil
	}
	if forceRefresh && staleToken != "" && c.token != "" && c.token != staleToken && time.Now().Add(30*time.Second).Before(c.expiry) {
		return c.token, nil
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.AuthURL, bytes.NewBufferString(form.Encode()))
	if err != nil {
		return "", err
	}
	basic := base64.StdEncoding.EncodeToString([]byte(c.cfg.ClientID + ":" + c.cfg.ClientSecret))
	req.Header.Set("Authorization", "Basic "+basic)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.authHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", &APIError{StatusCode: resp.StatusCode, Body: string(b)}
	}

	var tokenResp struct {
		AccessToken string ` + "`json:\"access_token\"`" + `
		ExpiresIn   int    ` + "`json:\"expires_in\"`" + `
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", err
	}

	c.token = tokenResp.AccessToken
	if tokenResp.ExpiresIn > 0 {
		c.expiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	} else {
		c.expiry = time.Time{}
	}
	return c.token, nil
}

type resilientTransport struct {
	client *Client
	base   http.RoundTripper
}

func (t *resilientTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	select {
	case t.client.sem <- struct{}{}:
		defer func() { <-t.client.sem }()
	case <-req.Context().Done():
		return nil, req.Context().Err()
	}

	forceRefresh := false
	refreshedOn401 := false
	var lastToken string
	var lastResp *http.Response
	for attempt := 0; attempt <= t.client.cfg.MaxRetries; attempt++ {
		token, err := t.client.getToken(req.Context(), forceRefresh, lastToken)
		if err != nil {
			return nil, err
		}
		lastToken = token
		forceRefresh = false

		cloned := req.Clone(req.Context())
		cloned.Header.Set("Authorization", "Bearer "+token)

		if attempt > 0 && req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			cloned.Body = body
		}

		resp, err := t.base.RoundTrip(cloned)
		if err != nil {
			if attempt == t.client.cfg.MaxRetries {
				return nil, err
			}
			if err := sleepBackoff(req.Context(), attempt, 0); err != nil {
				return nil, err
			}
			continue
		}

		if resp.StatusCode == http.StatusUnauthorized && !refreshedOn401 && attempt < t.client.cfg.MaxRetries {
			_ = resp.Body.Close()
			lastResp = resp
			forceRefresh = true
			refreshedOn401 = true
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			if attempt == t.client.cfg.MaxRetries {
				return resp, nil
			}
			retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
			_ = resp.Body.Close()
			lastResp = resp
			if err := sleepBackoff(req.Context(), attempt, retryAfter); err != nil {
				return nil, err
			}
			continue
		}

		return resp, nil
	}

	return lastResp, nil
}

func parseRetryAfter(val string) time.Duration {
	val = strings.TrimSpace(val)
	if val == "" {
		return 0
	}
	if secs, err := strconv.Atoi(val); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(val); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func sleepBackoff(ctx context.Context, attempt int, retryAfter time.Duration) error {
	delay := retryAfter
	if delay <= 0 {
		const maxBackoff = 30 * time.Second
		shift := min(max(attempt, 0), 10)
		base := min(time.Duration(200*(1<<shift))*time.Millisecond, maxBackoff)
		jitter := time.Duration(rand.IntN(150)) * time.Millisecond
		delay = base + jitter
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) DoJSON(ctx context.Context, method, path string, query url.Values, payload any, out any) error {
	return c.DoJSONWithHeaders(ctx, method, path, query, nil, payload, out)
}

func (c *Client) DoJSONWithHeaders(ctx context.Context, method, path string, query url.Values, headers http.Header, payload any, out any) error {
	fullURL := c.cfg.BaseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return err
	}
	for k, vals := range headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
		req.GetBody = func() (io.ReadCloser, error) {
			raw, err := json.Marshal(payload)
			if err != nil {
				return nil, err
			}
			return io.NopCloser(bytes.NewReader(raw)), nil
		}
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		return &APIError{StatusCode: resp.StatusCode, Body: string(b)}
	}

	if out != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil && !errors.Is(err, io.EOF) {
			return err
		}
	}
	return nil
}
`

const modelsTmpl = `package {{ .PkgName }}
{{ range .Structs }}
type {{ .GoName }} struct {
{{- range .Fields }}
	{{ .GoName }} {{ .GoType }} ` + "`json:\"{{ .JSONName }}{{ if .OmitEmpty }},omitempty{{ end }}\"`" + `
{{- end }}
}
{{ end }}
`

const operationsTmpl = `package {{ .PkgName }}

import (
	"context"
{{- if .UsesFmt }}
	"fmt"
{{- end }}
{{- if .UsesHTTP }}
	"net/http"
{{- end }}
	"net/url"
{{- if .UsesStrings }}
	"strings"
{{- end }}

	"{{ .ModuleName }}/sdk/client"
)

{{ range .Endpoints }}
{{- $ep := . }}
{{- if .OptionsType }}
type {{ .OptionsType }} struct {
{{- range .OptionFields }}
	{{ .GoName }} {{ .GoType }}
{{- end }}
}
{{ end }}
// {{ .FuncName }} calls the {{ .Method }} {{ .Path }} endpoint.
{{- range .DocLines }}
{{- if eq . "" }}
//
{{- else }}
// {{ . }}
{{- end }}
{{- end }}
{{- if .Deprecated }}
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
{{- end }}
func {{ .FuncName }}(
	ctx context.Context,
	c *client.Client,
{{- range .PathParams }}
	{{ .GoName }} {{ .GoType }},
{{- end }}
{{- range .RequiredQueryParams }}
	{{ .GoName }} {{ .GoType }},
{{- end }}
{{- if .BodyType }}
	body {{ .BodyType }},
{{- end }}
{{- if .OptionsType }}
	opts *{{ .OptionsType }},
{{- end }}
) ({{ if .ReturnType }}{{ .ReturnType }}, {{ end }}error) {
	path := "{{ .Path }}"
{{- range .PathParams }}
	path = strings.ReplaceAll(path, "{"+"{{ .WireName }}"+"}", url.PathEscape(fmt.Sprint({{ .GoName }})))
{{- end }}

	query := url.Values{}
{{- range .RequiredQueryParams }}
{{- if .IsSlice }}
	for _, v := range {{ .GoName }} {
	{{- if eq .ElemType "string" }}
		if v != "" {
			query.Add("{{ .WireName }}", v)
		}
	{{- else }}
		query.Add("{{ .WireName }}", fmt.Sprint(v))
	{{- end }}
	}
{{- else if eq .GoType "string" }}
	if {{ .GoName }} != "" {
		query.Set("{{ .WireName }}", {{ .GoName }})
	}
{{- else }}
	query.Set("{{ .WireName }}", fmt.Sprint({{ .GoName }}))
{{- end }}
{{- end }}
{{- if .UsesHeaders }}
	var headers http.Header
{{- end }}
{{- if .OptionsType }}
	if opts != nil {
	{{- range .OptionFields }}
	{{- if eq .Kind "query" }}
		{{- if .IsSlice }}
		for _, v := range opts.{{ .GoName }} {
		{{- if eq .ElemType "string" }}
			if v != "" {
				query.Add("{{ .WireName }}", v)
			}
		{{- else }}
			query.Add("{{ .WireName }}", fmt.Sprint(v))
		{{- end }}
		}
		{{- else }}
		if opts.{{ .GoName }} != nil {
		{{- if eq .GoType "*string" }}
			query.Set("{{ .WireName }}", *opts.{{ .GoName }})
		{{- else if eq .GoType "string" }}
			if opts.{{ .GoName }} != "" {
				query.Set("{{ .WireName }}", opts.{{ .GoName }})
			}
		{{- else }}
			query.Set("{{ .WireName }}", fmt.Sprint(*opts.{{ .GoName }}))
		{{- end }}
		}
		{{- end }}
	{{- else if eq .Kind "header" }}
		if opts.{{ .GoName }} != nil {
			if headers == nil {
				headers = make(http.Header)
			}
			headers.Set("{{ .WireName }}", *opts.{{ .GoName }})
		}
	{{- end }}
	{{- end }}
	}
{{- end }}

{{- if .ReturnType }}
	var out {{ .ReturnType }}
	{{- if .UsesHeaders }}
	if err := c.DoJSONWithHeaders(ctx, "{{ .Method }}", path, query, headers, {{ if .BodyType }}body{{ else }}nil{{ end }}, &out); err != nil {
	{{- else }}
	if err := c.DoJSON(ctx, "{{ .Method }}", path, query, {{ if .BodyType }}body{{ else }}nil{{ end }}, &out); err != nil {
	{{- end }}
		return out, err
	}
	return out, nil
{{- else }}
	{{- if .UsesHeaders }}
	return c.DoJSONWithHeaders(ctx, "{{ .Method }}", path, query, headers, {{ if .BodyType }}body{{ else }}nil{{ end }}, nil)
	{{- else }}
	return c.DoJSON(ctx, "{{ .Method }}", path, query, {{ if .BodyType }}body{{ else }}nil{{ end }}, nil)
	{{- end }}
{{- end }}
}
{{ if .Paged }}
{{- $paged := .Paged }}
// {{ $paged.FuncName }} fetches all pages from {{ .FuncName }} and concatenates Entities into a single {{ .ReturnType }}.
{{- if .Deprecated }}
//
// Deprecated: This endpoint is deprecated in Genesys Cloud.
{{- end }}
func {{ $paged.FuncName }}(
	ctx context.Context,
	c *client.Client,
{{- range .PathParams }}
	{{ .GoName }} {{ .GoType }},
{{- end }}
{{- range .RequiredQueryParams }}
	{{ .GoName }} {{ .GoType }},
{{- end }}
{{- if .BodyType }}
	body {{ .BodyType }},
{{- end }}
{{- if .OptionsType }}
	opts *{{ .OptionsType }},
{{- end }}
) ({{ .ReturnType }}, error) {
{{- if $paged.PageNumberRequired }}
	pageNumber := 1
{{- else if .OptionsType }}
	var reqOpts {{ .OptionsType }}
	if opts != nil {
		reqOpts = *opts
	}
	reqOpts.{{ $paged.PageNumberOptionField }} = {{ if eq $paged.PageNumberOptionType "*int" }}client.Ptr(1){{ else }}1{{ end }}
{{- end }}

	first, err := {{ .FuncName }}(
		ctx,
		c,
	{{- range .PathParams }}
		{{ .GoName }},
	{{- end }}
	{{- range .RequiredQueryParams }}
		{{- if eq .WireName "pageNumber" }}
		pageNumber,
		{{- else }}
		{{ .GoName }},
		{{- end }}
	{{- end }}
	{{- if .BodyType }}
		body,
	{{- end }}
	{{- if .OptionsType }}
		&reqOpts,
	{{- end }}
	)
	if err != nil || first == nil {
		return first, err
	}

	pageCount := {{ if $paged.PageCountIsPtr }}client.Deref(first.PageCount){{ else }}first.PageCount{{ end }}
	if pageCount <= 1 || len(first.Entities) == 0 {
		{{- if $paged.HasPageNumberField }}
		first.PageNumber = {{ if $paged.PageNumberFieldIsPtr }}client.Ptr(1){{ else }}1{{ end }}
		{{- end }}
		return first, nil
	}

	for page := 2; page <= pageCount; page++ {
		if err := ctx.Err(); err != nil {
			return first, err
		}
		{{- if $paged.PageNumberRequired }}
		pageNumber = page
		{{- else if .OptionsType }}
		reqOpts.{{ $paged.PageNumberOptionField }} = {{ if eq $paged.PageNumberOptionType "*int" }}client.Ptr(page){{ else }}page{{ end }}
		{{- end }}

		nextPage, err := {{ .FuncName }}(
			ctx,
			c,
		{{- range .PathParams }}
			{{ .GoName }},
		{{- end }}
		{{- range .RequiredQueryParams }}
			{{- if eq .WireName "pageNumber" }}
			pageNumber,
			{{- else }}
			{{ .GoName }},
			{{- end }}
		{{- end }}
		{{- if .BodyType }}
			body,
		{{- end }}
		{{- if .OptionsType }}
			&reqOpts,
		{{- end }}
		)
		if err != nil {
			return first, err
		}
		if nextPage == nil || len(nextPage.Entities) == 0 {
			break
		}
		first.Entities = append(first.Entities, nextPage.Entities...)
	}

	{{- if $paged.HasPageNumberField }}
	first.PageNumber = {{ if $paged.PageNumberFieldIsPtr }}client.Ptr(1){{ else }}1{{ end }}
	{{- end }}
	first.PageCount = {{ if $paged.PageCountIsPtr }}client.Ptr(1){{ else }}1{{ end }}
	return first, nil
}
{{ end }}
{{ end }}
`
