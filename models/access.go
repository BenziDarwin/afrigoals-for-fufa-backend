package models

import "time"

type RoleGrant struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	UserID         uint       `json:"user_id"`
	Role           UserRole   `json:"role"`
	OrganisationID *uint      `json:"organisation_id"`
	LeagueID       *uint      `json:"league_id"`
	ClubID         *uint      `json:"club_id"`
	MatchID        *uint      `json:"match_id"`
	PersonID       *uint      `json:"person_id"`
	StartsAt       time.Time  `json:"starts_at"`
	EndsAt         *time.Time `json:"ends_at"`
	RevokedAt      *time.Time `json:"revoked_at"`
	GrantedBy      uint       `json:"granted_by"`
	Source         string     `json:"source"`
	CreatedAt      time.Time  `json:"created_at"`
}

type SafeguardingRelationship struct {
	ID                     uint       `gorm:"primaryKey" json:"id"`
	PersonID               uint       `json:"person_id"`
	RelatedPersonID        uint       `json:"related_person_id"`
	Kind                   string     `json:"kind"`
	StartsAt               time.Time  `json:"starts_at"`
	EndsAt                 *time.Time `json:"ends_at"`
	VerificationStatus     string     `json:"verification_status"`
	AdultAuthorityVerified bool       `json:"adult_authority_verified"`
	EvidenceKey            string     `json:"-"`
	VerifiedBy             *uint      `json:"verified_by"`
	VerifiedAt             *time.Time `json:"verified_at"`
	CreatedBy              uint       `json:"created_by"`
	CreatedAt              time.Time  `json:"created_at"`
}

type ConsentRecord struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	PersonID        uint       `json:"person_id"`
	GivenByPersonID uint       `json:"given_by_person_id"`
	Purpose         string     `json:"purpose"`
	Status          string     `json:"status"`
	StartsAt        time.Time  `json:"starts_at"`
	EndsAt          *time.Time `json:"ends_at"`
	RevokedAt       *time.Time `json:"revoked_at"`
	EvidenceKey     string     `json:"-"`
	RecordedBy      uint       `json:"recorded_by"`
	CreatedAt       time.Time  `json:"created_at"`
}

type AccessAudit struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ActorID      *uint     `json:"actor_id"`
	Action       string    `json:"action"`
	ResourceType string    `json:"resource_type"`
	ResourceID   uint      `json:"resource_id"`
	Purpose      string    `json:"purpose"`
	Outcome      string    `json:"outcome"`
	CreatedAt    time.Time `json:"created_at"`
}
