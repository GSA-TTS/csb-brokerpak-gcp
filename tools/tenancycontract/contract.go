// Package tenancycontract validates a draft request; it never invokes GCP.
package tenancycontract

import (
	"errors"
	"regexp"
)

var ErrLiveDisabled = errors.New("tenancy live provisioning is not implemented")

type Request struct {
	InstanceID        string
	Name              string
	Owner             string
	ApprovalReference string
	AcceptsIncomplete bool
}

type Scope struct {
	Parent         string
	BillingAccount string
}

func (r Request) Validate() error {
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`).MatchString(r.InstanceID) {
		return errors.New("instance ID must be a canonical UUID")
	}
	if !regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`).MatchString(r.Name) {
		return errors.New("project ID must be lowercase DNS-safe with 6-30 characters")
	}
	if r.Owner == "" || r.ApprovalReference == "" {
		return errors.New("owner and approval reference are required")
	}
	if !r.AcceptsIncomplete {
		return errors.New("asynchronous tenancy creation requires accepts_incomplete")
	}
	return nil
}

func (s Scope) Validate() error {
	if s.Parent != "none" && !regexp.MustCompile(`^(organizations|folders)/[1-9][0-9]*$`).MatchString(s.Parent) {
		return errors.New("approved organization/folder or explicit parentless choice none is required")
	}
	if !regexp.MustCompile(`^billingAccounts/[A-F0-9]{6}-[A-F0-9]{6}-[A-F0-9]{6}$`).MatchString(s.BillingAccount) {
		return errors.New("approved billing account is required")
	}
	return nil
}

func Provision(r Request, s Scope) error {
	if err := r.Validate(); err != nil {
		return err
	}
	if err := s.Validate(); err != nil {
		return err
	}
	return ErrLiveDisabled
}
