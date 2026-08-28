package repository

import (
	"context"
	"database/sql"

	"github.com/vance1852/rural-homestay-platform/internal/domain"
)

// UserRepository defines user data access methods.
type UserRepository interface {
	Create(ctx context.Context, tx *sql.Tx, user *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	IncrementSessionVersion(ctx context.Context, tx *sql.Tx, userID int64) error
}

// SessionRepository defines session data access methods.
type SessionRepository interface {
	Create(ctx context.Context, tx *sql.Tx, session *domain.Session) error
	GetByID(ctx context.Context, sessionID string) (*domain.Session, error)
	Delete(ctx context.Context, tx *sql.Tx, sessionID string) error
	DeleteExpired(ctx context.Context, tx *sql.Tx) error
}

// PropertyRepository defines property data access methods.
type PropertyRepository interface {
	Create(ctx context.Context, tx *sql.Tx, property *domain.Property) error
	GetByID(ctx context.Context, id int64) (*domain.Property, error)
	Update(ctx context.Context, tx *sql.Tx, property *domain.Property) error
	List(ctx context.Context, limit, offset int) ([]*domain.Property, error)
}

// BookingRepository defines booking data access methods.
type BookingRepository interface {
	Create(ctx context.Context, tx *sql.Tx, booking *domain.Booking) error
	GetByID(ctx context.Context, id int64) (*domain.Booking, error)
	GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id int64) (*domain.Booking, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*domain.Booking, error)
	Update(ctx context.Context, tx *sql.Tx, booking *domain.Booking) error
	List(ctx context.Context, filters BookingFilters) ([]*domain.Booking, error)
	ListPendingExpired(ctx context.Context, before string) ([]*domain.Booking, error)
}

// BookingFilters defines filters for booking queries.
type BookingFilters struct {
	GuestUserID *int64
	PropertyID  *int64
	Status      *domain.BookingStatus
	Limit       int
	Offset      int
}

// ActivityRepository defines activity data access methods.
type ActivityRepository interface {
	Create(ctx context.Context, tx *sql.Tx, activity *domain.Activity) error
	GetByID(ctx context.Context, id int64) (*domain.Activity, error)
	GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id int64) (*domain.Activity, error)
	Update(ctx context.Context, tx *sql.Tx, activity *domain.Activity) error
	List(ctx context.Context, limit, offset int) ([]*domain.Activity, error)
}

// ActivityRegistrationRepository defines activity registration data access methods.
type ActivityRegistrationRepository interface {
	Create(ctx context.Context, tx *sql.Tx, registration *domain.ActivityRegistration) error
	GetByID(ctx context.Context, id int64) (*domain.ActivityRegistration, error)
	GetByActivityAndUser(ctx context.Context, activityID, userID int64) (*domain.ActivityRegistration, error)
	Update(ctx context.Context, tx *sql.Tx, registration *domain.ActivityRegistration) error
	ListByActivity(ctx context.Context, activityID int64) ([]*domain.ActivityRegistration, error)
}

// ReviewRepository defines review data access methods.
type ReviewRepository interface {
	Create(ctx context.Context, tx *sql.Tx, review *domain.Review) error
	GetByID(ctx context.Context, id int64) (*domain.Review, error)
	GetByBookingID(ctx context.Context, bookingID int64) (*domain.Review, error)
	Update(ctx context.Context, tx *sql.Tx, review *domain.Review) error
	ListByProperty(ctx context.Context, propertyID int64, limit, offset int) ([]*domain.Review, error)
}

// AuditRepository defines audit log data access methods.
type AuditRepository interface {
	Create(ctx context.Context, tx *sql.Tx, log *domain.AuditLog) error
	List(ctx context.Context, entityType string, entityID int64, limit, offset int) ([]*domain.AuditLog, error)
}
