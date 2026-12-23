package letrasdiferentes

import "testing"

func TestStylizeAndNormalize(t *testing.T) {
	styled, err := Stylize("Fonte de Letra 2026", "negrito")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if styled == "Fonte de Letra 2026" {
		t.Fatalf("expected stylized output, got plain text")
	}
	if got := Normalize(styled); got != "Fonte de Letra 2026" {
		t.Fatalf("expected round-trip 'Fonte de Letra 2026', got %q", got)
	}
}

func TestAllStyles(t *testing.T) {
	all := AllStyles("Oi")
	if len(all) != len(ListStyles()) {
		t.Fatalf("expected %d styles, got %d", len(ListStyles()), len(all))
	}
}

func TestWrapFrame(t *testing.T) {
	f := ListFrames()[0]
	wrapped, err := WrapFrame("Nick", f.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if wrapped != f.Left+"Nick"+f.Right {
		t.Fatalf("unexpected framed text: %q", wrapped)
	}
}

func TestUnknownStyle(t *testing.T) {
	if _, err := Stylize("Oi", "nao-existe"); err == nil {
		t.Fatalf("expected error for unknown style")
	}
}
