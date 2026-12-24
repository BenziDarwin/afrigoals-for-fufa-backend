package models

import "time"

// Registration identity and verification are distinct from account ownership.
type PlayerPassport struct {
	ID                  uint       `gorm:"primaryKey" json:"id"`
	PlayerID            uint       `gorm:"uniqueIndex" json:"player_id"`
	FederationReference string     `json:"federation_reference"`
	RegisteredName      string     `json:"registered_name"`
	Gender              string     `json:"gender"`
	District            string     `json:"district"`
	Region              string     `json:"region"`
	PreferredFoot       string     `json:"preferred_foot"`
	SecondaryPosition   string     `json:"secondary_position"`
	HeightCM            *float64   `json:"height_cm"`
	WeightKG            *float64   `json:"weight_kg"`
	MeasuredOn          *time.Time `json:"measured_on"`
	VerificationStatus  string     `json:"verification_status"`
	VerificationSource  string     `json:"-"`
	VerifiedBy          *uint      `json:"verified_by"`
	VerifiedAt          *time.Time `json:"verified_at"`
	UpdatedBy           uint       `json:"updated_by"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// A school record never changes the player's academy or club registration.
type PlayerEducation struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	PlayerID    uint       `json:"player_id"`
	Institution string     `json:"institution"`
	CountryCode string     `json:"country_code"`
	Region      string     `json:"region"`
	Level       string     `json:"level"`
	SchoolTeam  string     `json:"school_team"`
	Scholarship string     `json:"scholarship"`
	StartsOn    time.Time  `json:"starts_on"`
	EndsOn      *time.Time `json:"ends_on"`
	Source      string     `json:"source"`
	CreatedBy   uint       `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type PlayerHonour struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	PlayerID     uint      `json:"player_id"`
	Title        string    `json:"title"`
	AwardedOn    time.Time `json:"awarded_on"`
	Organisation string    `json:"organisation"`
	Source       string    `json:"source"`
	CreatedBy    uint      `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}
