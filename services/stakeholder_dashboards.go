package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
	"time"
)

type publishedMatchView struct {
	MatchID         uint      `json:"match_id"`
	Headline        string    `json:"headline"`
	Summary         string    `json:"summary"`
	MediaNotes      string    `json:"media_notes,omitempty"`
	HomeName        string    `json:"home_name"`
	AwayName        string    `json:"away_name"`
	Date            time.Time `json:"date"`
	ScoreHome       *int      `json:"score_home"`
	ScoreAway       *int      `json:"score_away"`
	CompetitionName string    `json:"competition_name"`
	PublishedAt     time.Time `json:"published_at"`
}

func publishedMatches(db *gorm.DB, media bool) *gorm.DB {
	fields := "p.match_id,p.headline,p.summary,p.published_at,h.name AS home_name,a.name AS away_name,m.date,m.score_home,m.score_away,l.name AS competition_name"
	if media {
		fields += ",p.media_notes"
	}
	return db.Table("match_publications p").Select(fields).Joins("JOIN matches m ON m.id=p.match_id AND m.deleted_at IS NULL").Joins("JOIN clubs h ON h.id=m.home_club_id AND h.deleted_at IS NULL").Joins("JOIN clubs a ON a.id=m.away_club_id AND a.deleted_at IS NULL").Joins("LEFT JOIN leagues l ON l.id=m.league_id").Where("p.withdrawn_at IS NULL")
}

func StakeholderDashboard(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	audience := c.Params("audience")
	if audience != "fan" && audience != "media" {
		return fiber.ErrNotFound
	}
	if audience == "media" && actor.Role != models.Media && actor.Role != models.AfrigoalsAdmin {
		return fiber.ErrForbidden
	}
	rows := []publishedMatchView{}
	if err := publishedMatches(database.DB, audience == "media").Order("p.published_at DESC,p.id DESC").Limit(100).Scan(&rows).Error; err != nil {
		return academyWriteError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	return c.JSON(fiber.Map{"audience": audience, "matches": rows})
}

func DownloadMediaBrief(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	if actor.Role != models.Media && actor.Role != models.AfrigoalsAdmin {
		return fiber.ErrForbidden
	}
	id, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	var row publishedMatchView
	result := publishedMatches(database.DB, true).Where("p.match_id=?", id).Scan(&row)
	if result.Error != nil {
		return academyWriteError(result.Error)
	}
	if result.RowsAffected == 0 {
		return fiber.ErrNotFound
	}
	if err := database.DB.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "media_brief_downloaded", ResourceType: "match", ResourceID: id, Purpose: "Published journalist brief", Outcome: "allowed"}).Error; err != nil {
		return fiber.ErrInternalServerError
	}
	c.Set("Cache-Control", "private, no-store")
	c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="afrigoals-match-%d.txt"`, id))
	c.Type("txt")
	return c.SendString(fmt.Sprintf("%s\n%s vs %s\n%s | %s\n\n%s\n\nMedia notes\n%s\n\nPublished: %s\n", row.Headline, row.HomeName, row.AwayName, row.Date.Format("2006-01-02"), row.CompetitionName, row.Summary, row.MediaNotes, row.PublishedAt.Format(time.RFC3339)))
}

func PublishMatchBrief(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	id, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	var req struct {
		Headline   string `json:"headline"`
		Summary    string `json:"summary"`
		MediaNotes string `json:"media_notes"`
		Withdraw   bool   `json:"withdraw"`
	}
	if c.BodyParser(&req) != nil {
		return fiber.ErrBadRequest
	}
	if !req.Withdraw && (!academyName(req.Headline) || strings.TrimSpace(req.Summary) == "" || len(req.Summary) > 5000 || len(req.MediaNotes) > 5000) {
		return fiber.NewError(400, "Provide a public headline and summary within the supported limits")
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var match models.Match
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&match, id).Error; err != nil {
			return err
		}
		if actor.Role != models.AfrigoalsAdmin && (match.LeagueID == nil || !middleware.CanManageLeague(actor, *match.LeagueID)) {
			return fiber.ErrForbidden
		}
		if req.Withdraw {
			result := tx.Model(&models.MatchPublication{}).Where("match_id=?", id).Update("withdrawn_at", time.Now().UTC())
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return fiber.ErrNotFound
			}
		} else {
			if match.ScoreHome == nil || match.ScoreAway == nil {
				return fiber.NewError(409, "Confirm the result before publishing")
			}
			var count int64
			if err := tx.Model(&models.MatchReportReview{}).Where("match_id=? AND status IN ?", id, []models.MatchReportReviewStatus{models.ReportReviewApproved, models.ReportReviewDistributed}).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return fiber.NewError(409, "The match report needs approval before its public brief can be published")
			}
			row := models.MatchPublication{MatchID: id, Headline: strings.TrimSpace(req.Headline), Summary: strings.TrimSpace(req.Summary), MediaNotes: strings.TrimSpace(req.MediaNotes), PublishedBy: actor.ID, PublishedAt: time.Now().UTC()}
			if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "match_id"}}, DoUpdates: clause.AssignmentColumns([]string{"headline", "summary", "media_notes", "published_by", "published_at", "withdrawn_at", "updated_at"})}).Create(&row).Error; err != nil {
				return err
			}
		}
		return tx.Create(&models.AccessAudit{ActorID: &actor.ID, Action: "match_publication_updated", ResourceType: "match", ResourceID: id, Purpose: "Explicit fan and journalist publication", Outcome: "allowed"}).Error
	})
	if err != nil {
		return academyWriteError(err)
	}
	return c.JSON(fiber.Map{"published": !req.Withdraw})
}

func CoachDashboard(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	if actor.Role != models.Coach && actor.Role != models.AfrigoalsAdmin {
		return fiber.ErrForbidden
	}
	now := time.Now().UTC()
	teams := []struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}{}
	query := database.DB.Table("clubs c").Select("c.id,c.name").Where("c.deleted_at IS NULL")
	if actor.Role != models.AfrigoalsAdmin {
		query = query.Where("c.id IN (SELECT club_id FROM role_grants WHERE user_id=? AND role='coach' AND revoked_at IS NULL AND starts_at<=? AND (ends_at IS NULL OR ends_at>?) ) OR c.organisation_id IN (SELECT organisation_id FROM role_grants WHERE user_id=? AND role='coach' AND revoked_at IS NULL AND starts_at<=? AND (ends_at IS NULL OR ends_at>?))", actor.ID, now, now, actor.ID, now, now)
	}
	if err := query.Order("c.name,c.id").Limit(200).Scan(&teams).Error; err != nil {
		return academyWriteError(err)
	}
	ids := []uint{}
	for _, team := range teams {
		ids = append(ids, team.ID)
	}
	reports := []struct {
		MatchID         uint      `json:"match_id"`
		ClubID          uint      `json:"club_id"`
		TeamName        string    `json:"team_name"`
		Opponent        string    `json:"opponent"`
		Date            time.Time `json:"date"`
		Summary         string    `json:"summary"`
		Recommendations string    `json:"recommendations"`
	}{}
	if len(ids) > 0 {
		if err := database.DB.Table("team_match_reports r").Select("r.match_id,r.club_id,c.name AS team_name,CASE WHEN m.home_club_id=r.club_id THEN a.name ELSE h.name END AS opponent,m.date,r.summary,r.recommendations").Joins("JOIN matches m ON m.id=r.match_id AND m.deleted_at IS NULL").Joins("JOIN clubs c ON c.id=r.club_id").Joins("JOIN clubs h ON h.id=m.home_club_id").Joins("JOIN clubs a ON a.id=m.away_club_id").Where("r.club_id IN ? AND r.status='distributed'", ids).Order("m.date DESC,r.id DESC").Limit(100).Scan(&reports).Error; err != nil {
			return academyWriteError(err)
		}
	}
	c.Set("Cache-Control", "private, no-store")
	return c.JSON(fiber.Map{"teams": teams, "reports": reports})
}
