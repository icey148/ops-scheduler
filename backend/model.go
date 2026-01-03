package main

import (
	"github.com/google/uuid"
	"time"
)

type ShiftInstance struct {
	ShiftID     uuid.UUID `json:"shiftId"`
	Occurrence  int       `json:"occurrence"`
	StartTime   time.Time `json:"startTime"`
	EndTime     time.Time `json:"endTime"`
	Region      string    `json:"region"`
	SpocName    string    `json:"spocName"`
	SpocEmail   string    `json:"spocEmail"`
	IsRecurring bool      `json:"isRecurring"`
	IsOvernight bool      `json:"isOvernight"` // 🌙
}
type OpsShift struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	Region    string `gorm:"column:region" json:"region"`
	SpocName  string `gorm:"column:spoc_name" json:"spocName"`
	SpocEmail string `gorm:"column:spoc_email" json:"spocEmail"`

	StartTime time.Time `gorm:"column:start_time" json:"startTime"`
	EndTime   time.Time `gorm:"column:end_time" json:"endTime"`

	IsRecurring bool   `gorm:"column:is_recurring" json:"isRecurring"`
	Status      string `gorm:"column:status" json:"status"`

	CreatedBy *uuid.UUID `gorm:"column:created_by" json:"createdBy,omitempty"`
	CreatedAt time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time  `gorm:"column:updated_at" json:"updatedAt"`
}

func (OpsShift) TableName() string {
	return "ops_shifts"
}

type OpsShiftRecurrence struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	ShiftID uuid.UUID `gorm:"type:uuid;column:shift_id;uniqueIndex" json:"shiftId"`

	Frequency string `gorm:"column:frequency" json:"frequency"` // daily / weekly
	Interval  int    `gorm:"column:interval" json:"interval"`

	EndType  string    `gorm:"column:end_type" json:"endType"` // never / count / date
	EndCount int       `gorm:"column:end_count" json:"endCount,omitempty"`
	EndDate  time.Time `gorm:"column:end_date" json:"endDate,omitempty"`

	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (OpsShiftRecurrence) TableName() string {
	return "ops_shift_recurrence"
}

type OpsShiftException struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	ShiftID    uuid.UUID `gorm:"type:uuid;column:shift_id;index" json:"shiftId"`
	Occurrence int       `gorm:"column:occurrence" json:"occurrence"`

	IsDeleted bool `gorm:"column:is_deleted" json:"isDeleted"`

	NewStartTime *time.Time `gorm:"column:new_start_time" json:"newStartTime,omitempty"`
	NewEndTime   *time.Time `gorm:"column:new_end_time" json:"newEndTime,omitempty"`

	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (OpsShiftException) TableName() string {
	return "ops_shift_exceptions"
}

type CreateShiftRequest struct {
	Region    string `json:"region" binding:"required"`
	SpocName  string `json:"spocName" binding:"required"`
	SpocEmail string `json:"spocEmail" binding:"required,email"`

	StartTime time.Time `json:"startTime" binding:"required"`
	EndTime   time.Time `json:"endTime" binding:"required"`

	IsRecurring bool               `json:"isRecurring"`
	Recurrence  *RecurrenceRequest `json:"recurrence,omitempty"`
}
type RecurrenceRequest struct {
	Frequency string `json:"frequency" binding:"required"` // daily / weekly
	Interval  int    `json:"interval" binding:"required,min=1"`

	EndType  string     `json:"endType" binding:"required"` // never / count / date
	EndCount *int       `json:"endCount,omitempty"`
	EndDate  *time.Time `json:"endDate,omitempty"`
}
type EditOccurrenceRequest struct {
	Occurrence int       `json:"occurrence" binding:"required,min=1"`
	StartTime  time.Time `json:"startTime" binding:"required"`
	EndTime    time.Time `json:"endTime" binding:"required"`
}
type DeleteOccurrenceRequest struct {
	Occurrence int `json:"occurrence" binding:"required,min=1"`
}
type SkipFutureRequest struct {
	FromOccurrence int `json:"fromOccurrence" binding:"required,min=1"`
}
type UpdateSeriesRequest struct {
	Region    string    `json:"region"`
	StartTime time.Time `json:"startTime"`
	EndTime   time.Time `json:"endTime"`

	Recurrence RecurrenceRequest `json:"recurrence"`
}
type ShiftInstanceResponse struct {
	ShiftID    uuid.UUID `json:"shiftId"`
	Occurrence int       `json:"occurrence"`

	StartTime time.Time `json:"startTime"`
	EndTime   time.Time `json:"endTime"`

	Region    string `json:"region"`
	SpocName  string `json:"spocName"`
	SpocEmail string `json:"spocEmail"`

	IsRecurring bool `json:"isRecurring"`
	IsOvernight bool `json:"isOvernight"` // 🌙

	InstanceDate string `json:"instanceDate"`
}
