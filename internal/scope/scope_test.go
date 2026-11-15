package scope

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in    string
		want  []int
		force bool
	}{
		{in: "42", want: []int{42}},
		{in: " 42 , 43 , 57 ", want: []int{42, 43, 57}},
		{in: "43,42,43", want: []int{42, 43}}, // únicos y ordenados
	}
	for _, tt := range tests {
		s, err := Parse(tt.in)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.in, err)
		}
		if got := s.IDs(); len(got) != len(tt.want) || got[0] != tt.want[0] {
			t.Errorf("Parse(%q).IDs() = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestParseErrores(t *testing.T) {
	for _, in := range []string{"", "0", "-1", "42,abc", "42,,43", "42,0", "  "} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) debió fallar", in)
		} else if !strings.Contains(err.Error(), "ODOO_PROJECT_IDS") {
			t.Errorf("Parse(%q) error sin contexto: %v", in, err)
		}
	}
}

func TestFromEnvPrioridad(t *testing.T) {
	t.Setenv("ODOO_PROJECT_IDS", "42,43")
	t.Setenv("ODOO_PROJECT_ID", "99")
	s, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if got := s.IDs(); len(got) != 2 {
		t.Errorf("FromEnv = %v, want [42 43]", got)
	}

	t.Setenv("ODOO_PROJECT_IDS", "")
	s, err = FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if got := s.IDs(); len(got) != 1 || got[0] != 99 {
		t.Errorf("alias ODOO_PROJECT_ID no usado: %v", got)
	}
}

func TestResolveCreate(t *testing.T) {
	// Sin binding: pasa tal cual
	empty := Scope{}
	if id, err := empty.ResolveCreate(0); err != nil || id != 0 {
		t.Errorf("unbound create 0 = %d, %v", id, err)
	}

	single, _ := Parse("42")
	if id, err := single.ResolveCreate(0); err != nil || id != 42 {
		t.Errorf("single implícito = %d, %v (want 42, nil)", id, err)
	}
	if id, err := single.ResolveCreate(42); err != nil || id != 42 {
		t.Errorf("single explícito = %d, %v", id, err)
	}
	if _, err := single.ResolveCreate(43); err == nil {
		t.Error("single con otro proyecto debió fallar")
	}

	multi, _ := Parse("42,43")
	if _, err := multi.ResolveCreate(0); err == nil {
		t.Error("multi sin project_id debió fallar")
	}
	if _, err := multi.ResolveCreate(57); err == nil {
		t.Error("multi con proyecto fuera de lista debió fallar")
	}
	if id, err := multi.ResolveCreate(43); err != nil || id != 43 {
		t.Errorf("multi válido = %d, %v", id, err)
	}
}

func TestCheckAccessYListFilter(t *testing.T) {
	s, _ := Parse("42,43")
	if err := s.CheckAccess(42); err != nil {
		t.Errorf("CheckAccess(42): %v", err)
	}
	if err := s.CheckAccess(57); err == nil {
		t.Error("CheckAccess(57) debió fallar")
	}
	if id, err := s.CheckListFilter(43); err != nil || id != 43 {
		t.Errorf("CheckListFilter(43) = %d, %v", id, err)
	}
	if id, err := s.CheckListFilter(0); err != nil || id != 0 {
		t.Errorf("CheckListFilter(0) = %d, %v", id, err)
	}
	if _, err := s.CheckListFilter(57); err == nil {
		t.Error("CheckListFilter(57) debió fallar")
	}
	// sin binding: sin restricción
	if err := (Scope{}).CheckAccess(999); err != nil {
		t.Errorf("unbound CheckAccess: %v", err)
	}
}

func TestDescribe(t *testing.T) {
	if d := (Scope{}).Describe(); d["mode"] != "unbound" {
		t.Errorf("Describe unbound = %v", d)
	}
	s, _ := Parse("42,43")
	d := s.Describe()
	if d["mode"] != "bound" {
		t.Errorf("Describe bound = %v", d)
	}
	ids, ok := d["projects"].([]int)
	if !ok || len(ids) != 2 {
		t.Errorf("projects = %#v", d["projects"])
	}
}
