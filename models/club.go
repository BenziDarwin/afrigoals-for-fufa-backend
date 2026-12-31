package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Club struct {
	Discipline     string   `gorm:"not null;default:football" json:"discipline"`
	gorm.Model              // Provides ID (uint), CreatedAt, UpdatedAt, DeletedAt
	UUID           string   `gorm:"type:uuid;uniqueIndex" json:"uuid"`
	Name           string   `gorm:"not null" json:"name"`
	TeamType       string   `gorm:"not null;default:club" json:"team_type"`
	Country        string   `json:"country"`
	CountryCode    *string  `json:"country_code"`
	IsExternal     bool     `gorm:"not null;default:false" json:"is_external"`
	OrganisationID *uint    `gorm:"index" json:"organisation_id,omitempty"`
	Players        []Player `gorm:"foreignKey:ClubID" json:"players"`

	// Many-to-many relationship with League
	Leagues []League `gorm:"many2many:club_leagues;" json:"leagues"`
}

func (c *Club) BeforeCreate(tx *gorm.DB) (err error) {
	c.UUID = uuid.New().String()
	return
}
