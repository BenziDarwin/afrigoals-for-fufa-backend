package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Match struct {
	Discipline   string       `gorm:"not null;default:football" json:"discipline"`
	GameSettings GameSettings `gorm:"serializer:json;type:jsonb" json:"game_settings"`
	gorm.Model
	UUID string `gorm:"type:uuid;uniqueIndex" json:"uuid"`

	HomeClubID uint `json:"home_club_id"`
	HomeClub   Club `gorm:"foreignKey:HomeClubID;references:ID" json:"home_club"`

	AwayClubID uint `json:"away_club_id"`
	AwayClub   Club `gorm:"foreignKey:AwayClubID;references:ID" json:"away_club"`

	LeagueID *uint   `gorm:"index" json:"league_id"`
	League   *League `gorm:"foreignKey:LeagueID;references:ID" json:"league,omitempty"`

	Date      time.Time `json:"date"`
	ScoreHome *int      `json:"score_home,omitempty"`
	ScoreAway *int      `json:"score_away,omitempty"`

	Formations []Formation `gorm:"foreignKey:MatchID" json:"formations"`
	Analysts   []User      `gorm:"many2many:match_analysts;" json:"analysts,omitempty"`

	Events []MatchEvent `gorm:"foreignKey:MatchID" json:"events"`
}

func (m *Match) BeforeCreate(tx *gorm.DB) (err error) {
	m.UUID = uuid.New().String()
	if m.LeagueID != nil {
		var league League
		if err := tx.First(&league, *m.LeagueID).Error; err != nil {
			return err
		}
		m.Discipline = league.Discipline
		m.GameSettings = league.GameSettings.Effective(m.Discipline)
	} else {
		m.Discipline = "football"
		m.GameSettings = DefaultGameSettings("football")
	}
	if err := m.GameSettings.Validate(); err != nil {
		return err
	}
	var incompatible int64
	if err := tx.Model(&Club{}).Where("id IN ? AND discipline<>?", []uint{m.HomeClubID, m.AwayClubID}, m.Discipline).Count(&incompatible).Error; err != nil {
		return err
	}
	if incompatible > 0 {
		return fmt.Errorf("teams and competition must have the same playing discipline")
	}
	return
}
