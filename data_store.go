package main

import (
	"fmt"
	"reflect"
	"strings"
)

type DataStore struct {
	name   string
	schema *Schema
}

type DataStoreManager struct {
	openapi *OpenApi
}

func (dsm *DataStoreManager) setSchemas(list []*Schema, openapi *OpenApi) {
	removeBrokenRefs := func(schema *Schema, openapi *OpenApi) {
		for _, field := range schema.Properties {
			if field.Ref != "" {
				ref := OpenApiGetSchemaName(field.Ref)

				if _, ok := openapi.Components.Schemas[ref]; !ok {
					field.Ref = ""
				}
			}
		}
	}

	dsm.openapi = openapi

	if openapi == nil {
		return
	}

	for _, schema := range openapi.Components.Schemas {
		removeBrokenRefs(schema, openapi)
	}

	for _, requestBody := range openapi.Components.RequestBodies {
		for _, mediaTypeObject := range requestBody.Content {
			if mediaTypeObject.Schema.Properties != nil {
				removeBrokenRefs(mediaTypeObject.Schema, openapi)
			}
		}
	}
}

func DataStoreManagerNew(list []*Schema, openapi *OpenApi) *DataStoreManager {
	dsm := &DataStoreManager{}
	dsm.setSchemas(list, openapi)
	return dsm
}

type Filter struct {
}

func FilterCheckMatchExact(item any, obj map[string]any) (bool, error) {
	if obj == nil {
		return item == nil, nil
	}

	match := true

	for fieldName, expected := range obj {
		valueOf := reflect.ValueOf(item)
		indirect := reflect.Indirect(valueOf)

		if !indirect.IsValid() || !indirect.CanInterface() {
			return false, fmt.Errorf("[FilterCheckMatchExact] broken reflection indirect of field %s", fieldName)
		}

		f := indirect.FieldByName(strings.Title(fieldName))

		if !f.IsValid() {
			return false, fmt.Errorf("[FilterCheckMatchExact] broken reflection of field %s", fieldName)
		}

		if !f.CanInterface() {
			return false, fmt.Errorf("[FilterCheckMatchExact] broken reflection of field %s", fieldName)
		}

		value := f.Interface()

		if expected == nil && value == nil {
			continue
		}

		if expected == nil || value == nil {
			match = false
			break
		}

		switch expected.(type) {
		case string:
			expected = strings.TrimRight(expected.(string), " ")
		}

		switch value.(type) {
		case string:
			value = strings.TrimRight(value.(string), " ")
		}

		if value != expected {
			match = false
			break
		}
	}

	return match, nil
}

func FilterFind(listIn []map[string]any, filter map[string]any) ([]map[string]any, error) {
	if filter == nil {
		return listIn, nil
	}

	if len(filter) == 0 {
		return listIn, nil
	}

	var listOut []map[string]any

	for _, item := range listIn {
		if isMatch, err := FilterCheckMatchExact(item, filter); err != nil {
			return nil, err
		} else if isMatch {
			listOut = append(listOut, item)
		}
	}

	return listOut, nil
}

func FilterFindIndex(list []map[string]any, obj map[string]any) (int, error) {
	idx := -1

	for i, item := range list {
		if match, err := FilterCheckMatchExact(item, obj); err != nil {
			return -1, err
		} else if match {
			idx = i
			break
		}
	}

	return idx, nil
}

func FilterFindOne(list []map[string]any, obj map[string]any) (ret map[string]any, err error) {
	idx, err := FilterFindIndex(list, obj)

	if err != nil || idx < 0 {
		return nil, err
	}

	return list[idx], nil
}
