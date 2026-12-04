package naming

import "testing"

func TestSingularGoName(t *testing.T) {
	cases := map[string]string{
		"departments": "Department",
		"user_roles":  "UserRole",
		"people":      "Person",
		"categories":  "Category",
		"statuses":    "Status",
		"order_items": "OrderItem",
	}
	for in, want := range cases {
		if got := SingularGoName(in); got != want {
			t.Errorf("SingularGoName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPluralOfGoName(t *testing.T) {
	cases := map[string]string{"Employee": "Employees", "Person": "People", "Category": "Categories", "UserRole": "UserRoles"}
	for in, want := range cases {
		if got := PluralOfGoName(in); got != want {
			t.Errorf("PluralOfGoName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTrimIDSuffix(t *testing.T) {
	if s, ok := TrimIDSuffix("manager_id"); !ok || s != "manager" {
		t.Errorf("manager_id -> %q,%v", s, ok)
	}
	if s, ok := TrimIDSuffix("id"); ok || s != "id" {
		t.Errorf("id -> %q,%v", s, ok)
	}
	if s, ok := TrimIDSuffix("owner"); ok || s != "owner" {
		t.Errorf("owner -> %q,%v", s, ok)
	}
}
