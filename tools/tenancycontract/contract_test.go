package tenancycontract

import (
	"errors"
	"testing"
)

func TestDraftGate(t *testing.T) {
	r := Request{"12345678-1234-1234-1234-123456789012", "sandbox-project", "group:test", "approval:test", true}
	s := Scope{"folders/123456", "billingAccounts/ABCDEF-123456-ABCDEF"}
	if err := Provision(r, s); !errors.Is(err, ErrLiveDisabled) {
		t.Fatalf("valid request must remain disabled: %v", err)
	}
	if err := Provision(r, Scope{}); err == nil || errors.Is(err, ErrLiveDisabled) {
		t.Fatal("missing scope must fail validation")
	}
	for _, name := range []string{"", "short", "bad/name", "Uppercase", "name-"} {
		bad := r
		bad.Name = name
		if bad.Validate() == nil {
			t.Errorf("accepted name %q", name)
		}
	}
	r.AcceptsIncomplete = false
	if r.Validate() == nil {
		t.Fatal("synchronous request accepted")
	}
	if err := Provision(r, s); err == nil || errors.Is(err, ErrLiveDisabled) {
		t.Fatal("invalid request must fail before the live gate")
	}
}

func TestRequiredRequestFields(t *testing.T) {
	r := Request{"12345678-1234-1234-1234-123456789012", "sandbox-project", "group:test", "approval:test", true}
	for _, mutate := range []func(*Request){
		func(r *Request) { r.InstanceID = "invalid" },
		func(r *Request) { r.Owner = "" },
		func(r *Request) { r.ApprovalReference = "" },
	} {
		bad := r
		mutate(&bad)
		if bad.Validate() == nil {
			t.Fatal("invalid request accepted")
		}
	}
}

func TestInvalidScopes(t *testing.T) {
	for _, scope := range []Scope{
		{"", "billingAccounts/ABCDEF-123456-ABCDEF"},
		{"projects/123", "billingAccounts/ABCDEF-123456-ABCDEF"},
		{"folders/123", ""},
	} {
		if scope.Validate() == nil {
			t.Fatal("invalid operator scope accepted")
		}
	}
}

func TestExplicitParentlessScope(t *testing.T) {
	r := Request{"12345678-1234-1234-1234-123456789012", "sandbox-project", "group:test", "approval:test", true}
	s := Scope{"none", "billingAccounts/ABCDEF-123456-ABCDEF"}
	if err := Provision(r, s); !errors.Is(err, ErrLiveDisabled) {
		t.Fatalf("parentless request must validate but remain disabled: %v", err)
	}
	s.Parent = ""
	if s.Validate() == nil {
		t.Fatal("blank parent must not imply approved parentless placement")
	}
	s.Parent, s.BillingAccount = "none", ""
	if s.Validate() == nil {
		t.Fatal("parentless placement must not bypass billing validation")
	}
}
