// Package tenant defines the BarberFlow multi-tenant domain model.
//
// A tenant represents a single barbershop business. Every tenant-scoped
// resource (shop, staff, customer, service, queue entry, ...) belongs to
// exactly one tenant. Tenant lifecycle is modeled explicitly: a tenant is
// either active (serving customers) or suspended (all access denied).
package tenant

import (
	"fmt"
	"time"
)

// Status represents the lifecycle state of a tenant.
type Status string

const (
	// Active means the tenant is operating normally and may serve customers.
	Active Status = "active"
	// Suspended means the tenant is suspended and all access is denied.
	Suspended Status = "suspended"
)

// IsActive reports whether the tenant is in the active state.
func (s Status) IsActive() bool {
	return s == Active
}

// IsSuspended reports whether the tenant is in the suspended state.
func (s Status) IsSuspended() bool {
	return s == Suspended
}

// String returns the status as a database-friendly string.
func (s Status) String() string {
	return string(s)
}

// Validate returns an error if the status is not a known tenant state.
func (s Status) Validate() error {
	switch s {
	case Active, Suspended:
		return nil
	default:
		return fmt.Errorf("invalid tenant status: %q", string(s))
	}
}

// Tenant is the domain model for a barbershop business (tenant).
type Tenant struct {
	ID        string
	Name      string
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewTenant builds a new tenant in the active state.
func NewTenant(id, name string) Tenant {
	now := time.Now()
	return Tenant{
		ID:        id,
		Name:      name,
		Status:    Active,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Suspend transitions the tenant to the suspended state.
func (t *Tenant) Suspend() {
	t.Status = Suspended
	t.UpdatedAt = time.Now()
}

// Reactivate transitions the tenant back to the active state.
func (t *Tenant) Reactivate() {
	t.Status = Active
	t.UpdatedAt = time.Now()
}

// IsActive reports whether the tenant is active.
func (t *Tenant) IsActive() bool {
	return t.Status.IsActive()
}

// IsSuspended reports whether the tenant is suspended.
func (t *Tenant) IsSuspended() bool {
	return t.Status.IsSuspended()
}

// rowScanner is satisfied by *sql.Row and test doubles, allowing Tenant.Scan
// to be used with real database rows or in-memory fixtures.
type rowScanner interface {
	Scan(dest ...any) error
}

// Scan reads a Tenant from a row. Expected column order: id, name, status,
// created_at, updated_at.
func (t *Tenant) Scan(row rowScanner) error {
	var status string
	if err := row.Scan(&t.ID, &t.Name, &status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return fmt.Errorf("scan tenant: %w", err)
	}
	t.Status = Status(status)
	if err := t.Status.Validate(); err != nil {
		return fmt.Errorf("invalid tenant status: %w", err)
	}
	return nil
}
