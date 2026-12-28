package test

import (
	"orrbi/internal/features/staff"
	"testing"
)

func TestCanManageUserAccountHierarchy(t *testing.T) {
	cases := []struct {
		actor  string
		target string
		want   bool
	}{
		{"admin", "admin", true},
		{"admin", "manager", true},
		{"admin", "coordinator", true},
		{"admin", "company", true},
		{"admin", "student", true},
		{"admin", "graduate", true},
		{"admin", "external", true},

		{"manager", "admin", false},
		{"manager", "manager", false},
		{"manager", "coordinator", true},
		{"manager", "company", true},
		{"manager", "student", true},
		{"manager", "graduate", true},
		{"manager", "external", true},

		{"coordinator", "admin", false},
		{"coordinator", "manager", false},
		{"coordinator", "coordinator", false},
		{"coordinator", "company", true},
		{"coordinator", "student", true},
		{"coordinator", "graduate", true},
		{"coordinator", "external", true},

		{"student", "student", false},
		{"company", "student", false},
	}

	for _, tc := range cases {
		got := staff.CanManageUserAccount(tc.actor, tc.target)
		if got != tc.want {
			t.Errorf("CanManageUserAccount(%q, %q) = %v; esperaba %v", tc.actor, tc.target, got, tc.want)
		}
	}
}

func TestCanAssignInternalRoleHierarchy(t *testing.T) {
	cases := []struct {
		actor  string
		target string
		want   bool
	}{
		{"admin", "admin", true},
		{"admin", "manager", true},
		{"admin", "coordinator", true},

		{"manager", "admin", false},
		{"manager", "manager", false},
		{"manager", "coordinator", true},

		{"coordinator", "admin", false},
		{"coordinator", "manager", false},
		{"coordinator", "coordinator", false},

		{"student", "admin", false},
		{"student", "manager", false},
		{"student", "coordinator", false},
		{"graduate", "coordinator", false},
		{"external", "coordinator", false},
		{"company", "coordinator", false},
	}

	for _, tc := range cases {
		got := staff.CanAssignInternalRole(tc.actor, tc.target)
		if got != tc.want {
			t.Errorf("CanAssignInternalRole(%q, %q) = %v; esperaba %v", tc.actor, tc.target, got, tc.want)
		}
	}
}
