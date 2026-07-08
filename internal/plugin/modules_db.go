package plugin

import (
	"fmt"
	"os"

	"github.com/d5/tengo/v2"
	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
)

func dbModule(db *database.DB, cfg *config.Config) map[string]tengo.Object {
	return map[string]tengo.Object{
		"query": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 1 {
				return nil, tengo.ErrInvalidArgumentType{Name: "sql", Expected: "string", Found: "none"}
			}
			sqlStr, ok := args[0].(*tengo.String)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "sql", Expected: "string", Found: args[0].TypeName()}
			}

			var params []interface{}
			if len(args) > 1 {
				switch arr := args[1].(type) {
				case *tengo.Array:
					for _, el := range arr.Value {
						params = append(params, tengo.ToInterface(el))
					}
				case *tengo.ImmutableArray:
					for _, el := range arr.Value {
						params = append(params, tengo.ToInterface(el))
					}
				}
			}

			rows, err := db.QueryQ(sqlStr.Value, params...)
			if err != nil {
				return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
			}
			defer rows.Close()

			cols, err := rows.Columns()
			if err != nil {
				return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
			}

			var result []interface{}
			for rows.Next() {
				vals := make([]interface{}, len(cols))
				valPtrs := make([]interface{}, len(cols))
				for i := range vals {
					valPtrs[i] = &vals[i]
				}
				if err := rows.Scan(valPtrs...); err != nil {
					fx.Flogln(os.Stderr, "plugin db scan error: {}", err)
					continue
				}

				row := make(map[string]interface{})
				for i, col := range cols {
					val := vals[i]
					if b, ok := val.([]byte); ok {
						row[col] = string(b)
					} else {
						row[col] = val
					}
				}
				result = append(result, row)
			}

			obj, err := tengo.FromInterface(result)
			if err != nil {
				return nil, err
			}
			return obj, nil
		}},
		"insert": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 2 {
				return nil, tengo.ErrInvalidArgumentType{Name: "args", Expected: "table_name, data", Found: fmt.Sprintf("%d args", len(args))}
			}
			tableName, ok := args[0].(*tengo.String)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "table_name", Expected: "string", Found: args[0].TypeName()}
			}
			data, ok := args[1].(*tengo.Map)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "data", Expected: "map", Found: args[1].TypeName()}
			}

			if len(data.Value) == 0 {
				return &tengo.Error{Value: &tengo.String{Value: "no data to insert"}}, nil
			}

			cols := make([]string, 0, len(data.Value))
			vals := make([]interface{}, 0, len(data.Value))
			for k, v := range data.Value {
				cols = append(cols, k)
				vals = append(vals, tengo.ToInterface(v))
			}

			placeholders := make([]string, len(cols))
			for i := range placeholders {
				placeholders[i] = "?"
			}

			colStr := commaJoin(cols)
			phStr := commaJoin(placeholders)
			sqlStr := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tableName.Value, colStr, phStr)

			var id int64
			if db.Driver == "postgres" {
				insertSQL := sqlStr + " RETURNING id"
				err := db.QueryRowQ(insertSQL, vals...).Scan(&id)
				if err != nil {
					return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
				}
			} else {
				res, err := db.ExecQ(sqlStr, vals...)
				if err != nil {
					return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
				}
				id, err = res.LastInsertId()
				if err != nil {
					return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
				}
			}
			return &tengo.Int{Value: id}, nil
		}},
	}
}

func schemaModule(db *database.DB) map[string]tengo.Object {
	return map[string]tengo.Object{
		"create_table": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 2 {
				return nil, tengo.ErrInvalidArgumentType{Name: "args", Expected: "table_name, columns", Found: fmt.Sprintf("%d args", len(args))}
			}
			tableName, ok := args[0].(*tengo.String)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "table_name", Expected: "string", Found: args[0].TypeName()}
			}

			var cols []string
			if arr, ok := args[1].(*tengo.Array); ok {
				for _, el := range arr.Value {
					if m, ok := el.(*tengo.Map); ok {
						name := ""
						typ := "text"
						if n, ok := m.Value["name"]; ok {
							name = n.String()
						}
						if t, ok := m.Value["type"]; ok {
							typ = t.String()
						}
						if name != "" {
							cols = append(cols, name+" "+typ)
						}
					}
				}
			}

			if len(cols) == 0 {
				return &tengo.Error{Value: &tengo.String{Value: "no columns defined"}}, nil
			}

			sqlStr := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)",
				tableName.Value, commaJoin(cols))
			if _, err := db.ExecQ(sqlStr); err != nil {
				return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
			}
			return tengo.TrueValue, nil
		}},
		"drop_table": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 1 {
				return nil, tengo.ErrInvalidArgumentType{Name: "table_name", Expected: "string", Found: "none"}
			}
			tableName, ok := args[0].(*tengo.String)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "table_name", Expected: "string", Found: args[0].TypeName()}
			}
			if _, err := db.ExecQ("DROP TABLE IF EXISTS " + tableName.Value); err != nil {
				return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
			}
			return tengo.TrueValue, nil
		}},
		"exec": &tengo.BuiltinFunction{Value: func(args ...tengo.Object) (tengo.Object, error) {
			if len(args) < 1 {
				return nil, tengo.ErrInvalidArgumentType{Name: "sql", Expected: "string", Found: "none"}
			}
			sqlStr, ok := args[0].(*tengo.String)
			if !ok {
				return nil, tengo.ErrInvalidArgumentType{Name: "sql", Expected: "string", Found: args[0].TypeName()}
			}
			result, err := db.ExecQ(sqlStr.Value)
			if err != nil {
				return &tengo.Error{Value: &tengo.String{Value: err.Error()}}, nil
			}
			affected, _ := result.RowsAffected()
			return &tengo.Int{Value: affected}, nil
		}},
	}
}

func commaJoin(items []string) string {
	b := make([]byte, 0, len(items)*20)
	for i, s := range items {
		if i > 0 {
			b = append(b, ',', ' ')
		}
		b = append(b, s...)
	}
	return string(b)
}
