package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type SubscriptionStatus string

const (
	SubscriptionStatusTrial  SubscriptionStatus = "trial"
	SubscriptionStatusActive SubscriptionStatus = "active"
)

type AppointmentStatus string

const (
	AppointmentStatusScheduled AppointmentStatus = "scheduled"
	AppointmentStatusCanceled  AppointmentStatus = "canceled"
	AppointmentStatusCompleted AppointmentStatus = "completed"
)

type Tenant struct {
	ID                   uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name                 string             `gorm:"not null" json:"name"`
	Slug                 string             `gorm:"uniqueIndex;not null" json:"slug"`
	Phone                string             `gorm:"not null" json:"phone"`
	SubscriptionStatus   SubscriptionStatus `gorm:"type:varchar(20);not null;default:'trial'" json:"subscription_status"`
	WhatsAppInstanceName string             `gorm:"column:whatsapp_instance_name" json:"whatsapp_instance_name"`
	WhatsAppConnected    bool               `gorm:"column:whatsapp_connected;not null;default:false" json:"whatsapp_connected"`
	CreatedAt            time.Time          `json:"created_at"`
	UpdatedAt            time.Time          `json:"updated_at"`

	Professionals []Professional `gorm:"foreignKey:TenantID" json:"-"`
	Services      []Service      `gorm:"foreignKey:TenantID" json:"-"`
	Customers     []Customer     `gorm:"foreignKey:TenantID" json:"-"`
	Appointments  []Appointment  `gorm:"foreignKey:TenantID" json:"-"`
}

type Professional struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Name         string         `gorm:"not null" json:"name"`
	WorkingHours datatypes.JSON `gorm:"type:jsonb" json:"working_hours,omitempty"`
	PauseHours   datatypes.JSON `gorm:"type:jsonb" json:"pause_hours,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`

	Tenant       Tenant        `gorm:"foreignKey:TenantID" json:"-"`
	Appointments []Appointment `gorm:"foreignKey:ProfessionalID" json:"-"`
}

type Service struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Name            string    `gorm:"not null" json:"name"`
	Price           int64     `gorm:"not null" json:"price"`
	DurationMinutes int       `gorm:"not null" json:"duration_minutes"`
	ReminderDays    int       `gorm:"default:0" json:"reminder_days"`
	CreatedAt       time.Time `json:"created_at"`

	Tenant       Tenant        `gorm:"foreignKey:TenantID" json:"-"`
	Appointments []Appointment `gorm:"foreignKey:ServiceID" json:"-"`
}

type Customer struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Name      string    `gorm:"not null" json:"name"`
	Phone     string    `gorm:"not null" json:"phone"`
	CreatedAt time.Time `json:"created_at"`

	Tenant       Tenant        `gorm:"foreignKey:TenantID" json:"-"`
	Appointments []Appointment `gorm:"foreignKey:CustomerID" json:"-"`
}

type Appointment struct {
	ID             uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID         `gorm:"type:uuid;not null;index" json:"tenant_id"`
	ProfessionalID uuid.UUID         `gorm:"type:uuid;not null;index" json:"professional_id"`
	CustomerID     uuid.UUID         `gorm:"type:uuid;not null;index" json:"customer_id"`
	ServiceID      uuid.UUID         `gorm:"type:uuid;not null;index" json:"service_id"`
	StartTime      time.Time         `gorm:"not null;index" json:"start_time"`
	EndTime        time.Time         `gorm:"not null" json:"end_time"`
	Status         AppointmentStatus `gorm:"type:varchar(20);not null;default:'scheduled'" json:"status"`
	CreatedAt      time.Time         `json:"created_at"`

	Tenant       Tenant       `gorm:"foreignKey:TenantID" json:"-"`
	Professional Professional `gorm:"foreignKey:ProfessionalID" json:"-"`
	Customer     Customer     `gorm:"foreignKey:CustomerID" json:"-"`
	Service      Service      `gorm:"foreignKey:ServiceID" json:"-"`
}
