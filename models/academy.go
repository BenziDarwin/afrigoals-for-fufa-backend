package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Person links existing identities without replacing their permanent keys.
type Person struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UUID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid()" json:"uuid"`
	FullName    string    `json:"full_name"`
	CountryCode *string   `json:"country_code,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Organisation struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UUID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid()" json:"uuid"`
	Name        string    `json:"name"`
	Kind        string    `json:"kind"`
	CountryCode string    `json:"country_code"`
	LogoURL     string    `json:"logo_url"`
	CreatedBy   uint      `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CompetitionSeason struct {
	PointsForWin     int             `gorm:"not null;default:3" json:"points_for_win"`
	PointsForDraw    int             `gorm:"not null;default:1" json:"points_for_draw"`
	PointsForLoss    int             `gorm:"not null;default:0" json:"points_for_loss"`
	BonusWinMargin   int             `gorm:"not null;default:0" json:"bonus_win_margin"`
	BonusWinPoints   int             `gorm:"not null;default:0" json:"bonus_win_points"`
	HistoricalImport json.RawMessage `gorm:"type:jsonb;not null;default:'{}'" json:"historical_import"`

	CompetitionFormat string    `gorm:"not null;default:league" json:"competition_format"`
	ID                uint      `gorm:"primaryKey" json:"id"`
	UUID              uuid.UUID `gorm:"type:uuid;default:gen_random_uuid()" json:"uuid"`
	LeagueID          uint      `json:"league_id"`
	Name              string    `json:"name"`
	StartsOn          time.Time `gorm:"type:date" json:"starts_on"`
	EndsOn            time.Time `gorm:"type:date" json:"ends_on"`
	CreatedBy         uint      `json:"created_by"`
	CreatedAt         time.Time `json:"created_at"`
}

type AgeCategory struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	SeasonID        uint       `json:"season_id"`
	Name            string     `json:"name"`
	MinimumAge      *int       `json:"minimum_age"`
	MaximumAge      *int       `json:"maximum_age"`
	EligibilityDate *time.Time `gorm:"type:date" json:"eligibility_date"`
	CreatedAt       time.Time  `json:"created_at"`
}

// Rule versions are append-only so editing configuration cannot rewrite history.
type CompetitionRule struct {
	ID                   uint      `gorm:"primaryKey" json:"id"`
	SeasonID             uint      `json:"season_id"`
	AgeCategoryID        uint      `json:"age_category_id"`
	Name                 string    `json:"name"`
	Version              uint      `json:"version"`
	DurationMinutes      int       `json:"duration_minutes"`
	StartingPlayers      int       `json:"starting_players"`
	MaximumSquadSize     int       `json:"maximum_squad_size"`
	MaximumSubstitutions *int      `json:"maximum_substitutions"`
	PointsForWin         int       `json:"points_for_win"`
	PointsForDraw        int       `json:"points_for_draw"`
	PointsForLoss        int       `json:"points_for_loss"`
	CreatedBy            uint      `json:"created_by"`
	CreatedAt            time.Time `json:"created_at"`
}

type CompetitionEntry struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	SeasonID      uint      `json:"season_id"`
	ClubID        uint      `json:"club_id"`
	AgeCategoryID uint      `json:"age_category_id"`
	RuleID        uint      `json:"rule_id"`
	CreatedBy     uint      `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	Club          Club      `gorm:"foreignKey:ClubID" json:"club"`
}

// Explicit table name avoids introducing an incompatible pluralisation later.
func (CompetitionRule) TableName() string { return "competition_rules" }
func (Person) TableName() string          { return "persons" }

func (p *Person) BeforeCreate(tx *gorm.DB) error {
	if p.UUID == uuid.Nil {
		p.UUID = uuid.New()
	}
	return nil
}
