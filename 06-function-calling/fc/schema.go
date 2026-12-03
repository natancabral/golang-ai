// Package fc mostra Function Calling (tool use): o LLM decide QUAL função do
// sistema chamar e devolve os parâmetros em JSON; o sistema valida esses
// argumentos contra um JSON Schema, executa e devolve o resultado ao modelo.
package fc

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

// Validate checa args contra um subconjunto de JSON Schema: type, required,
// enum, pattern, minimum, maximum, minLength, additionalProperties=false.
// Também converte números inteiros/strings numéricas quando seguro.
func Validate(args map[string]any, schema map[string]any) []string {
	var errs []string
	props, _ := schema["properties"].(map[string]any)
	for _, r := range toStrings(schema["required"]) {
		if v, ok := args[r]; !ok || v == nil || v == "" {
			errs = append(errs, fmt.Sprintf("%s: obrigatório", r))
		}
	}
	if schema["additionalProperties"] == false {
		for k := range args {
			if _, ok := props[k]; !ok {
				errs = append(errs, fmt.Sprintf("%s: propriedade não permitida", k))
			}
		}
	}
	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, ok := args[k]
		if !ok || v == nil {
			continue
		}
		p, _ := props[k].(map[string]any)
		v, err := coerce(v, fmt.Sprint(p["type"]))
		if err != "" {
			errs = append(errs, k+": "+err)
			continue
		}
		args[k] = v
		if enum := toStrings(p["enum"]); len(enum) > 0 && !contains(enum, fmt.Sprint(v)) {
			errs = append(errs, fmt.Sprintf("%s: %q não está em %v", k, v, enum))
		}
		if s, ok := v.(string); ok {
			if pat, _ := p["pattern"].(string); pat != "" && !regexp.MustCompile(pat).MatchString(s) {
				errs = append(errs, fmt.Sprintf("%s: %q não casa com %s", k, s, pat))
			}
			if ml, ok := num(p["minLength"]); ok && float64(len([]rune(s))) < ml {
				errs = append(errs, fmt.Sprintf("%s: mínimo de %v caracteres", k, ml))
			}
		}
		if f, ok := v.(float64); ok {
			if mn, ok := num(p["minimum"]); ok && f < mn {
				errs = append(errs, fmt.Sprintf("%s: %v < mínimo %v", k, f, mn))
			}
			if mx, ok := num(p["maximum"]); ok && f > mx {
				errs = append(errs, fmt.Sprintf("%s: %v > máximo %v", k, f, mx))
			}
		}
	}
	return errs
}

// coerce ajusta tipos que modelos costumam errar ("2.5" em vez de 2.5).
func coerce(v any, typ string) (any, string) {
	switch typ {
	case "string":
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s), ""
		}
		if f, ok := v.(float64); ok {
			return fmt.Sprint(f), ""
		}
		return v, "deveria ser string"
	case "number", "integer":
		var f float64
		switch x := v.(type) {
		case float64:
			f = x
		case int:
			f = float64(x)
		case string:
			if _, err := fmt.Sscanf(strings.ReplaceAll(strings.TrimSpace(x), ",", "."), "%g", &f); err != nil {
				return v, "deveria ser número"
			}
		default:
			return v, "deveria ser número"
		}
		if typ == "integer" && f != math.Trunc(f) {
			return v, "deveria ser inteiro"
		}
		return f, ""
	case "boolean":
		if b, ok := v.(bool); ok {
			return b, ""
		}
		if s, ok := v.(string); ok && (s == "true" || s == "false") {
			return s == "true", ""
		}
		return v, "deveria ser booleano"
	}
	return v, ""
}

func num(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	}
	return 0, false
}

func toStrings(v any) []string {
	switch x := v.(type) {
	case []string:
		return x
	case []any:
		out := make([]string, len(x))
		for i, e := range x {
			out[i] = fmt.Sprint(e)
		}
		return out
	}
	return nil
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
