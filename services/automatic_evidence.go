package services

import (
	"afrigoals.com/database"
	"afrigoals.com/internal/football"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"context"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"log"
	"math"
	"time"
)

type EvidenceJob struct {
	ID        uint    `json:"id"`
	MatchID   uint    `json:"match_id"`
	VideoID   uint    `json:"video_id"`
	ClipID    *uint   `json:"clip_id"`
	StartTime float64 `json:"start_time"`
	EndTime   float64 `json:"end_time"`
	Status    string  `json:"status"`
	Attempts  int     `json:"attempts"`
	CreatedBy uint    `json:"-"`
	LastError string  `json:"last_error"`
}

func queueAutomaticEvidence(tx *gorm.DB, event models.AnalysisEvent) error {
	// Detach corrected evidence before reusing a queued/ready covering window.
	if err := tx.Exec("DELETE FROM evidence_event_links WHERE event_id=?", event.ID).Error; err != nil {
		return err
	}
	if event.VideoID == nil {
		return nil
	}
	var video models.Video
	if err := tx.First(&video, *event.VideoID).Error; err != nil {
		return err
	}
	duration := 0.0
	if video.DurationSec != nil {
		duration = float64(*video.DurationSec)
	}
	var match models.Match
	if err := tx.First(&match, event.MatchID).Error; err != nil {
		return err
	}
	geometry, _ := eventGeometry(event, matchDefinitions(match))
	progressive := geometry.ProgressivePass != nil && *geometry.ProgressivePass
	start, end := football.EvidenceWindow(event.Type, event.TimestampSeconds, duration, progressive)
	if end <= start {
		return fiber.NewError(400, "Event is outside the video duration")
	}
	var job EvidenceJob
	// Debounce overlapping queued actions; a ready clip is reused only if it covers
	// the entire requested window. Processing jobs are immutable until completed.
	result := tx.Raw(`SELECT * FROM evidence_jobs WHERE match_id=? AND video_id=? AND ((status='QUEUED' AND start_time<=? AND end_time>=?) OR (status='READY' AND start_time<=? AND end_time>=?)) ORDER BY CASE WHEN status='READY' THEN 0 ELSE 1 END,id LIMIT 1 FOR UPDATE`, event.MatchID, *event.VideoID, end, start, start, end).Scan(&job)
	if result.Error != nil {
		return result.Error
	}
	if job.ID == 0 {
		if err := tx.Raw(`INSERT INTO evidence_jobs(match_id,video_id,start_time,end_time,created_by,available_at) VALUES(?,?,?,?,?,now()+interval '8 seconds') RETURNING *`, event.MatchID, *event.VideoID, start, end, event.CreatedBy).Scan(&job).Error; err != nil {
			return err
		}
	} else if job.Status == "QUEUED" {
		if err := tx.Exec(`UPDATE evidence_jobs SET start_time=LEAST(start_time,?),end_time=GREATEST(end_time,?),available_at=now()+interval '8 seconds',updated_at=now() WHERE id=?`, start, end, job.ID).Error; err != nil {
			return err
		}
	}
	return tx.Exec("INSERT INTO evidence_event_links(event_id,job_id,event_revision) VALUES(?,?,?)", event.ID, job.ID, event.Revision).Error
}

// One worker per process; PostgreSQL SKIP LOCKED supports multiple API instances.
// Leases recover jobs interrupted by a server restart; retries use bounded backoff.
func StartAutomaticEvidenceWorker(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if !database.DB.Migrator().HasTable("evidence_jobs") {
					continue
				}
				if err := processEvidenceJob(ctx); err != nil {
					log.Printf("automatic_evidence: %v", err)
				}
			}
		}
	}()
}

var cutAutomaticEvidence = cutClipToR2Key

func processEvidenceJob(ctx context.Context) error {
	var job EvidenceJob
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE evidence_jobs SET status=CASE WHEN attempts>=3 THEN 'FAILED' ELSE 'QUEUED' END,available_at=now(),last_error='Worker lease expired' WHERE status='PROCESSING' AND lease_until<now()`).Error; err != nil {
			return err
		}
		return tx.Raw(`UPDATE evidence_jobs SET status='PROCESSING',attempts=attempts+1,lease_until=now()+interval '30 minutes',updated_at=now() WHERE id=(SELECT j.id FROM evidence_jobs j WHERE status='QUEUED' AND available_at<=now() AND EXISTS(SELECT 1 FROM evidence_event_links l WHERE l.job_id=j.id) ORDER BY available_at,id FOR UPDATE SKIP LOCKED LIMIT 1) RETURNING *`).Scan(&job).Error
	})
	if err != nil || job.ID == 0 {
		return err
	}
	var video models.Video
	err = database.DB.First(&video, job.VideoID).Error
	var objectKey, url string
	if err == nil {
		source := video.URL
		if video.VideoURL != nil && *video.VideoURL != "" {
			source = *video.VideoURL
		}
		cutCtx, cancel := context.WithTimeout(ctx, 25*time.Minute)
		objectKey, url, err = cutAutomaticEvidence(cutCtx, fmt.Sprintf("matches/%d/clips/automatic/job_%d_attempt_%d.mp4", job.MatchID, job.ID, job.Attempts), source, int(math.Floor(job.StartTime)), int(math.Ceil(job.EndTime)-math.Floor(job.StartTime)))
		cancel()
	}
	if err != nil {
		message := err.Error()
		if len(message) > 1000 {
			message = message[:1000]
		}
		status := "QUEUED"
		if job.Attempts >= 3 {
			status = "FAILED"
		}
		return database.DB.Exec(`UPDATE evidence_jobs SET status=?,last_error=?,available_at=now()+(? * interval '1 second'),lease_until=NULL,updated_at=now() WHERE id=? AND status='PROCESSING' AND attempts=?`, status, message, job.Attempts*30, job.ID, job.Attempts).Error
	}
	return database.DB.Transaction(func(tx *gorm.DB) error {
		var active int64
		if err := tx.Table("evidence_jobs").Where("id=? AND status='PROCESSING' AND attempts=?", job.ID, job.Attempts).Count(&active).Error; err != nil {
			return err
		}
		if active == 0 {
			return nil
		}
		end := int(math.Ceil(job.EndTime))
		clip := models.Clip{MatchID: job.MatchID, VideoID: &job.VideoID, Title: fmt.Sprintf("Automatic evidence %d", job.ID), StartSec: int(math.Floor(job.StartTime)), EndSec: &end, ClipURL: &url, ObjectKey: &objectKey, Status: "completed", CreatedBy: job.CreatedBy}
		if err := tx.Create(&clip).Error; err != nil {
			return err
		}
		return tx.Exec("UPDATE evidence_jobs SET status='READY',clip_id=?,lease_until=NULL,last_error='',updated_at=now() WHERE id=? AND status='PROCESSING' AND attempts=?", clip.ID, job.ID, job.Attempts).Error
	})
}
func GetAutomaticEvidence(c *fiber.Ctx) error {
	matchID, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	id, err := academyID(c, "id")
	if err != nil {
		return err
	}
	var event models.AnalysisEvent
	if err := behaviourTeamScope(c, database.DB.Where("match_id=? AND id=?", matchID, id)).First(&event).Error; err != nil {
		return fiber.ErrNotFound
	}
	var result struct {
		EvidenceJob
		FileURL *string `json:"file_url"`
	}
	if err := database.DB.Raw(`SELECT j.*,c.clip_url AS file_url FROM evidence_event_links l JOIN evidence_jobs j ON j.id=l.job_id LEFT JOIN clips c ON c.id=j.clip_id WHERE l.event_id=? AND l.event_revision=?`, event.ID, event.Revision).Scan(&result).Error; err != nil {
		return captureWriteError(err)
	}
	c.Set("Cache-Control", "private, no-store")
	return c.JSON(fiber.Map{"data": result})
}
func RegenerateAutomaticEvidence(c *fiber.Ctx) error {
	actor, err := middleware.GetUserFromContext(c)
	if err != nil {
		return fiber.ErrUnauthorized
	}
	matchID, err := academyID(c, "match_id")
	if err != nil {
		return err
	}
	id, err := academyID(c, "id")
	if err != nil {
		return err
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var match models.Match
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&match, matchID).Error; err != nil {
			return err
		}
		if !middleware.CanAnalyseMatch(actor, &match) {
			return fiber.ErrForbidden
		}
		var event models.AnalysisEvent
		if err := tx.Where("match_id=? AND id=?", matchID, id).First(&event).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE evidence_jobs SET status='QUEUED',attempts=0,available_at=now() WHERE status='FAILED' AND id IN (SELECT job_id FROM evidence_event_links WHERE event_id=?)`, id).Error; err != nil {
			return err
		}
		return queueAutomaticEvidence(tx, event)
	})
	if err != nil {
		return captureWriteError(err)
	}
	return c.Status(202).JSON(fiber.Map{"success": true})
}
