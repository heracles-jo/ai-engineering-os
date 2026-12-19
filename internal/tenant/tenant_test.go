package tenant

import "testing"

func TestFormatID(t *testing.T) {
	if got := FormatID(ID{}); got != "" {
		t.Errorf("zero ID: got %q, want empty (no scope)", got)
	}
	id := ID{0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef}
	if got, want := FormatID(id), "01234567-89ab-cdef-0123-456789abcdef"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
