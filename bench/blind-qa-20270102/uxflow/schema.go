package main

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// validate checks v against the part of JSON Schema that flow.schema.json uses. A keyword it does not know is an
// error, so the schema can never promise more than is checked.
func validate(root, schema map[string]any, v any, at string) (bad []string) {
	fail := func(format string, a ...any) { bad = append(bad, at+": "+fmt.Sprintf(format, a...)) }
	if ref, ok := schema["$ref"].(string); ok {
		name := strings.TrimPrefix(ref, "#/$defs/")
		defs, _ := root["$defs"].(map[string]any)
		target, ok := defs[name].(map[string]any)
		if !ok {
			return []string{at + ": the schema has no " + ref}
		}
		return validate(root, target, v, at)
	}
	for key := range schema {
		if !slices.Contains([]string{"$schema", "$id", "$defs", "type", "enum", "required", "properties", "additionalProperties", "items", "minItems", "minLength", "pattern"}, key) {
			fail("the schema uses %q, which this validator does not check", key)
		}
	}
	if enum, ok := schema["enum"].([]any); ok && !slices.Contains(enum, v) {
		fail("%v is not one of %v", v, enum)
	}
	switch schema["type"] {
	case "object":
		object, ok := v.(map[string]any)
		if !ok {
			fail("is not an object")
			return bad
		}
		properties, _ := schema["properties"].(map[string]any)
		required, _ := schema["required"].([]any)
		for _, name := range required {
			if _, ok := object[name.(string)]; !ok {
				fail("%s is missing", name)
			}
		}
		names := make([]string, 0, len(object))
		for name := range object {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			if p, ok := properties[name].(map[string]any); ok {
				bad = append(bad, validate(root, p, object[name], at+"."+name)...)
			} else if schema["additionalProperties"] == false {
				fail("%s is not a known field", name)
			}
		}
	case "array":
		list, ok := v.([]any)
		if !ok {
			fail("is not a list")
			return bad
		}
		if least, ok := schema["minItems"].(float64); ok && len(list) < int(least) {
			fail("needs at least %v entries", least)
		}
		items, _ := schema["items"].(map[string]any)
		for i, item := range list {
			bad = append(bad, validate(root, items, item, fmt.Sprintf("%s[%d]", at, i))...)
		}
	case "string":
		text, ok := v.(string)
		if !ok {
			fail("is not text")
			return bad
		}
		if least, ok := schema["minLength"].(float64); ok && utf8.RuneCountInString(text) < int(least) {
			fail("is too short")
		}
		if p, ok := schema["pattern"].(string); ok && !regexp.MustCompile(p).MatchString(text) {
			fail("%q does not match %s", text, p)
		}
	case "integer":
		if n, ok := v.(float64); !ok || n != math.Trunc(n) {
			fail("is not a whole number")
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			fail("is not true or false")
		}
	case nil:
	default:
		fail("the schema's type %v is not checked by this validator", schema["type"])
	}
	return bad
}
