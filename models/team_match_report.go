package models

import "time"

// TeamMatchReport binds a reviewed report snapshot to one match participant.
type TeamMatchReport struct {
	ID              uint                    `gorm:"primaryKey" json:"id"`
	MatchID         uint                    `gorm:"not null;uniqueIndex:idx_team_match_report,priority:1" json:"match_id"`
	ClubID          uint                    `gorm:"not null;uniqueIndex:idx_team_match_report,priority:2" json:"club_id"`
	Status          MatchReportReviewStatus `gorm:"size:32;not null;default:'draft';index" json:"status"`
	Summary         string                  `gorm:"type:text;not null;default:''" json:"summary"`
	Strengths       string                  `gorm:"type:text;not null;default:''" json:"strengths"`
	Weaknesses      string                  `gorm:"type:text;not null;default:''" json:"weaknesses"`
	Recommendations string                  `gorm:"type:text;not null;default:''" json:"recommendations"`
	Snapshot        JSONB                   `gorm:"type:jsonb;not null;default:'{}'" json:"snapshot"`
	AuthoredBy      uint                    `gorm:"not null" json:"authored_by"`
	SubmittedAt     *time.Time              `json:"submitted_at,omitempty"`
	ReviewedBy      *uint                   `json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time              `json:"reviewed_at,omitempty"`
	ReviewNotes     string                  `gorm:"type:text;not null;default:''" json:"review_notes"`
	DistributedBy   *uint                   `json:"distributed_by,omitempty"`
	DistributedAt   *time.Time              `json:"distributed_at,omitempty"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
}
