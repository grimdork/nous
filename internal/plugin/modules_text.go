package plugin

import (
	"strings"

	"github.com/d5/tengo/v2"
)

func textModule() map[string]tengo.Object {
	return map[string]tengo.Object{
		"replace": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 3 {
				return nil, tengo.ErrInvalidArgumentType{Name: "args", Expected: "s, old, new [, n]"}
			}
			s := toString(tengo.ToInterface(args[0]))
			old := toString(tengo.ToInterface(args[1]))
			newStr := toString(tengo.ToInterface(args[2]))
			n := -1
			if len(args) > 3 {
				n = toInt(tengo.ToInterface(args[3]))
			}
			if n >= 0 {
				return &tengo.String{Value: strings.Replace(s, old, newStr, n)}, nil
			}
			return &tengo.String{Value: strings.ReplaceAll(s, old, newStr)}, nil
		}},
		"contains": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 2 {
				return nil, tengo.ErrInvalidArgumentType{}
			}
			s := toString(tengo.ToInterface(args[0]))
			sub := toString(tengo.ToInterface(args[1]))
			if strings.Contains(s, sub) {
				return tengo.TrueValue, nil
			}
			return tengo.FalseValue, nil
		}},
		"has_prefix": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 2 {
				return nil, tengo.ErrInvalidArgumentType{}
			}
			s := toString(tengo.ToInterface(args[0]))
			pref := toString(tengo.ToInterface(args[1]))
			if strings.HasPrefix(s, pref) {
				return tengo.TrueValue, nil
			}
			return tengo.FalseValue, nil
		}},
		"has_suffix": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 2 {
				return nil, tengo.ErrInvalidArgumentType{}
			}
			s := toString(tengo.ToInterface(args[0]))
			suf := toString(tengo.ToInterface(args[1]))
			if strings.HasSuffix(s, suf) {
				return tengo.TrueValue, nil
			}
			return tengo.FalseValue, nil
		}},
		"trim": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 1 {
				return nil, tengo.ErrInvalidArgumentType{}
			}
			s := toString(tengo.ToInterface(args[0]))
			return &tengo.String{Value: strings.TrimSpace(s)}, nil
		}},
		"lower": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 1 {
				return nil, tengo.ErrInvalidArgumentType{}
			}
			s := toString(tengo.ToInterface(args[0]))
			return &tengo.String{Value: strings.ToLower(s)}, nil
		}},
		"upper": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 1 {
				return nil, tengo.ErrInvalidArgumentType{}
			}
			s := toString(tengo.ToInterface(args[0]))
			return &tengo.String{Value: strings.ToUpper(s)}, nil
		}},
		"split": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 2 {
				return nil, tengo.ErrInvalidArgumentType{}
			}
			s := toString(tengo.ToInterface(args[0]))
			sep := toString(tengo.ToInterface(args[1]))
			parts := strings.Split(s, sep)
			objs := make([]tengo.Object, len(parts))
			for i, p := range parts {
				objs[i] = &tengo.String{Value: p}
			}
			return &tengo.Array{Value: objs}, nil
		}},
		"join": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 2 {
				return nil, tengo.ErrInvalidArgumentType{}
			}
			last := args[len(args)-1]
			sep := toString(tengo.ToInterface(last))
			parts := make([]string, len(args)-1)
			for i := 0; i < len(args)-1; i++ {
				parts[i] = toString(tengo.ToInterface(args[i]))
			}
			return &tengo.String{Value: strings.Join(parts, sep)}, nil
		}},
	}
}
