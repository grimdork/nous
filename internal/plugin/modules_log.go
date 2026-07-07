package plugin

import (
	"os"

	"github.com/d5/tengo/v2"
	"github.com/grimdork/climate/fx"
)

func logModule() map[string]tengo.Object {
	return map[string]tengo.Object{
		"info": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			msg := joinArgs(args)
			fx.Flogln(os.Stderr, "plugin: {}", msg)
			return tengo.UndefinedValue, nil
		}},
		"warn": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			msg := joinArgs(args)
			fx.Flogln(os.Stderr, "plugin WARN: {}", msg)
			return tengo.UndefinedValue, nil
		}},
		"error_log": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			msg := joinArgs(args)
			fx.Flogln(os.Stderr, "plugin ERROR: {}", msg)
			return tengo.UndefinedValue, nil
		}},
	}
}

func joinArgs(args []tengo.Object) string {
	if len(args) == 0 {
		return ""
	}
	b := make([]byte, 0, 256)
	for i, a := range args {
		if i > 0 {
			b = append(b, ' ')
		}
		b = append(b, a.String()...)
	}
	return string(b)
}
