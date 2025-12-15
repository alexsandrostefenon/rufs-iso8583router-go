package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"golang.org/x/exp/slices"
)

type OpenApiSecurity struct {
}

type ContactObject struct {
	Name  string `json:"name,omitempty"`
	Url   string `json:"url,omitempty"`
	Email string `json:"email,omitempty"`
}

type InfoObject struct {
	Title       string        `json:"title"`
	Version     string        `json:"version"`
	Description string        `json:"description,omitempty"`
	Contact     ContactObject `json:"contact,omitempty"`
}

type ServerObject struct {
	Url string `json:"url"`
}

type ParameterObject struct {
	Ref         string  `json:"$ref,omitempty"`
	Name        string  `json:"name,omitempty"`
	In          string  `json:"in,omitempty"`
	Description string  `json:"description,omitempty"`
	Required    bool    `json:"required,omitempty"`
	Schema      *Schema `json:"schema,omitempty"`
}

type OperationObject struct {
	Tags        []string                    `json:"tags,omitempty"`
	Description string                      `json:"description,omitempty"`
	OperationId string                      `json:"operationId,omitempty"`
	Parameters  []ParameterObject           `json:"parameters,omitempty"`
	RequestBody *RequestBodyObject          `json:"requestBody,omitempty"`
	Responses   map[string]*ResponseObject  `json:"responses,omitempty"`
	Security    []SecurityRequirementObject `json:"security,omitempty"`
}

type ForeignKey struct {
	TableRef  string   `json:"tableRef"`
	Fields    []string `json:"fields"`
	FieldsRef []string `json:"fieldsRef"`
}

type Schema struct {
	Name               string                `json:"-"`
	PrimaryKeys        []string              `json:"x-primaryKeys,omitempty"`
	UniqueKeys         map[string][]string   `json:"x-uniqueKeys,omitempty"`
	ForeignKeys        map[string]ForeignKey `json:"x-foreignKeys,omitempty"`
	Required           []string              `json:"required,omitempty"`
	Ref                string                `json:"$ref,omitempty"`
	Type               string                `json:"type,omitempty"`
	Format             string                `json:"format,omitempty"`
	Description        string                `json:"description,omitempty"`
	Nullable           bool                  `json:"nullable,omitempty"`
	Essential          bool                  `json:"x-required,omitempty"`
	Title              string                `json:"x-title,omitempty"`
	Hiden              bool                  `json:"x-hiden,omitempty"`
	InternalName       string                `json:"x-internalName,omitempty"`
	Default            string                `json:"default,omitempty"`
	Enum               []any                 `json:"enum,omitempty"`
	EnumLabels         []string              `json:"x-enumLabels,omitempty"`
	IdentityGeneration string                `json:"x-identityGeneration,omitempty"`
	Updatable          bool                  `json:"x-updatable,omitempty"`
	Scale              int                   `json:"x-scale,omitempty"`
	Precision          int                   `json:"x-precision,omitempty"`
	MaxLength          int                   `json:"maxLength,omitempty"`
	Properties         map[string]*Schema    `json:"properties,omitempty"`
	Items              *Schema               `json:"items,omitempty"`
}

type MediaTypeObject struct {
	Schema *Schema `json:"schema"`
}

type RequestBodyObject struct {
	Required bool                        `json:"required,omitempty"`
	Ref      string                      `json:"$ref,omitempty"`
	Content  map[string]*MediaTypeObject `json:"content,omitempty"`
}

type ResponseObject struct {
	Description string                      `json:"description,omitempty"`
	Ref         string                      `json:"$ref,omitempty"`
	Content     map[string]*MediaTypeObject `json:"content,omitempty"`
}

type SecurityScheme struct {
	Type         string `json:"type"`
	Scheme       string `json:"scheme,omitempty"`
	Name         string `json:"name,omitempty"`
	In           string `json:"in,omitempty"`
	BearerFormat string `json:"bearerFormat,omitempty"`
}

type TagObject struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type PathItemObject map[string]*OperationObject

type SecurityRequirementObject map[string][]string

type OpenApi struct {
	Openapi    string                    `json:"openapi"`
	Info       *InfoObject               `json:"info"`
	Servers    []*ServerObject           `json:"servers,omitempty"`
	Paths      map[string]PathItemObject `json:"paths"`
	Components struct {
		Schemas         map[string]*Schema           `json:"schemas,omitempty"`
		Parameters      map[string]*ParameterObject  `json:"parameters,omitempty"`
		RequestBodies   map[string]RequestBodyObject `json:"requestBodies,omitempty"`
		Responses       map[string]ResponseObject    `json:"responses,omitempty"`
		SecuritySchemes map[string]SecurityScheme    `json:"securitySchemes,omitempty"`
	} `json:"components,omitempty"`
	Security []SecurityRequirementObject `json:"security,omitempty"`
	Tags     []TagObject                 `json:"tags,omitempty"`
}

func (openapi *OpenApi) Create(security string) {
	if openapi.Openapi == "" {
		openapi.Openapi = "3.0.3"
	}

	if openapi.Info == nil {
		openapi.Info = &InfoObject{Title: "rufs-base-es6 openapi genetator", Version: "0.0.0", Description: "CRUD operations", Contact: ContactObject{Name: "API Support", Url: "http://www.example.com/support", Email: "support@example.com"}}
	}

	if openapi.Paths == nil {
		openapi.Paths = map[string]PathItemObject{}
	}

	if openapi.Components.Schemas == nil {
		openapi.Components.Schemas = map[string]*Schema{}
	}

	if openapi.Components.Parameters == nil {
		openapi.Components.Parameters = map[string]*ParameterObject{}
	}

	if openapi.Components.RequestBodies == nil {
		openapi.Components.RequestBodies = map[string]RequestBodyObject{}
	}

	if openapi.Components.Responses == nil {
		openapi.Components.Responses = map[string]ResponseObject{}
	}

	if openapi.Components.SecuritySchemes == nil {
		openapi.Components.SecuritySchemes = map[string]SecurityScheme{
			"jwt":    {Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
			"apiKey": {Type: "apiKey", In: "header", Name: "X-API-KEY"},
			"basic":  {Type: "http", Scheme: "basic"},
		}
	}

	if openapi.Security == nil && len(security) > 0 {
		openapi.Security = []SecurityRequirementObject{{security: []string{}}}
	}
}

func (source *OpenApi) copy(paths []string) *OpenApi {
	dest := &OpenApi{}
	return dest
}

func (openapi *OpenApi) convertStandartToRufs() {
	var convertSchema func(schema *Schema)

	convertSchema = func(schema *Schema) {
		for fieldName, field := range schema.Properties {
			for _, value := range schema.Required {
				if value == fieldName {
					field.Essential = true
					break
				}
			}

			if field.Format == "date-time" || field.Format == "date" {
				field.Type = field.Format
			}

			if field.Type == "object" && field.Properties != nil {
				convertSchema(field)
			} else if field.Type == "array" && field.Items != nil && field.Items.Type == "object" && field.Items.Properties != nil {
				convertSchema(field.Items)
			}
		}
	}

	for _, schema := range openapi.Components.Schemas {
		convertSchema(schema)
	}

	for _, requestBodyObject := range openapi.Components.RequestBodies {
		for _, mediaTypeObject := range requestBodyObject.Content {
			if mediaTypeObject.Schema.Properties != nil {
				convertSchema(mediaTypeObject.Schema)
			}
		}
	}
}

func (openapi *OpenApi) copyValue(field *Schema, value any) (ret any, err error) {
	if value == nil && field.Essential && !field.Nullable {
		if field.Enum != nil && len(field.Enum) == 1 {
			value = field.Enum[0]
		} else if field.Default != "" {
			value = field.Default
		}
	}

	dataType := field.Type

	if field.Format != "" {
		dataType = field.Format
	}

	if dataType == "" || dataType == "string" {
		switch value.(type) {
		case string:
			if len(value.(string)) > field.MaxLength {
				ret = value.(string)[:field.MaxLength]
			} else {
				ret = value
			}
		default:
			ret = value
		}
	} else if dataType == "integer" {
		switch value.(type) {
		case string:
			ret, err = strconv.Atoi(value.(string))
		default:
			ret = value
		}
	} else if dataType == "number" {
		switch value.(type) {
		case string:
			ret, err = strconv.ParseFloat(value.(string), 64)
		default:
			ret = value
		}
	} else if dataType == "boolean" {
		switch value.(type) {
		case bool:
			ret = value.(bool)
		case string:
			ret = (value == "true")
		}
	} else if dataType == "date-time" {
		switch value.(type) {
		case string:
			if value != "" && field.MaxLength > 0 {
				ret = value.(string)[:field.MaxLength]
			} else {
				ret, _ = time.Parse(time.RFC3339, value.(string))
			}
		default:
			ret, _ = time.Parse(time.RFC3339, value.(string))
		}
	} else if dataType == "date" {
		switch value.(type) {
		case string:
			if value != "" && field.MaxLength > 0 {
				ret = value.(string)[:10]
			} else {
				ret, _ = time.Parse(time.RFC3339, value.(string))
			}
		default:
			ret, _ = time.Parse(time.RFC3339, value.(string))
		}
	} else {
		ret = value
	}

	return ret, err
}

func (openapi *OpenApi) getValueFromSchema(schema *Schema, propertyName string, obj map[string]any) any {
	property, ok := schema.Properties[propertyName]
	var ret any

	if ok {
		if value, ok := obj[propertyName]; ok {
			ret = value
		} else if property.InternalName != "" && obj[property.InternalName] != nil {
			ret = obj[property.InternalName]
		} else if property.Nullable {
			if obj[propertyName] == nil {
				return nil
			}

			if property.InternalName != "" && obj[property.InternalName] == nil {
				return nil
			}
		}
	}

	if ret == nil {
		for fieldName, field := range schema.Properties {
			if field.InternalName == propertyName {
				property = field
				ret = obj[fieldName]
				break
			}
		}
	}

	if ret != nil {
		switch ret.(type) {
		case float64:
			if property.Type == "integer" {
				ret = int(ret.(float64))
			}
		}
	}

	return ret
}

func (openapi *OpenApi) copyFields(schema *Schema, dataIn map[string]any, ignorenil bool, ignoreHiden bool, onlyPrimaryKeys bool) (map[string]any, error) {
	ret := map[string]any{}
	var err error

	for fieldName, field := range schema.Properties {
		if ignoreHiden == true && field.Hiden == true {
			continue
		}

		if _, ok := dataIn[fieldName]; !ok && ignorenil {
			continue
		}

		if onlyPrimaryKeys && slices.Index(schema.PrimaryKeys, fieldName) < 0 {
			continue
		}

		value := openapi.getValueFromSchema(schema, fieldName, dataIn)

		if value == nil && field.Nullable {
			ret[fieldName] = nil
		} else if value != nil {
			if ret[fieldName], err = openapi.copyValue(field, value); err != nil {
				return nil, err
			}
		}
	}

	return ret, nil
}

type FillOpenApiOptions struct {
	forceGenerateSchemas   bool
	requestBodyContentType string
	responseContentType    string
	methods                []string
	parameterSchemas       map[string]*Schema
	requestSchemas         map[string]*Schema
	responseSchemas        map[string]*Schema
	disableResponseList    map[string]bool
	schemas                map[string]*Schema
	security               SecurityRequirementObject
}

func (openapi *OpenApi) FillOpenApi(options FillOpenApiOptions) {
	openapi.Create("jwt")
	forceGeneratePath := options.requestSchemas == nil && options.parameterSchemas == nil

	if options.requestBodyContentType == "" {
		options.requestBodyContentType = "application/json"
	}

	if options.responseContentType == "" {
		options.responseContentType = "application/json"
	}

	if len(options.methods) == 0 {
		options.methods = []string{"get", "put", "post", "delete", "patch"}
	}

	if options.requestSchemas["login"] == nil {
		requestSchema := &Schema{}
		json.Unmarshal([]byte(`{"type": "object", "properties": {"user": {type: "string"}, "password": {type: "string"}}, "required": ["user", "password"]}`), requestSchema)
		responseSchema := &Schema{}
		json.Unmarshal([]byte(`{"type": "object", "properties": {"tokenPayload": {type: "string"}}, "required": ["tokenPayload"]}`), responseSchema)
		loginOptions := FillOpenApiOptions{methods: []string{"post"}, requestSchemas: map[string]*Schema{"login": requestSchema}, schemas: map[string]*Schema{"login": responseSchema}}
		openapi.FillOpenApi(loginOptions)
	}

	if len(options.schemas) == 0 {
		options.schemas = openapi.Components.Schemas
	} else {
		for schemaName, schema := range options.schemas {
			openapi.Components.Schemas[schemaName] = schema
		}
	}
	// add components/responses with error schema
	schemaError := &Schema{}
	json.Unmarshal([]byte(`{"type": "object", "properties": {"code": {"type": "integer"}, "description": {"type": "string"}}, "required": ["code", "description"]}`), schemaError)

	openapi.Components.Responses["Error"] = ResponseObject{Description: "Error response", Content: map[string]*MediaTypeObject{"application/json": {Schema: schemaError}}}

	for schemaName, schema := range options.schemas {
		parameterSchema := options.parameterSchemas[schemaName]
		requestSchema := options.requestSchemas[schemaName]
		responseSchema := options.responseSchemas[schemaName]
		disableResponseList := options.disableResponseList[schemaName]

		if !options.forceGenerateSchemas && !forceGeneratePath && requestSchema == nil && parameterSchema == nil {
			continue
		}

		if slices.IndexFunc(openapi.Tags, func(item TagObject) bool { return item.Name == schemaName }) < 0 {
			openapi.Tags = append(openapi.Tags, TagObject{Name: schemaName})
		}

		referenceToSchema := &Schema{Ref: fmt.Sprintf("#/components/schemas/%s", schemaName)}
		// fill components/requestBody with schemas
		openapi.Components.RequestBodies[schemaName] = RequestBodyObject{Required: true, Content: map[string]*MediaTypeObject{}}

		if requestSchema != nil && requestSchema.Type != "" {
			openapi.Components.RequestBodies[schemaName].Content[options.requestBodyContentType] = &MediaTypeObject{Schema: requestSchema}
		} else {
			openapi.Components.RequestBodies[schemaName].Content[options.requestBodyContentType] = &MediaTypeObject{Schema: referenceToSchema}
		}
		// fill components/responses with schemas
		openapi.Components.Responses[schemaName] = ResponseObject{Description: "response", Content: map[string]*MediaTypeObject{"application/json": {Schema: referenceToSchema}}}

		if !disableResponseList {
			openapi.Components.Responses[schemaName+"List"] = ResponseObject{Description: "response list", Content: map[string]*MediaTypeObject{"application/json": {Schema: &Schema{Type: "array", Items: referenceToSchema}}}}
		}

		if requestSchema != nil && requestSchema.Type != "" {
			openapi.Components.RequestBodies[schemaName].Content[options.responseContentType] = &MediaTypeObject{Schema: responseSchema}
		} else {
			openapi.Components.RequestBodies[schemaName].Content[options.responseContentType] = &MediaTypeObject{Schema: referenceToSchema}
		}
		// fill components/parameters with primaryKeys
		if parameterSchema != nil {
			openapi.Components.Parameters[schemaName] = &ParameterObject{Name: "main", In: "query", Required: true, Schema: parameterSchema}
		} else if len(schema.PrimaryKeys) > 0 {
			schemaPrimaryKey := Schema{Type: "object", Required: schema.PrimaryKeys, Properties: map[string]*Schema{}}

			for _, primaryKey := range schema.PrimaryKeys {
				schemaPrimaryKey.Properties[primaryKey] = schema.Properties[primaryKey]
			}

			parameterObject := &ParameterObject{Name: "primaryKey", In: "query", Required: true, Schema: &schemaPrimaryKey}
			openapi.Components.Parameters[schemaName] = parameterObject
		}
		// path
		pathName := fmt.Sprintf("/%s", CamelToUnderscore(schemaName))
		pathItemObject := PathItemObject{}
		openapi.Paths[pathName] = pathItemObject
		responsesRefOk := &ResponseObject{Ref: fmt.Sprintf("#/components/responses/%s", schemaName)}
		responsesRefOkList := &ResponseObject{Ref: fmt.Sprintf("#/components/responses/%sList", schemaName)}
		responsesRefError := &ResponseObject{Ref: `#/components/responses/Error`}
		parametersRef := []ParameterObject{{Ref: fmt.Sprintf(`#/components/parameters/%s`, schemaName)}}
		requestBodyRef := RequestBodyObject{Ref: fmt.Sprintf(`#/components/requestBodies/%s`, schemaName)}

		methods := []string{"get", "put", "post", "delete", "patch"}
		methodsHaveParameters := []bool{true, true, false, true, true}
		methodsHaveRequestBody := []bool{false, true, true, false, true}
		methodsHaveResponseList := []bool{true, false, false, false, false}

		for i, method := range methods {
			if slices.Index(options.methods, method) < 0 {
				continue
			}

			operationObject := &OperationObject{}

			if len(options.methods) > 1 {
				operationObject.OperationId = fmt.Sprintf("zzz_%s_%s", method, schemaName)
			} else {
				operationObject.OperationId = schemaName
			}

			if methodsHaveParameters[i] && openapi.Components.Parameters[schemaName] != nil {
				operationObject.Parameters = parametersRef
			}

			if methodsHaveRequestBody[i] {
				operationObject.RequestBody = &requestBodyRef
			}

			if methodsHaveResponseList[i] && !disableResponseList {
				operationObject.Responses = map[string]*ResponseObject{"200": responsesRefOkList, "default": responsesRefError}
			} else {
				operationObject.Responses = map[string]*ResponseObject{"200": responsesRefOk, "default": responsesRefError}
			}

			operationObject.Tags = []string{schemaName}
			operationObject.Description = fmt.Sprintf(`CRUD %s operation over %s`, method, schemaName)
			operationObject.Security = []SecurityRequirementObject{}

			if options.security != nil {
				operationObject.Security = append(operationObject.Security, options.security)
			}

			if !methodsHaveParameters[i] || operationObject.Parameters != nil {
				pathItemObject[method] = operationObject
			}
		}
	}
}

func OpenApiGetSchemaName(ref string) string {
	ret := ref

	if pos := strings.LastIndex(ret, "/"); pos >= 0 {
		ret = ret[pos+1:]
	}

	if pos := strings.Index(ret, "?"); pos >= 0 {
		ret = ret[:pos]
	}

	return ret
}

func (openapi *OpenApi) getSchemaFromSchemas(ref string) (*Schema, bool) {
	schemaName := OpenApiGetSchemaName(ref)
	schema, ok := openapi.Components.Schemas[schemaName]
	return schema, ok
}

func (openapi *OpenApi) getSchemaFromRequestBodies(schemaName string) (schema *Schema, ok bool) {
	schemaName = OpenApiGetSchemaName(schemaName)
	requestBodyObject, ok := openapi.Components.RequestBodies[schemaName]

	if !ok {
		return nil, ok
	}

	for _, mediaTypeObject := range requestBodyObject.Content {
		if mediaTypeObject.Schema.Properties != nil {
			schema = mediaTypeObject.Schema
			break
		}
	}

	return schema, schema != nil
}

func (openapi *OpenApi) getSchemaFromResponses(schemaName string) (schema *Schema, ok bool) {
	schemaName = OpenApiGetSchemaName(schemaName)
	responseObject, ok := openapi.Components.Responses[schemaName]

	if !ok {
		return nil, ok
	}

	for _, mediaTypeObject := range responseObject.Content {
		if mediaTypeObject.Schema.Ref != "" {
			schema, _ = openapi.getSchemaFromRef(mediaTypeObject.Schema.Ref)
			break
		} else if mediaTypeObject.Schema.Properties != nil || mediaTypeObject.Schema.Items != nil {
			schema = mediaTypeObject.Schema
			break
		}
	}

	return schema, schema != nil
}

func (openapi *OpenApi) getSchemaFromRef(ref string) (schema *Schema, err error) {
	schemaName := OpenApiGetSchemaName(ref)

	if strings.HasPrefix(ref, "#/components/parameters/") {
		if parameterObject, ok := openapi.Components.Parameters[schemaName]; ok {
			schema = parameterObject.Schema
		}
	} else if strings.HasPrefix(ref, "#/components/schemas/") {
		schema = openapi.Components.Schemas[schemaName]
	} else if strings.HasPrefix(ref, "#/components/responses/") {
		if response, ok := openapi.Components.Responses[schemaName]; ok {
			for _, content := range response.Content {
				schema = content.Schema
				break
			}
		}
	}

	if schema == nil {
		err = fmt.Errorf("[OpenApi.getSchemaFromParameters] don't find schema from %s", ref)
	} else if schema.Name == "" {
		schema.Name = schemaName
	}

	return schema, err
}

func (openapi *OpenApi) getPathParams(uri string, params map[string]any) (path string, err error) {
	uriSegments := strings.Split(uri, "/")

	for pattern := range openapi.Paths {
		pathSegments := strings.Split(pattern, "/")

		if len(uriSegments) == len(pathSegments) {
			match := true

			for idx, pathSegment := range pathSegments {
				if strings.HasPrefix(pathSegment, "{") && strings.HasSuffix(pathSegment, "}") {
					name := pathSegment[1 : len(pathSegment)-1]
					params[name] = uriSegments[idx]
				} else if pathSegment != uriSegments[idx] {
					match = false
					break
				}
			}

			if match {
				path = pattern
				break
			}
		}
	}

	return path, err
}

func (openapi *OpenApi) getSchemaFromParameters(path string, method string) (*Schema, error) {
	for pattern, pathItemObject := range openapi.Paths {
		if pattern == path {
			if operationObject, ok := pathItemObject[method]; ok {
				for _, parameterObject := range operationObject.Parameters {
					if parameterObject.Ref != "" {
						return openapi.getSchemaFromRef(parameterObject.Ref)
					} else if parameterObject.Schema != nil {
						if parameterObject.Schema.Ref != "" {
							return openapi.getSchemaFromRef(parameterObject.Schema.Ref)
						} else {
							return parameterObject.Schema, nil
						}
					}
				}
			}
		}
	}

	return nil, fmt.Errorf("[OpenApi.getSchemaFromParameters] don't find schema parameter from %s", path)
}

func (openapi *OpenApi) getSchema(path string, method string, _type string) (schema *Schema, err error) {
	getSchemaFromContent := func(content map[string]*MediaTypeObject) (schema *Schema, err error) {
		for _, mediaTypeObject := range content {
			if mediaTypeObject.Schema.Ref != "" {
				schema, err = openapi.getSchemaFromRef(mediaTypeObject.Schema.Ref)
			} else {
				schema = mediaTypeObject.Schema
			}
		}

		return schema, err
	}

	if pathItemObject, ok := openapi.Paths[path]; ok {
		method = strings.ToLower(method)

		if operationObject, ok := pathItemObject[method]; ok {
			if _type == "responseObject" {
				if responseObject, ok := operationObject.Responses["200"]; ok {
					if responseObject.Ref != "" {
						if schema, ok := openapi.getSchemaFromResponses(responseObject.Ref); ok {
							return schema, nil
						}
					}

					return getSchemaFromContent(responseObject.Content)
				}
			}
		} else {
			err = fmt.Errorf("[OpenApi.getResponseSchema] missing OperationObject %s.%s", path, method)
		}
	} else {
		err = fmt.Errorf("[OpenApi.getResponseSchema] missing PathItemObject %s", path)
	}

	return schema, err
}

func (openapi *OpenApi) getSchemaName(path string, method string) (ret string, err error) {
	if pathItemObject, ok := openapi.Paths[path]; ok {
		method = strings.ToLower(method)

		if operationObject, ok := pathItemObject[method]; ok {
			if method == "post" {
				ret = OpenApiGetSchemaName(operationObject.RequestBody.Ref)
			} else {
				if responseObject, ok := operationObject.Responses["200"]; ok {
					schema, err := openapi.getSchemaFromRef(responseObject.Ref)

					if err == nil && schema.Type == "array" && schema.Items != nil && schema.Items.Ref != "" {
						ret = OpenApiGetSchemaName(schema.Items.Ref)
					} else {
						ret = OpenApiGetSchemaName(responseObject.Ref)
					}
				}
			}
		} else {
			err = fmt.Errorf("[OpenApi.getSchemaName] missing OperationObject %s.%s", path, method)
		}
	} else {
		err = fmt.Errorf("[OpenApi.getSchemaName] missing PathItemObject %s", path)
	}

	return ret, err
}

func (openapi *OpenApi) getPropertyFromSchema(schema *Schema, propertyName string) (ret *Schema, ok bool) {
	if value, ok := schema.Properties[propertyName]; ok {
		return value, ok
	}

	for _, field := range schema.Properties {
		if field.InternalName == propertyName {
			ret = field
			break
		}
	}

	return ret, ret != nil
}

func (openapi *OpenApi) getPropertyFromSchemas(schemaName string, propertyName string) (field *Schema, ok bool) {
	schema, ok := openapi.getSchemaFromSchemas(schemaName)

	if ok {
		field, ok = openapi.getPropertyFromSchema(schema, propertyName)
	}

	return field, ok
}

func (openapi *OpenApi) getPropertyFromRequestBodies(schemaName string, propertyName string) (field *Schema, ok bool) {
	schema, ok := openapi.getSchemaFromRequestBodies(schemaName)

	if ok {
		field, ok = openapi.getPropertyFromSchema(schema, propertyName)
	}

	return field, ok
}

func (openapi *OpenApi) getProperty(schemaName string, propertyName string) (*Schema, bool) {
	schemaName = OpenApiGetSchemaName(schemaName)
	field, ok := openapi.getPropertyFromSchemas(schemaName, propertyName)

	if !ok {
		field, ok = openapi.getPropertyFromRequestBodies(schemaName, propertyName)
	}

	return field, ok
}

func (openapi *OpenApi) getPropertiesWithRef(schemaName string, ref string) (list []map[string]any, err error) {
	schemaName = OpenApiGetSchemaName(schemaName)

	processSchema := func(schema *Schema) {
		if schema == nil || schema.Properties == nil {
			return
		}

		for fieldName, field := range schema.Properties {
			if field.Ref != "" {
				if field.Ref == ref {
					found := false

					for _, item := range list {
						if item["fieldName"] == fieldName {
							found = true
							break
						}
					}

					if !found {
						list = append(list, map[string]any{"fieldName": fieldName, "field": field})
					}
				}
			}
		}
	}

	schema, ok := openapi.getSchemaFromSchemas(schemaName)

	if ok {
		processSchema(schema)
	}

	schema, ok = openapi.getSchemaFromRequestBodies(schemaName)

	if ok {
		processSchema(schema)
	}

	return list, err
}

type ForeignKeyDescription struct {
	TableRef    string
	FieldsRef   map[string]any
	IsUniqueKey bool
}

// (service, (service.field|foreignTableName)
func (openapi *OpenApi) getForeignKeyDescription(schema string, fieldName string) (*ForeignKeyDescription, error) {
	field, ok := openapi.getProperty(schema, fieldName)

	if !ok {
		return nil, fmt.Errorf("[OpenApi.getForeignKeyDescription] : Missing property %s from schema %s", fieldName, schema)
	}

	if field.Ref == "" {
		return nil, nil
	}

	serviceRef, ok := openapi.getSchemaFromSchemas(field.Ref)

	if !ok {
		return nil, fmt.Errorf("[OpenApi.getForeignKeyDescription] : Missing schema %s", field.Ref)
	}

	fieldsRef := map[string]any{}

	for _, primaryKey := range serviceRef.PrimaryKeys {
		fieldsRef[primaryKey] = nil
	}

	if len(fieldsRef) == 1 {
		for primaryKey := range fieldsRef {
			fieldsRef[primaryKey] = fieldName
		}
	} else if len(fieldsRef) > 1 {
		for fieldRef := range fieldsRef {
			if _, ok := openapi.getProperty(field.Ref, fieldRef); fieldsRef[fieldRef] == nil && ok {
				fieldsRef[fieldRef] = fieldRef
			}
		}

		for fieldRef := range fieldsRef {
			if fieldsRef[fieldRef] == "id" {
				fieldsRef[fieldRef] = fieldName
			}
		}
	}

	for fieldRef, value := range fieldsRef {
		if value == nil {
			return nil, fmt.Errorf("[OpenApi.getForeignKeyDescription(%s, %s)] : don't pair with key %s : %s", schema, fieldName, fieldRef, fieldsRef)
		}
	}

	ret := ForeignKeyDescription{TableRef: field.Ref, FieldsRef: fieldsRef, IsUniqueKey: true}
	return &ret, nil
}

// (service, (service.field|foreignTableName), service.obj) => [{name: constraintName, table: foreignTableName, foreignKey: {}}]
type PrimaryKeyForeign struct {
	Table       string
	PrimaryKey  map[string]any
	Valid       bool
	IsUniqueKey bool
}

func (openapi *OpenApi) getPrimaryKeyForeign(schemaName string, fieldName string, obj map[string]any) (ret *PrimaryKeyForeign, err error) {
	process := func(schema *Schema, fieldName string, obj map[string]any) (*PrimaryKeyForeign, error) {
		if schema == nil {
			return nil, nil
		}

		if schema.Properties == nil {
			return nil, nil
		}

		foreignKeyDescription, err := openapi.getForeignKeyDescription(schemaName, fieldName)

		if err != nil || foreignKeyDescription == nil {
			return nil, err
		}

		key := map[string]any{}
		ret := PrimaryKeyForeign{Table: foreignKeyDescription.TableRef, PrimaryKey: key, Valid: false, IsUniqueKey: foreignKeyDescription.IsUniqueKey}

		if obj == nil {
			return &ret, nil
		}

		valid := true

		for fieldRef, fieldNameMap := range foreignKeyDescription.FieldsRef {
			switch fieldNameMap.(type) {
			case string:
				var value any

				if strings.HasPrefix(fieldNameMap.(string), "*") {
					value = fieldNameMap.(string)[1:]
				} else {
					value = openapi.getValueFromSchema(schema, fieldNameMap.(string), obj)
				}

				key[fieldRef] = value

				if value == "" {
					valid = false
				}
			default:
				valid = false
			}
		}

		ret.Valid = valid
		return &ret, nil
	}

	schemaName = OpenApiGetSchemaName(schemaName)

	if schema, ok := openapi.getSchemaFromRequestBodies(schemaName); ok {
		ret, err = process(schema, fieldName, obj)
	}

	if schema, ok := openapi.getSchemaFromSchemas(schemaName); ok {
		ret, err = process(schema, fieldName, obj)
	}

	return ret, err
}
