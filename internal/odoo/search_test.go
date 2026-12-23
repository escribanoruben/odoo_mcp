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

func TestAppendTaskTagFilter(t *testing.T) {
	d := appendTaskTagFilter(nil, nil, false)
	if len(d) != 0 {
		t.Fatalf("vacío: %#v", d)
	}
	d = appendTaskTagFilter([]interface{}{[]interface{}{"project_id", "=", 1}}, []int{3, 7}, false)
	want := []interface{}{
		[]interface{}{"project_id", "=", 1},
		[]interface{}{"tag_ids", "in", []int{3, 7}},
	}
	if !reflect.DeepEqual(d, want) {
		t.Fatalf("any tag: got %#v", d)
	}
	d = appendTaskTagFilter(nil, []int{1, 2}, true)
	wantAll := []interface{}{
		[]interface{}{"tag_ids", "in", []int{1}},
		[]interface{}{"tag_ids", "in", []int{2}},
	}
	if !reflect.DeepEqual(d, wantAll) {
		t.Fatalf("all tags: got %#v", d)
	}
}
