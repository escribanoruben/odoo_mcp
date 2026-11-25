package odoo

import (
	"reflect"
	"testing"
)

func TestAppendTaskTextSearch(t *testing.T) {
	d := appendTaskTextSearch(nil, "")
	if len(d) != 0 {
		t.Fatalf("vacío: %#v", d)
	}
	d = appendTaskTextSearch([]interface{}{[]interface{}{"project_id", "=", 1}}, "acme")
	want := []interface{}{
		[]interface{}{"project_id", "=", 1},
		"|",
		[]interface{}{"name", "ilike", "%acme%"},
		[]interface{}{"description", "ilike", "%acme%"},
	}
	if !reflect.DeepEqual(d, want) {
		t.Fatalf("got %#v", d)
	}
}