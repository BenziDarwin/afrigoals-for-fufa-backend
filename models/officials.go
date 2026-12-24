package models

import "time"

type ProfessionalProfile struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	PersonID            uint      `json:"person_id"`
	Kind                string    `json:"kind"`
	FederationReference string    `json:"federation_reference"`
	Classification      string    `json:"classification"`
	Qualifications      string    `json:"qualifications"`
	Status              string    `json:"status"`
	Source              string    `json:"source"`
	CreatedBy           uint      `json:"created_by"`
	CreatedAt           time.Time `json:"created_at"`
}

type StaffAppointment struct {
	ID               uint       `gorm:"primaryKey" json:"id"`
	PersonID         uint       `json:"person_id"`
	ClubID           uint       `json:"club_id"`
	Role             string     `json:"role"`
	StartsOn         time.Time  `json:"starts_on"`
	EndsOn           *time.Time `json:"ends_on"`
	LicenceReference string     `json:"licence_reference"`
	Source           string     `json:"source"`
	CreatedBy        uint       `json:"created_by"`
	CreatedAt        time.Time  `json:"created_at"`
}

type MatchAppointment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MatchID   uint      `json:"match_id"`
	PersonID  uint      `json:"person_id"`
	ClubID    *uint     `json:"club_id"`
	Role      string    `json:"role"`
	Source    string    `json:"source"`
	CreatedBy uint      `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}
