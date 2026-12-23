package scope

import "testing"

func TestParseList(t *testing.T) {
	sc, err := Parse("42,57,42")
	if err != nil || len(sc.IDs()) != 2 || sc.IDs()[0] != 42 || sc.IDs()[1] != 57 {
		t.Fatalf("Parse list: %v %+v", sc.IDs(), err)
	}
}

func TestResolveCreateSingleImplicit(t *testing.T) {
	sc, _ := Parse("10")
	id, err := sc.ResolveCreate(0)
	if err != nil || id != 10 {
		t.Fatalf("implicit single: %d %v", id, err)
	}
}

func TestResolveCreateMultiRequiresID(t *testing.T) {
	sc, _ := Parse("10,20")
	if _, err := sc.ResolveCreate(0); err == nil {
		t.Fatal("multi sin project_id debe fallar")
	}
	if id, err := sc.ResolveCreate(20); err != nil || id != 20 {
		t.Fatalf("multi con id válido: %d %v", id, err)
	}
}

func TestCheckListFilterSingleDefault(t *testing.T) {
	sc, _ := Parse("7")
	f, err := sc.CheckListFilter(0)
	if err != nil || f != 7 {
		t.Fatalf("default filter: %d %v", f, err)
	}
}
