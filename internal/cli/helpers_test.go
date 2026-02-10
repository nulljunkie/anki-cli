package cli

import "testing"

func TestParseFieldAssignments(t *testing.T) {
	fields, err := parseFieldAssignments([]string{"Front=hola", "Back=hello"})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if fields["Front"] != "hola" {
		t.Fatalf("expected Front=hola, got %q", fields["Front"])
	}
	if fields["Back"] != "hello" {
		t.Fatalf("expected Back=hello, got %q", fields["Back"])
	}
}

func TestParseFieldAssignmentsRejectsInvalid(t *testing.T) {
	_, err := parseFieldAssignments([]string{"invalid"})
	if err == nil {
		t.Fatalf("expected error for invalid field format")
	}
}

func TestParseIDArgs(t *testing.T) {
	ids, err := parseIDArgs([]string{"3,1", "2", "2"})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(ids) != 3 {
		t.Fatalf("expected 3 IDs, got %d", len(ids))
	}
	if ids[0] != 1 || ids[1] != 2 || ids[2] != 3 {
		t.Fatalf("unexpected ID order: %v", ids)
	}
}

func TestParseIDArgsRejectsNonPositive(t *testing.T) {
	_, err := parseIDArgs([]string{"0"})
	if err == nil {
		t.Fatalf("expected error for non-positive ID")
	}
}
