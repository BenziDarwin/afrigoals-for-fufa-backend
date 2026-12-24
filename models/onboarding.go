package models

import "time"

type AccountAccessRequest struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	UserID         uint       `json:"user_id"`
	Role           UserRole   `json:"role"`
	LeagueID       uint       `json:"league_id"`
	ClubID         *uint      `json:"club_id"`
	OrganisationID *uint      `json:"organisation_id"`
	Status         string     `json:"status"`
	ReviewNotes    string     `json:"review_notes"`
	ReviewedBy     *uint      `json:"reviewed_by"`
	ReviewedAt     *time.Time `json:"reviewed_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type MatchPublication struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	MatchID     uint       `json:"match_id"`
	Headline    string     `json:"headline"`
	Summary     string     `json:"summary"`
	MediaNotes  string     `json:"media_notes"`
	PublishedBy uint       `json:"published_by"`
	PublishedAt time.Time  `json:"published_at"`
	WithdrawnAt *time.Time `json:"withdrawn_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
