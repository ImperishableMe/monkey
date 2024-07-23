package evaluator

import "github.com/ImperishableMe/Moneky/object"

var builtins = map[string]*object.Builtin{
	"len": {
		Fn: func(args ...object.Object) object.Object {
			if len(args) != 1 {
				return newError("wrong number of arguments. got=%d, want=1", len(args))
			}
			if str, ok := args[0].(*object.String); ok {
				return &object.Integer{Value: int64(len(str.Value))}
			}
			return newError("argument to `len` not supported, got %s", args[0].Type())
		},
	},
}
