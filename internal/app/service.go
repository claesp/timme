// Package app binds application operations to an authenticated user and a database interface.
package app

import (
	"context"
	"slices"
	"strings"
	"time"

	"timme/internal/domain"
)

type CustomerStore interface {
	Customers(context.Context) ([]domain.Customer, error)
	AddCustomer(context.Context, string, string) error
	UpdateCustomer(context.Context, domain.Customer) error
	DeleteCustomer(context.Context, int64) error
}

type ProjectStore interface {
	Projects(context.Context) ([]domain.Project, error)
	AddProject(context.Context, domain.Project) error
	UpdateProject(context.Context, domain.Project) error
	DeleteProject(context.Context, int64) error
}

type EntryStore interface {
	// An empty upper date bound includes every date from the lower bound onward.
	Entries(context.Context, string, string, string) ([]domain.Entry, error)
	SaveEntry(context.Context, string, domain.Entry) error
	DeleteEntry(context.Context, string, int64, int64) error
}

type DefaultsStore interface {
	Defaults(context.Context, string) (domain.Defaults, error)
	SaveDefaults(context.Context, string, domain.Defaults) error
}

type ProfileStore interface {
	Profile(context.Context, string) (domain.UserProfile, error)
	SaveProfile(context.Context, string, domain.UserProfile) error
}

// Repository is the persistence boundary. Catalogs are shared, while entries
// and defaults always require an authenticated username.
type Repository interface {
	CustomerStore
	ProjectStore
	EntryStore
	DefaultsStore
	ProfileStore
}

// Service binds private operations to one authenticated identity.
type Service struct {
	repo Repository
	user string
}

// New binds a repository to the username supplied by the authentication boundary.
func New(repo Repository, user string) *Service { return &Service{repo: repo, user: user} }

// Customers lists the catalog shared by every user.
func (s *Service) Customers(ctx context.Context) ([]domain.Customer, error) {
	return s.repo.Customers(ctx)
}

// Projects includes customer names for the shared project catalog.
func (s *Service) Projects(ctx context.Context) ([]domain.Project, error) {
	return s.repo.Projects(ctx)
}

// Defaults reads only the bound user's saved values.
func (s *Service) Defaults(ctx context.Context) (domain.Defaults, error) {
	return s.repo.Defaults(ctx, s.user)
}

// Entries reads only the bound user's records for the given month.
func (s *Service) Entries(ctx context.Context, month time.Time) ([]domain.Entry, error) {
	first := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	return s.repo.Entries(ctx, s.user, first.Format("2006-01-02"), dateBoundary(first.AddDate(0, 1, 0)))
}

// AddCustomer rejects empty, oversized, and unsafe names before storing a shared customer.
func (s *Service) AddCustomer(ctx context.Context, name, referenceID string) error {
	name = strings.TrimSpace(name)
	if err := domain.ValidateText(name, "customer name", 120, true); err != nil {
		return err
	}
	id, err := createReferenceID(referenceID)
	if err != nil {
		return err
	}
	return s.repo.AddCustomer(ctx, name, id)
}

// UpdateCustomer renames a shared customer without replacing its identity.
func (s *Service) UpdateCustomer(ctx context.Context, c domain.Customer) error {
	if c.ID <= 0 {
		return domain.Invalid("select a customer")
	}
	c.Name = strings.TrimSpace(c.Name)
	if err := domain.ValidateText(c.Name, "customer name", 120, true); err != nil {
		return err
	}
	id, err := domain.ReferenceID(c.ReferenceID)
	if err != nil {
		return err
	}
	c.ReferenceID = id
	return s.repo.UpdateCustomer(ctx, c)
}

// DeleteCustomer requires a customer without projects.
func (s *Service) DeleteCustomer(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.Invalid("select a customer")
	}
	return s.repo.DeleteCustomer(ctx, id)
}

// AddProject requires a parent customer and a valid shared project name.
func (s *Service) AddProject(ctx context.Context, p domain.Project) error {
	p.Name, p.Contact = strings.TrimSpace(p.Name), strings.TrimSpace(p.Contact)
	if p.CustomerID <= 0 {
		return domain.Invalid("select a customer")
	}
	if err := domain.ValidateText(p.Name, "project name", 120, true); err != nil {
		return err
	}
	if err := domain.ValidateText(p.Contact, "contact", 120, false); err != nil {
		return err
	}
	id, err := createReferenceID(p.ReferenceID)
	if err != nil {
		return err
	}
	p.ReferenceID = id
	return s.repo.AddProject(ctx, p)
}

// UpdateProject changes a shared project without replacing its identity.
func (s *Service) UpdateProject(ctx context.Context, p domain.Project) error {
	if p.ID <= 0 {
		return domain.Invalid("select a project")
	}
	if p.CustomerID <= 0 {
		return domain.Invalid("select a customer")
	}
	p.Name, p.Contact = strings.TrimSpace(p.Name), strings.TrimSpace(p.Contact)
	if err := domain.ValidateText(p.Name, "project name", 120, true); err != nil {
		return err
	}
	if err := domain.ValidateText(p.Contact, "contact", 120, false); err != nil {
		return err
	}
	id, err := domain.ReferenceID(p.ReferenceID)
	if err != nil {
		return err
	}
	p.ReferenceID = id
	return s.repo.UpdateProject(ctx, p)
}

func createReferenceID(value string) (string, error) {
	if value == "" {
		return domain.NewReferenceID()
	}
	return domain.ReferenceID(value)
}

// Profile reads the personal settings for the authenticated username.
func (s *Service) Profile(ctx context.Context) (domain.UserProfile, error) {
	return s.repo.Profile(ctx, s.user)
}

// SaveProfile changes personal settings without changing authentication or ownership.
func (s *Service) SaveProfile(ctx context.Context, p domain.UserProfile) error {
	id, err := domain.ReferenceID(p.ID)
	if err != nil {
		return err
	}
	p.ID = id
	if !slices.Contains(domain.TimeIntervals(), p.TimeInterval) {
		return domain.Invalid("time interval must be Off, 10, 15, 30, 45, or 60 minutes")
	}
	return s.repo.SaveProfile(ctx, s.user, p)
}

// DeleteProject requires a project without time entries from any user.
func (s *Service) DeleteProject(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.Invalid("select a project")
	}
	return s.repo.DeleteProject(ctx, id)
}

// SaveEntry validates a daily interval before saving it for the bound user.
func (s *Service) SaveEntry(ctx context.Context, e domain.Entry) error {
	if e.ProjectID <= 0 {
		return domain.Invalid("select a project")
	}
	if e.ID < 0 || e.Revision < 0 || (e.ID > 0 && e.Revision == 0) {
		return domain.Invalid("invalid entry revision")
	}
	if err := domain.ValidateDate(e.Date); err != nil {
		return err
	}
	if err := domain.ValidateTimes(e.Start, e.End); err != nil {
		return err
	}
	if err := domain.ValidateText(e.Comment, "comment", 1000, false); err != nil {
		return err
	}
	return s.repo.SaveEntry(ctx, s.user, e)
}

// DeleteEntry requires the revision that the bound user last read.
func (s *Service) DeleteEntry(ctx context.Context, id, revision int64) error {
	if id <= 0 || revision <= 0 {
		return domain.Invalid("select an entry")
	}
	return s.repo.DeleteEntry(ctx, s.user, id, revision)
}

// SaveDefaults validates entry defaults without changing existing entries.
func (s *Service) SaveDefaults(ctx context.Context, d domain.Defaults) error {
	if d.ProjectID < 0 {
		return domain.Invalid("select a project or none")
	}
	if err := domain.ValidateTimes(d.Start, d.End); err != nil {
		return err
	}
	if err := domain.ValidateText(d.Comment, "comment", 1000, false); err != nil {
		return err
	}
	return s.repo.SaveDefaults(ctx, s.user, d)
}
