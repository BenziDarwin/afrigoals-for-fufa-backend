package models

import "time"

type AIPassCandidate struct {
	ID           uint       `json:"id"`
	MatchID      uint       `json:"match_id"`
	VideoID      uint       `json:"video_id"`
	JobID        uint       `json:"job_id"`
	CandidateKey string     `json:"candidate_key"`
	Proposal     JSONB      `gorm:"type:jsonb" json:"proposal"`
	Confidence   *float64   `json:"confidence"`
	Status       string     `json:"status"`
	EventID      *uint      `json:"event_id"`
	Revision     int        `json:"revision"`
	ReviewedBy   *uint      `json:"reviewed_by"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
	ReviewNotes  string     `json:"review_notes"`
	FinalFacts   JSONB      `gorm:"type:jsonb" json:"final_facts"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (AIPassCandidate) TableName() string { return "ai_pass_candidates" }
