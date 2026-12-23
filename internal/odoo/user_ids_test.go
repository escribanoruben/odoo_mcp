package odoo

import (
	"reflect"
	"testing"
)

func TestOdooMany2manySet(t *testing.T) {
	got := odooMany2manySet(nil)
	if !reflect.DeepEqual(got, []interface{}{5}) {
		t.Fatalf("vacío: got %#v", got)
	}
	got = odooMany2manySet([]int{})
	if !reflect.DeepEqual(got, []interface{}{5}) {
		t.Fatalf("slice vacío: got %#v", got)
	}
	got = odooMany2manySet([]int{3, 7})
	if !reflect.DeepEqual(got, []interface{}{6, 0, []int{3, 7}}) {
		t.Fatalf("con ids: got %#v", got)
	}
}
