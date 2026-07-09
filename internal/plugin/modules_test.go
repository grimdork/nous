package plugin

import (
	"testing"

	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
)

// ---------------------------------------------------------------------------
// Text module
// ---------------------------------------------------------------------------

func TestModuleText(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)

	err := e.RegisterPlugin("text-test", []byte(`
text := import("text")
result := {}
if action == "invoke" {
	if args.op == "replace" {
		result = {v: text.replace(args.s, args.old, args.new)}
	}
	if args.op == "contains" {
		result = {v: text.contains(args.s, args.sub)}
	}
	if args.op == "split" {
		result = {v: text.split(args.s, args.sep)}
	}
	if args.op == "lower" {
		result = {v: text.lower(args.s)}
	}
	if args.op == "trim" {
		result = {v: text.trim(args.s)}
	}
}
`))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("replace", func(t *testing.T) {
		r, err := e.Invoke("text-test", map[string]interface{}{
			"op": "replace", "s": "hello world", "old": "world", "new": "there",
		})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		if m["v"] != "hello there" {
			t.Fatalf("expected 'hello there', got %v", m["v"])
		}
	})

	t.Run("contains", func(t *testing.T) {
		r, err := e.Invoke("text-test", map[string]interface{}{
			"op": "contains", "s": "hello world", "sub": "world",
		})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		// Tengo bool comes through as bool
		if v, ok := m["v"].(bool); !ok || !v {
			t.Fatalf("expected true, got %v", m["v"])
		}
	})

	t.Run("split", func(t *testing.T) {
		r, err := e.Invoke("text-test", map[string]interface{}{
			"op": "split", "s": "a,b,c", "sep": ",",
		})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		arr, ok := m["v"].([]interface{})
		if !ok || len(arr) != 3 {
			t.Fatalf("expected []interface{}{a,b,c}, got %T %v", m["v"], m["v"])
		}
	})

	t.Run("lower", func(t *testing.T) {
		r, err := e.Invoke("text-test", map[string]interface{}{
			"op": "lower", "s": "HELLO",
		})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		if m["v"] != "hello" {
			t.Fatalf("expected 'hello', got %v", m["v"])
		}
	})
}

// ---------------------------------------------------------------------------
// Util module
// ---------------------------------------------------------------------------

func TestModuleUtil(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)

	err := e.RegisterPlugin("util-test", []byte(`
util := import("util")
result := {}
if action == "invoke" {
	if args.op == "slugify" {
		result = {v: util.slugify(args.s)}
	}
	if args.op == "truncate" {
		result = {v: util.truncate(args.s, args.n)}
	}
	if args.op == "json_encode" {
		result = {v: util.json_encode(args.val)}
	}
	if args.op == "json_decode" {
		result = {v: util.json_decode(args.s)}
	}
}
`))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("slugify", func(t *testing.T) {
		r, err := e.Invoke("util-test", map[string]interface{}{
			"op": "slugify", "s": "Hello World!",
		})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		if m["v"] != "hello-world" {
			t.Fatalf("expected 'hello-world', got %v", m["v"])
		}
	})

	t.Run("truncate", func(t *testing.T) {
		r, err := e.Invoke("util-test", map[string]interface{}{
			"op": "truncate", "s": "Hello World", "n": 5,
		})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		if m["v"] != "Hello..." {
			t.Fatalf("expected 'Hello...', got %v", m["v"])
		}
	})

	t.Run("truncate short", func(t *testing.T) {
		r, err := e.Invoke("util-test", map[string]interface{}{
			"op": "truncate", "s": "Hi", "n": 100,
		})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		if m["v"] != "Hi" {
			t.Fatalf("expected 'Hi', got %v", m["v"])
		}
	})

	t.Run("json_encode", func(t *testing.T) {
		r, err := e.Invoke("util-test", map[string]interface{}{
			"op": "json_encode", "val": map[string]interface{}{"foo": "bar"},
		})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		if m["v"] != `{"foo":"bar"}` {
			t.Fatalf("expected json, got %v", m["v"])
		}
	})

	t.Run("json_decode", func(t *testing.T) {
		r, err := e.Invoke("util-test", map[string]interface{}{
			"op": "json_decode", "s": `{"x":1,"y":"z"}`,
		})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		dec, ok := m["v"].(map[string]interface{})
		if !ok {
			t.Fatalf("expected map, got %T", m["v"])
		}
		if dec["x"] != float64(1) {
			t.Fatalf("expected x=1, got %v", dec["x"])
		}
		if dec["y"] != "z" {
			t.Fatalf("expected y=z, got %v", dec["y"])
		}
	})
}

// ---------------------------------------------------------------------------
// Schema + DB modules (need a real database)
// ---------------------------------------------------------------------------

func TestModuleSchema(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	e, err := NewEngine(&config.Config{DataDir: t.TempDir()}, db)
	if err != nil {
		t.Fatal(err)
	}

	err = e.RegisterPlugin("schema-test", []byte(`
schema := import("schema")
db_mod := import("db")
result := {}
if action == "register" {
	schema.create_table("data", [
		{name: "id", type: "integer primary key"},
		{name: "key", type: "text unique"},
		{name: "value", type: "text"}
	])
	schema.exec("INSERT OR IGNORE INTO plugin_schema_test_data (key, value) VALUES ('hello', 'world')")
}
if action == "invoke" && args.op == "count" {
	rows := db_mod.query("SELECT COUNT(*) AS n FROM plugin_schema_test_data")
	result = {v: rows[0].n}
}
if action == "invoke" && args.op == "drop" {
	schema.drop_table("data")
	result = {v: true}
}
`))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("create_and_count", func(t *testing.T) {
		r, err := e.Invoke("schema-test", map[string]interface{}{"op": "count"})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		if m["v"] != int64(1) && m["v"] != float64(1) {
			t.Fatalf("expected count 1, got %v", m["v"])
		}
	})

	t.Run("drop", func(t *testing.T) {
		r, err := e.Invoke("schema-test", map[string]interface{}{"op": "drop"})
		if err != nil {
			t.Fatal(err)
		}
		m := r.(map[string]interface{})
		if m["v"] != true {
			t.Fatalf("expected true, got %v", m["v"])
		}
	})
}

func TestModuleDBQuery(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	e, err := NewEngine(&config.Config{DataDir: t.TempDir()}, db)
	if err != nil {
		t.Fatal(err)
	}

	err = e.RegisterPlugin("db-test", []byte(`
schema := import("schema")
db_mod := import("db")
result := {}
if action == "register" {
	schema.create_table("data", [
		{name: "id", type: "integer primary key"},
		{name: "label", type: "text"}
	])
	schema.exec("INSERT INTO plugin_db_test_data (label) VALUES ('alpha'), ('beta')")
}
if action == "invoke" && args.op == "query" {
	rows := db_mod.query("SELECT id, label FROM plugin_db_test_data ORDER BY id")
	result = {v: rows}
}
`))
	if err != nil {
		t.Fatal(err)
	}

	r, err := e.Invoke("db-test", map[string]interface{}{"op": "query"})
	if err != nil {
		t.Fatal(err)
	}
	m := r.(map[string]interface{})
	rows, ok := m["v"].([]interface{})
	if !ok {
		t.Fatalf("expected array, got %T", m["v"])
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
}
