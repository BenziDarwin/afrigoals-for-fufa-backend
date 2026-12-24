package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"math"
	"time"
)

func aiPassContext(c *fiber.Ctx) (*models.User, uint, error) {
	actor, e := middleware.GetUserFromContext(c)
	if e != nil {
		return nil, 0, fiber.ErrUnauthorized
	}
	id, e := academyID(c, "match_id")
	if e != nil {
		return nil, 0, e
	}
	var m models.Match
	if e = database.DB.First(&m, id).Error; e != nil {
		return nil, 0, captureWriteError(e)
	}
	if !middleware.CanAnalyseMatch(actor, &m) {
		return nil, 0, fiber.ErrForbidden
	}
	return actor, id, nil
}
func aiPassError(err error) error { return captureWriteError(err) }
func ListAIPassCandidates(c *fiber.Ctx) error {
	_, matchID, err := aiPassContext(c)
	if err != nil {
		return err
	}
	var rows []models.AIPassCandidate
	query := database.DB.Where("match_id=?", matchID)
	if id := c.Query("video_id"); id != "" {
		query = query.Where("video_id=?", id)
	}
	if err := query.Order("id DESC").Limit(500).Find(&rows).Error; err != nil {
		return aiPassError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	return c.JSON(fiber.Map{"data": rows})
}
func ImportAIPassCandidates(c *fiber.Ctx) error {
	_, matchID, err := aiPassContext(c)
	if err != nil {
		return err
	}
	var request struct {
		JobID string `json:"job_id"`
	}
	if c.BodyParser(&request) != nil || request.JobID == "" {
		return fiber.ErrBadRequest
	}
	var job models.VideoAnalysisJob
	if err := database.DB.Where("match_id=? AND job_id=?", matchID, request.JobID).First(&job).Error; err != nil {
		return captureWriteError(err)
	}
	if job.VideoID == nil || job.Status != models.JobCompleted {
		return fiber.NewError(409, "Complete and refresh the video analysis job first")
	}
	var video models.Video
	if err := database.DB.Where("id=? AND match_id=?", *job.VideoID, matchID).First(&video).Error; err != nil {
		return fiber.ErrNotFound
	}
	var result struct {
		PassProposals *struct {
			Version    string         `json:"version"`
			Candidates []models.JSONB `json:"candidates"`
			// Quality counts explain an empty result: usable_ball_frames is 0 when
			// the pitch calibration never produced ball positions.
			Quality models.JSONB `json:"quality"`
		} `json:"pass_proposals"`
		Events []models.JSONB `json:"events"`
	}
	if json.Unmarshal([]byte(job.ResultJSON), &result) != nil {
		return fiber.NewError(409, "Fetch the analysis result first")
	}
	proposals := []models.JSONB{}
	if result.PassProposals != nil {
		if result.PassProposals.Version != "pass-review-v1" {
			return fiber.NewError(409, "Unsupported pass proposal format")
		}
		proposals = result.PassProposals.Candidates
	} else {
		// Historical jobs can supply time/track suggestions only. Never invent locations.
		for index, event := range result.Events {
			if event["type"] == "pass" {
				proposals = append(proposals, models.JSONB{"candidate_key": fmt.Sprintf("legacy-pass-%d", index), "timestamp_seconds": event["t"], "actor_track_id": event["from_tid"], "receiver_track_id": event["to_tid"], "detected_team": event["team_id"], "outcome": "SUCCESSFUL", "coordinate_basis": "missing_legacy_coordinates", "requires_review": true})
			}
		}
	}
	if len(proposals) > 10000 {
		return fiber.NewError(422, "Too many proposals; analyse shorter sections")
	}
	added := int64(0)
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		for _, p := range proposals {
			key, ok := p["candidate_key"].(string)
			timestamp, valid := p["timestamp_seconds"].(float64)
			if !ok || key == "" || len(key) > 160 || !valid || math.IsNaN(timestamp) || math.IsInf(timestamp, 0) || timestamp < 0 {
				return fiber.NewError(422, "AI returned an invalid pass proposal")
			}
			if video.DurationSec != nil && timestamp > float64(*video.DurationSec)+1 {
				return fiber.NewError(422, "AI proposal lies outside its source video")
			}
			coordinates := 0
			for _, key := range []string{"start_x", "start_y", "end_x", "end_y"} {
				if value, exists := p[key]; exists && value != nil {
					n, ok := value.(float64)
					if !ok || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 100 {
						return fiber.NewError(422, "Invalid AI pitch coordinates")
					}
					coordinates++
				}
			}
			if coordinates != 0 && coordinates != 4 {
				return fiber.NewError(422, "Incomplete AI pitch coordinates")
			}
			var confidence *float64
			if n, ok := p["confidence"].(float64); ok {
				if n < 0 || n > 1 || math.IsNaN(n) || math.IsInf(n, 0) {
					return fiber.ErrUnprocessableEntity
				}
				confidence = &n
			}
			candidate := models.AIPassCandidate{MatchID: matchID, VideoID: *job.VideoID, JobID: job.ID, CandidateKey: key, Proposal: p, Confidence: confidence, Status: "PENDING", Revision: 1}
			saved := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "job_id"}, {Name: "candidate_key"}}, DoNothing: true}).Create(&candidate)
			if saved.Error != nil {
				return saved.Error
			}
			added += saved.RowsAffected
		}
		return nil
	})
	if err != nil {
		return aiPassError(err)
	}
	var quality any
	if result.PassProposals != nil {
		quality = result.PassProposals.Quality
	}
	return c.JSON(fiber.Map{"imported": added, "proposed": len(proposals), "legacy": result.PassProposals == nil, "quality": quality})
}
func ConfirmAIPassCandidate(c *fiber.Ctx) error {
	if _, _, err := aiPassContext(c); err != nil {
		return err
	}
	id, err := academyID(c, "candidate_id")
	if err != nil {
		return err
	}
	c.Locals("ai_pass_candidate_id", id)
	return SaveStructuredAnalysisEvent(c)
}
func RejectAIPassCandidate(c *fiber.Ctx) error {
	actor, matchID, err := aiPassContext(c)
	if err != nil {
		return err
	}
	id, err := academyID(c, "candidate_id")
	if err != nil {
		return err
	}
	var request struct {
		ExpectedRevision int    `json:"expected_candidate_revision"`
		Notes            string `json:"notes"`
	}
	if c.BodyParser(&request) != nil || len(request.Notes) > 2000 {
		return fiber.ErrBadRequest
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var candidate models.AIPassCandidate
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("match_id=? AND id=?", matchID, id).First(&candidate).Error; err != nil {
			return err
		}
		if candidate.Status != "PENDING" || candidate.Revision != request.ExpectedRevision {
			return fiber.NewError(409, "This suggestion has already changed. Refresh the queue")
		}
		return tx.Model(&candidate).Updates(map[string]any{"status": "REJECTED", "revision": candidate.Revision + 1, "reviewed_by": actor.ID, "reviewed_at": time.Now(), "review_notes": request.Notes}).Error
	})
	if err != nil {
		return aiPassError(err)
	}
	return c.JSON(fiber.Map{"success": true})
}
