package plugin

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/d5/tengo/v2"
)

func utilModule() map[string]tengo.Object {
	return map[string]tengo.Object{
		"slugify": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 1 {
				return nil, tengo.ErrInvalidArgumentType{Name: "input", Expected: "string", Found: "none"}
			}
			s, ok := args[0].(*tengo.String)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "input", Expected: "string", Found: args[0].TypeName()}
			}
			return &tengo.String{Value: slugify(s.Value)}, nil
		}},
		"truncate": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 2 {
				return nil, tengo.ErrInvalidArgumentType{Name: "args", Expected: "string, max_len", Found: fmt.Sprintf("%d args", len(args))}
			}
			s, ok := args[0].(*tengo.String)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "input", Expected: "string", Found: args[0].TypeName()}
			}
			n, ok := args[1].(*tengo.Int)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "max_len", Expected: "int", Found: args[1].TypeName()}
			}
			maxLen := int(n.Value)
			if maxLen <= 0 {
				maxLen = 100
			}
			text := s.Value
			if len([]rune(text)) > maxLen {
				text = string([]rune(text)[:maxLen]) + "..."
			}
			return &tengo.String{Value: text}, nil
		}},
		"json_encode": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 1 {
				return nil, tengo.ErrInvalidArgumentType{Name: "value", Expected: "any", Found: "none"}
			}
			v := tengo.ToInterface(args[0])
			b, err := json.Marshal(v)
			if err != nil {
				return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
			}
			return &tengo.String{Value: string(b)}, nil
		}},
		"json_decode": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 1 {
				return nil, tengo.ErrInvalidArgumentType{Name: "input", Expected: "string", Found: "none"}
			}
			s, ok := args[0].(*tengo.String)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "input", Expected: "string", Found: args[0].TypeName()}
			}
			var v interface{}
			if err := json.Unmarshal([]byte(s.Value), &v); err != nil {
				return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
			}
			obj, err := tengo.FromInterface(v)
			if err != nil {
				return nil, err
			}
			return obj, nil
		}},
	}
}

func slugify(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	prevDash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			prevDash = false
		} else if r == '-' || r == '_' || r == ' ' {
			if !prevDash {
				b.WriteRune('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
