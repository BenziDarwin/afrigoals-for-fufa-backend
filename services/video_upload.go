// services/video_upload.go
package services

import (
	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxClipsPerBatch = 10

var clipCutSemaphore = make(chan struct{}, maxClipsPerBatch)

/*
===========================================================
EXISTING SMALL-UPLOAD ENDPOINT (kept as-is)
===========================================================
*/

func UploadMatchVideo(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	matchID := c.Params("match_id")
	matchIDUint := mustParseUint(matchID)

	// ✅ prevent match_id=0 issues
	if matchIDUint == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid match_id",
		})
	}

	file, err := c.FormFile("video")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Video file is required",
		})
	}

	// Create uploads directory if it doesn't exist
	uploadDir := "./uploads/videos"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create upload directory",
		})
	}

	// Generate unique filenames
	timestamp := time.Now().Unix()
	ext := filepath.Ext(file.Filename)
	if strings.TrimSpace(ext) == "" {
		ext = ".mp4"
	}

	// ✅ Save original first (kept briefly for transcoding)
	originalFilenameOnDisk := fmt.Sprintf("match_%s_%d_original%s", matchID, timestamp, ext)
	originalSavePath := filepath.Join(uploadDir, originalFilenameOnDisk)

	// ✅ Final transcoded file name (browser-safe MP4)
	finalFilename := fmt.Sprintf("match_%s_%d.mp4", matchID, timestamp)
	finalSavePath := filepath.Join(uploadDir, finalFilename)

	// Streaming save original upload
	src, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to open video file",
		})
	}
	defer src.Close()

	dst, err := os.Create(originalSavePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create destination file",
		})
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		_ = os.Remove(originalSavePath)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save video file",
		})
	}

	// ✅ IMPORTANT: Transcode to H.264/AAC + faststart for browser playback/seek
	if err := ffmpegTranscodeToH264Faststart(originalSavePath, finalSavePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "ffmpeg transcode failed",
			"details": err.Error(),
		})
	}

	// Optional: delete original to save space
	_ = os.Remove(originalSavePath)

	// Create relative URL for serving (served by /uploads static)
	videoURL := "/uploads/videos/" + finalFilename
	originalFilename := file.Filename

	// Create video record (KEEPING your existing models.Video)
	video := models.Video{
		MatchID:          matchIDUint,
		Title:            originalFilename,
		Provider:         models.VideoProviderUpload,
		URL:              videoURL,
		OriginalFilename: &originalFilename,
		VideoURL:         &videoURL,
		CreatedBy:        user.ID,
	}

	if err := database.DB.Create(&video).Error; err != nil {
		_ = os.Remove(finalSavePath)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create video record",
		})
	}

	// ALSO create MatchVideo record (best-effort; does not fail request)
	matchVideo := models.MatchVideo{
		MatchID:          matchIDUint,
		OriginalFilename: originalFilename,
		VideoURL:         videoURL,
		UploadedBy:       &user.ID,
	}
	_ = database.DB.Create(&matchVideo).Error

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"video":       video,
			"match_video": matchVideo,
		},
	})
}

/*
===========================================================
NEW: LARGE-UPLOAD (CHUNKED) ENDPOINTS
===========================================================

Routes you should add (under analystMatchesWrite):
  POST   /videos/upload/init                    -> InitMatchVideoUpload
  PUT    /videos/upload/:upload_id/chunk?index=  -> UploadMatchVideoChunk
  GET    /videos/upload/:upload_id/progress      -> GetUploadProgress        (MISSING BEFORE)
  POST   /videos/upload/:upload_id/complete      -> CompleteMatchVideoUpload
  DELETE /videos/upload/:upload_id/cancel        -> CancelMatchVideoUpload   (MISSING BEFORE)

Optional server maintenance:
  Call CleanupStaleUploads() on startup or via cron.

Notes:
  - Chunk size must be <= your Fiber BodyLimit.
  - Chunk endpoint uses raw bytes (application/octet-stream).
*/

const (
	DefaultChunkSizeBytes = int64(50 * 1024 * 1024)  // 50MB
	MaxChunkSizeBytes     = int64(200 * 1024 * 1024) // 200MB safety cap
)

func InitMatchVideoUpload(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	matchIDUint := mustParseUint(c.Params("match_id"))
	if matchIDUint == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid match_id"})
	}

	var req struct {
		Filename  string `json:"filename"`
		TotalSize int64  `json:"total_size"`
		ChunkSize int64  `json:"chunk_size"` // optional
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	req.Filename = strings.TrimSpace(req.Filename)
	if req.Filename == "" || req.TotalSize <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "filename and total_size are required"})
	}

	chunkSize := req.ChunkSize
	if chunkSize <= 0 {
		chunkSize = DefaultChunkSizeBytes
	}
	if chunkSize > MaxChunkSizeBytes {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fmt.Sprintf("chunk_size too large (max %d bytes)", MaxChunkSizeBytes),
		})
	}

	totalChunks := int((req.TotalSize + chunkSize - 1) / chunkSize)
	if totalChunks <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid chunk calculation"})
	}

	sess := models.UploadSession{
		MatchID:     matchIDUint,
		CreatedBy:   user.ID,
		Filename:    req.Filename,
		TotalSize:   req.TotalSize,
		ChunkSize:   chunkSize,
		TotalChunks: totalChunks,
		Status:      models.UploadStatusUploading,
	}

	if err := database.DB.Create(&sess).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create upload session"})
	}

	// create temp dir: ./uploads/videos/tmp/<upload_id>/
	dir := uploadTempDir(sess.ID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		_ = database.DB.Delete(&sess).Error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create temp dir"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"upload_id":    sess.ID,
			"match_id":     sess.MatchID,
			"chunk_size":   sess.ChunkSize,
			"total_chunks": sess.TotalChunks,
		},
	})
}

// Upload chunk as raw body
// PUT /videos/upload/:upload_id/chunk?index=N
// Headers (optional): X-Chunk-SHA256: <hex sha256 of body>
func UploadMatchVideoChunk(c *fiber.Ctx) error {
	_, err := middleware.GetUserFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	uploadID := mustParseUint(c.Params("upload_id"))
	if uploadID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid upload_id"})
	}

	idx, err := strconv.Atoi(c.Query("index"))
	if err != nil || idx < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid chunk index"})
	}

	var sess models.UploadSession
	if err := database.DB.First(&sess, uploadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Upload session not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
	}

	if sess.Status != models.UploadStatusUploading {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Upload session not in uploading state"})
	}
	if idx >= sess.TotalChunks {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Chunk index out of range"})
	}

	body := c.Body()
	if len(body) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Empty chunk body"})
	}
	if int64(len(body)) > sess.ChunkSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Chunk exceeds chunk_size"})
	}

	// optional checksum
	expected := strings.TrimSpace(c.Get("X-Chunk-SHA256"))
	if expected != "" {
		sum := sha256.Sum256(body)
		got := hex.EncodeToString(sum[:])
		if !strings.EqualFold(got, expected) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Chunk checksum mismatch"})
		}
	}

	dir := uploadTempDir(sess.ID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to create temp dir",
			"details": err.Error(),
			"dir":     dir,
		})
	}

	chunkPath := filepath.Join(dir, chunkFilename(idx))

	if err := os.WriteFile(chunkPath, body, 0644); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to write chunk",
			"details": err.Error(),
			"path":    chunkPath,
			"len":     len(body),
		})
	}

	_ = database.DB.Model(&sess).Update("updated_at", time.Now()).Error

	return c.JSON(fiber.Map{"success": true})
}

// ✅ ADDED (missing API #1): Get upload progress
// GET /videos/upload/:upload_id/progress
// ✅ Get upload progress
// GET /videos/upload/:upload_id/progress
func GetUploadProgress(c *fiber.Ctx) error {
	_, err := middleware.GetUserFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	uploadID := mustParseUint(c.Params("upload_id"))
	if uploadID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid upload_id"})
	}

	var sess models.UploadSession
	if err := database.DB.First(&sess, uploadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Upload session not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
	}

	// scan chunk dir
	dir := uploadTempDir(sess.ID)
	uploadedChunks := make([]int, 0, sess.TotalChunks)

	for i := 0; i < sess.TotalChunks; i++ {
		chunkPath := filepath.Join(dir, chunkFilename(i))
		if _, err := os.Stat(chunkPath); err == nil {
			uploadedChunks = append(uploadedChunks, i)
		}
	}

	progress := 0.0
	if sess.TotalChunks > 0 {
		progress = float64(len(uploadedChunks)) / float64(sess.TotalChunks) * 100.0
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"upload_id":       sess.ID,
			"status":          sess.Status,
			"total_chunks":    sess.TotalChunks,
			"uploaded_chunks": uploadedChunks,
			"uploaded_count":  len(uploadedChunks),
			"progress":        progress,
			"error_msg":       sess.ErrorMsg,
		},
	})
}

func CompleteMatchVideoUpload(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	uploadID := mustParseUint(c.Params("upload_id"))
	if uploadID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid upload_id"})
	}

	var sess models.UploadSession
	if err := database.DB.First(&sess, uploadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Upload session not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
	}

	if sess.Status != models.UploadStatusUploading {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Upload session not in uploading state"})
	}

	_ = database.DB.Model(&sess).Update("status", models.UploadStatusAssembling).Error

	dir := uploadTempDir(sess.ID)

	// verify chunks exist
	for i := 0; i < sess.TotalChunks; i++ {
		p := filepath.Join(dir, chunkFilename(i))
		if _, err := os.Stat(p); err != nil {
			msg := fmt.Sprintf("missing chunk %d", i)
			_ = database.DB.Model(&sess).Updates(map[string]any{
				"status":    models.UploadStatusFailed,
				"error_msg": msg,
			}).Error
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": msg})
		}
	}

	uploadDir := "./uploads/videos"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		_ = database.DB.Model(&sess).Updates(map[string]any{
			"status":    models.UploadStatusFailed,
			"error_msg": "failed to create upload dir",
		}).Error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create upload directory"})
	}

	timestamp := time.Now().Unix()
	finalFilename := fmt.Sprintf("match_%d_%d.mp4", sess.MatchID, timestamp)
	finalSavePath := filepath.Join(uploadDir, finalFilename)

	out, err := os.Create(finalSavePath)
	if err != nil {
		_ = database.DB.Model(&sess).Updates(map[string]any{
			"status":    models.UploadStatusFailed,
			"error_msg": "failed to create final file",
		}).Error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create destination file"})
	}
	defer out.Close()

	var written int64
	for i := 0; i < sess.TotalChunks; i++ {
		p := filepath.Join(dir, chunkFilename(i))
		in, err := os.Open(p)
		if err != nil {
			_ = os.Remove(finalSavePath)
			_ = database.DB.Model(&sess).Updates(map[string]any{
				"status":    models.UploadStatusFailed,
				"error_msg": fmt.Sprintf("failed to open chunk %d", i),
			}).Error
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open chunk"})
		}

		n, err := io.Copy(out, in)
		in.Close()
		if err != nil {
			_ = os.Remove(finalSavePath)
			_ = database.DB.Model(&sess).Updates(map[string]any{
				"status":    models.UploadStatusFailed,
				"error_msg": fmt.Sprintf("failed to assemble chunk %d", i),
			}).Error
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to assemble file"})
		}
		written += n
	}

	// optional size check (non-fatal)
	if sess.TotalSize > 0 && written != sess.TotalSize {
		msg := fmt.Sprintf("size mismatch: expected %d, got %d", sess.TotalSize, written)
		_ = database.DB.Model(&sess).Update("error_msg", msg).Error
	}

	// cleanup chunks
	_ = os.RemoveAll(dir)

	// Create relative URL for serving
	videoURL := "/uploads/videos/" + finalFilename
	originalFilename := sess.Filename

	video := models.Video{
		MatchID:          sess.MatchID,
		Title:            originalFilename,
		Provider:         models.VideoProviderUpload,
		URL:              videoURL,
		OriginalFilename: &originalFilename,
		VideoURL:         &videoURL,
		CreatedBy:        user.ID,
	}

	if err := database.DB.Create(&video).Error; err != nil {
		_ = os.Remove(finalSavePath)
		_ = database.DB.Model(&sess).Updates(map[string]any{
			"status":    models.UploadStatusFailed,
			"error_msg": "failed to create video record",
		}).Error
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create video record"})
	}

	matchVideo := models.MatchVideo{
		MatchID:          sess.MatchID,
		OriginalFilename: originalFilename,
		VideoURL:         videoURL,
		UploadedBy:       &user.ID,
	}
	_ = database.DB.Create(&matchVideo).Error

	finalPath := finalSavePath
	_ = database.DB.Model(&sess).Updates(map[string]any{
		"status":     models.UploadStatusComplete,
		"final_path": &finalPath,
	}).Error

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"video":       video,
			"match_video": matchVideo,
		},
	})
}

// ✅ ADDED (missing API #2): Cancel upload + cleanup temp chunks
// DELETE /videos/upload/:upload_id/cancel
func CancelMatchVideoUpload(c *fiber.Ctx) error {
	_, err := middleware.GetUserFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	uploadID := mustParseUint(c.Params("upload_id"))
	if uploadID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid upload_id"})
	}

	var sess models.UploadSession
	if err := database.DB.First(&sess, uploadID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Upload session not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
	}

	// delete temp dir (best-effort)
	_ = os.RemoveAll(uploadTempDir(sess.ID))

	// mark cancelled/failed (depending on what statuses you have)
	// If you don't have UploadStatusCancelled, keep it "failed".
	newStatus := models.UploadStatusFailed
	if sess.Status == models.UploadStatusComplete {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Upload already completed"})
	}

	_ = database.DB.Model(&sess).Updates(map[string]any{
		"status":    newStatus,
		"error_msg": "cancelled by user",
	}).Error

	return c.JSON(fiber.Map{"success": true, "message": "Upload cancelled"})
}

/*
===========================================================
EXISTING DELETE + CLIP SERVICES (kept as-is)
===========================================================
*/

func DeleteMatchVideo(c *fiber.Ctx) error {
	matchID := c.Params("match_id")
	videoID := c.Params("video_id")

	// Load video first so we can delete physical file too
	var video models.Video
	if err := database.DB.Where("match_id = ? AND id = ?", matchID, videoID).First(&video).Error; err == nil {
		// Try delete physical file if it is local (/uploads/...)
		var url string
		if video.VideoURL != nil && *video.VideoURL != "" {
			url = *video.VideoURL
		} else if video.URL != "" {
			url = video.URL
		}

		if url != "" {
			if localPath, ok := uploadsURLToLocalPath(url); ok {
				_ = os.Remove(localPath)
			}
		}
	}

	// KEEPING your delete logic
	result := database.DB.Where("match_id = ? AND id = ?", matchID, videoID).Delete(&models.Video{})
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete video",
		})
	}

	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Video not found",
		})
	}

	// Also delete from MatchVideo table (best-effort)
	_ = database.DB.Where("match_id = ? AND id = ?", matchID, videoID).Delete(&models.MatchVideo{}).Error

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Video deleted",
	})
}

// DeleteMatchClip removes an analyst-generated clip. Clips have no DB row -
// the R2 object at matches/<match_id>/clips/event_<event_id>.mp4 is the only
// record of them, keyed by event_id (the route's :clip_id param carries the
// event id, since the frontend always passes back the id it was given by
// ListMatchClips/CutClipByWindow, which is the event id).
func DeleteMatchClip(c *fiber.Ctx) error {
	matchIDUint := mustParseUint(c.Params("match_id"))
	eventIDUint := mustParseUint(c.Params("event_id"))
	if matchIDUint == 0 || eventIDUint == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid match_id or clip_id",
		})
	}

	ctx := context.Background()
	if err := deleteClipFileFromR2(ctx, matchIDUint, eventIDUint); err != nil {
		var notFound *types.NotFound
		var noSuchKey *types.NoSuchKey
		if !errors.As(err, &notFound) && !errors.As(err, &noSuchKey) {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Failed to delete clip",
				"details": err.Error(),
			})
		}
	}

	_ = database.DB.Model(&models.AnalysisEvent{}).
		Where("match_id = ? AND id = ?", matchIDUint, eventIDUint).
		Update("clip_url", nil).Error

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Clip deleted",
	})
}

// CutClipByWindow generates (or returns the existing) clip for one analysis
// event. Clips have no DB row: the R2 object at
// matches/<match_id>/clips/event_<event_id>.mp4 is the only record of them.
// The request blocks until the cut finishes (or fails) - clip cutting is
// already serialized to one-at-a-time via clipCutSemaphore, so there is no
// concurrency to hide behind a background goroutine, and the frontend already
// tracks "generating" purely in local state while this request is in flight.
func CutClipByWindow(c *fiber.Ctx) error {
	_, err := middleware.GetUserFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	matchID := c.Params("match_id")
	matchIDUint := mustParseUint(matchID)
	if matchIDUint == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid match_id",
		})
	}

	var req struct {
		EventID     uint `json:"event_id"`
		PreSeconds  int  `json:"pre_seconds"`
		PostSeconds int  `json:"post_seconds"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.EventID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid event_id",
		})
	}
	if req.PreSeconds < 0 {
		req.PreSeconds = 0
	}
	if req.PostSeconds < 0 {
		req.PostSeconds = 0
	}

	var event models.AnalysisEvent
	if err := database.DB.
		Where("match_id = ? AND id = ?", matchIDUint, req.EventID).
		First(&event).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Event not found",
		})
	}

	ctx := context.Background()

	if exists, clipURL, err := headClipObject(ctx, matchIDUint, req.EventID); err == nil && exists {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"clip":     buildMatchClipResponse(matchIDUint, req.EventID, clipURL, event),
				"existing": true,
				"status":   "completed",
			},
		})
	}

	if event.VideoID == nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": "Event has no linked video",
		})
	}

	var video models.Video
	if err := database.DB.
		Where("match_id = ? AND id = ?", matchIDUint, *event.VideoID).
		First(&video).Error; err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": "Match video not found",
		})
	}

	videoURL := ""
	if video.VideoURL != nil && *video.VideoURL != "" {
		videoURL = *video.VideoURL
	} else {
		videoURL = video.URL
	}
	if strings.TrimSpace(videoURL) == "" {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": "Video URL missing",
		})
	}

	startSec := int(event.TimestampSeconds) - req.PreSeconds
	if startSec < 0 {
		startSec = 0
	}
	endSec := int(event.TimestampSeconds) + req.PostSeconds
	durationSec := endSec - startSec
	if durationSec <= 0 {
		durationSec = 1
	}

	_, clipURL, err := cutClipToR2(ctx, matchIDUint, req.EventID, videoURL, startSec, durationSec)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to generate clip",
			"details": err.Error(),
		})
	}

	event.ClipURL = &clipURL
	_ = database.DB.Save(&event).Error

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"clip":     buildMatchClipResponse(matchIDUint, req.EventID, clipURL, event),
			"existing": false,
			"status":   "completed",
		},
	})
}

// CutClipsByFilter generates clips for every matching analysis event in one
// request. It accepts the same filters as GET /analysis-events, plus:
// event_id=1,2,3, limit=10, pre_seconds=5, post_seconds=10, skip_existing=true.
func CutClipsByFilter(c *fiber.Ctx) error {
	_, err := middleware.GetUserFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	matchIDUint := mustParseUint(c.Params("match_id"))
	if matchIDUint == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid match_id",
		})
	}

	preSeconds, _ := strconv.Atoi(c.Query("pre_seconds", "5"))
	postSeconds, _ := strconv.Atoi(c.Query("post_seconds", "10"))
	limit, _ := strconv.Atoi(c.Query("limit", strconv.Itoa(maxClipsPerBatch)))
	skipExisting := true
	if raw := strings.TrimSpace(c.Query("skip_existing")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			skipExisting = parsed
		}
	}
	if preSeconds < 0 {
		preSeconds = 0
	}
	if postSeconds < 0 {
		postSeconds = 0
	}
	if limit < 1 || limit > maxClipsPerBatch {
		limit = maxClipsPerBatch
	}

	q := database.DB.Where("match_id = ?", matchIDUint)
	q = applyAnalysisEventFilters(c, q)
	if eventIDs := parseUintCSVQuery(c.Query("event_id")); len(eventIDs) > 0 {
		q = q.Where("id IN ?", eventIDs)
	}

	var events []models.AnalysisEvent
	if err := q.Order("timestamp_seconds ASC").Limit(limit).Find(&events).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to load events",
		})
	}
	if len(events) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "No matching events found",
		})
	}

	videoIDs := make([]uint, 0)
	seenVideoIDs := map[uint]bool{}
	for _, event := range events {
		if event.VideoID != nil && *event.VideoID != 0 && !seenVideoIDs[*event.VideoID] {
			seenVideoIDs[*event.VideoID] = true
			videoIDs = append(videoIDs, *event.VideoID)
		}
	}

	videosByID := map[uint]models.Video{}
	if len(videoIDs) > 0 {
		var videos []models.Video
		if err := database.DB.Where("match_id = ? AND id IN ?", matchIDUint, videoIDs).Find(&videos).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to load videos",
			})
		}
		for _, video := range videos {
			videosByID[video.ID] = video
		}
	}

	type batchClipResult struct {
		Index    int       `json:"index"`
		EventID  uint      `json:"event_id"`
		Status   string    `json:"status"`
		Existing bool      `json:"existing"`
		Clip     fiber.Map `json:"clip,omitempty"`
		Error    string    `json:"error,omitempty"`
	}

	results := make([]batchClipResult, len(events))
	var wg sync.WaitGroup
	for index, event := range events {
		index, event := index, event
		results[index] = batchClipResult{Index: index, EventID: event.ID, Status: "pending"}

		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := context.Background()

			if skipExisting {
				if exists, clipURL, err := headClipObject(ctx, matchIDUint, event.ID); err == nil && exists {
					results[index] = batchClipResult{
						Index:    index,
						EventID:  event.ID,
						Status:   "completed",
						Existing: true,
						Clip:     buildMatchClipResponse(matchIDUint, event.ID, clipURL, event),
					}
					return
				}
			}

			if event.VideoID == nil {
				results[index] = batchClipResult{Index: index, EventID: event.ID, Status: "failed", Error: "Event has no linked video"}
				return
			}
			video, ok := videosByID[*event.VideoID]
			if !ok {
				results[index] = batchClipResult{Index: index, EventID: event.ID, Status: "failed", Error: "Match video not found"}
				return
			}

			videoURL := ""
			if video.VideoURL != nil && *video.VideoURL != "" {
				videoURL = *video.VideoURL
			} else {
				videoURL = video.URL
			}
			if strings.TrimSpace(videoURL) == "" {
				results[index] = batchClipResult{Index: index, EventID: event.ID, Status: "failed", Error: "Video URL missing"}
				return
			}

			startSec := int(event.TimestampSeconds) - preSeconds
			if startSec < 0 {
				startSec = 0
			}
			durationSec := int(event.TimestampSeconds) + postSeconds - startSec
			if durationSec <= 0 {
				durationSec = 1
			}

			_, clipURL, err := cutClipToR2(ctx, matchIDUint, event.ID, videoURL, startSec, durationSec)
			if err != nil {
				results[index] = batchClipResult{Index: index, EventID: event.ID, Status: "failed", Error: err.Error()}
				return
			}

			_ = database.DB.Model(&models.AnalysisEvent{}).
				Where("match_id = ? AND id = ?", matchIDUint, event.ID).
				Update("clip_url", clipURL).Error
			event.ClipURL = &clipURL

			results[index] = batchClipResult{
				Index:    index,
				EventID:  event.ID,
				Status:   "completed",
				Existing: false,
				Clip:     buildMatchClipResponse(matchIDUint, event.ID, clipURL, event),
			}
		}()
	}
	wg.Wait()

	completed := 0
	failed := 0
	for _, result := range results {
		if result.Status == "completed" {
			completed++
		} else if result.Status == "failed" {
			failed++
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": failed == 0,
		"data": fiber.Map{
			"results":   results,
			"requested": len(events),
			"completed": completed,
			"failed":    failed,
		},
	})
}

// buildMatchClipResponse shapes a clip as the frontend's MatchClip type
// expects, with id set equal to event_id since that's the clip's real
// identity now that there's no auto-increment DB row.
func buildMatchClipResponse(matchID uint, eventID uint, clipURL string, event models.AnalysisEvent) fiber.Map {
	return fiber.Map{
		"id":         eventID,
		"match_id":   matchID,
		"event_id":   eventID,
		"clip_url":   clipURL,
		"object_key": matchEventClipObjectKey(matchID, eventID),
		"status":     "completed",
		"event": fiber.Map{
			"id":          event.ID,
			"type":        event.Type,
			"player_name": event.PlayerName,
		},
	}
}

// cutClipToR2 downloads the source video (reusing an in-flight download for
// the same URL, see acquireSourceVideo), cuts the requested window with
// ffmpeg, and uploads the result to R2. Actual cutting is bounded by
// clipCutSemaphore so batch requests cannot start unbounded ffmpeg processes.
func cutClipToR2(ctx context.Context, matchID uint, eventID uint, videoURL string, startSec int, durationSec int) (string, string, error) {
	return cutClipToR2Key(ctx, matchEventClipObjectKey(matchID, eventID), videoURL, startSec, durationSec)
}
func cutClipToR2Key(ctx context.Context, key, videoURL string, startSec, durationSec int) (string, string, error) {
	if strings.HasPrefix(videoURL, "/uploads/") {
		videoURL = filepath.Join(".", filepath.FromSlash(strings.TrimPrefix(videoURL, "/")))
	}
	clipsDir := filepath.Join(os.TempDir(), "afrigoals-clips")
	if err := os.MkdirAll(clipsDir, 0755); err != nil {
		return "", "", err
	}

	inputPath, release, err := acquireSourceVideo(videoURL, clipsDir)
	if err != nil {
		return "", "", fmt.Errorf("video download failed: %w", err)
	}
	defer release()

	clipCutSemaphore <- struct{}{}
	defer func() { <-clipCutSemaphore }()

	outputFile, err := os.CreateTemp(clipsDir, "evidence-*.mp4")
	if err != nil {
		return "", "", err
	}
	outputPath := outputFile.Name()
	outputFile.Close()
	defer os.Remove(outputPath)

	if err := ffmpegCutClipToH264Faststart(inputPath, outputPath, startSec, durationSec); err != nil {
		return "", "", err
	}

	objectKey, clipURL, err := uploadClipFileToR2Key(ctx, key, outputPath)
	if err != nil {
		return "", "", fmt.Errorf("R2 upload failed: %w", err)
	}

	return objectKey, clipURL, nil
}

type cachedSourceVideo struct {
	mu       sync.Mutex
	path     string
	ready    bool
	err      error
	refCount int
}

var (
	sourceVideoCacheMu sync.Mutex
	sourceVideoCache   = map[string]*cachedSourceVideo{}
)

// acquireSourceVideo returns a local path to videoURL's content, downloading
// it once and letting every other clip cut for the same URL (e.g. a batch of
// clips from the same match) reuse that download instead of re-fetching the
// entire source video per clip. The caller must invoke the returned release
// func once it's done reading the file.
func acquireSourceVideo(videoURL string, clipsDir string) (string, func(), error) {
	if !strings.HasPrefix(videoURL, "http://") && !strings.HasPrefix(videoURL, "https://") {
		return videoURL, func() {}, nil
	}

	sum := sha256.Sum256([]byte(videoURL))
	key := hex.EncodeToString(sum[:])

	sourceVideoCacheMu.Lock()
	entry, ok := sourceVideoCache[key]
	if !ok {
		entry = &cachedSourceVideo{
			path: filepath.Join(clipsDir, fmt.Sprintf("source_%s.mp4", key)),
		}
		sourceVideoCache[key] = entry
	}
	entry.refCount++
	sourceVideoCacheMu.Unlock()

	release := func() {
		sourceVideoCacheMu.Lock()
		defer sourceVideoCacheMu.Unlock()
		entry.refCount--
		if entry.refCount <= 0 {
			delete(sourceVideoCache, key)
			os.Remove(entry.path)
		}
	}

	entry.mu.Lock()
	if !entry.ready {
		entry.err = downloadVideo(videoURL, entry.path)
		entry.ready = true
	}
	path, downloadErr := entry.path, entry.err
	entry.mu.Unlock()

	if downloadErr != nil {
		release()
		return "", func() {}, downloadErr
	}

	return path, release, nil
}

/*
===========================================================
HELPERS (existing + chunked helpers)
===========================================================
*/

func mustParseUint(s string) uint {
	v, _ := strconv.ParseUint(s, 10, 32)
	return uint(v)
}

func uploadsURLToLocalPath(url string) (string, bool) {
	u := strings.TrimSpace(url)
	if !strings.HasPrefix(u, "/uploads/") {
		return "", false
	}
	rel := strings.TrimPrefix(u, "/")
	return filepath.Clean("./" + filepath.FromSlash(rel)), true
}

func videoURLToClipInput(videoURL string) (string, bool, bool) {
	if localPath, ok := uploadsURLToLocalPath(videoURL); ok {
		return localPath, true, true
	}

	u := strings.TrimSpace(videoURL)
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		return u, false, true
	}

	return "", false, false
}

func uploadTempDir(uploadID uint) string {
	return filepath.Clean(filepath.Join("./uploads/videos/tmp", fmt.Sprintf("%d", uploadID)))
}

func chunkFilename(idx int) string {
	return fmt.Sprintf("chunk_%06d.part", idx)
}

/*
===========================================================
FFMPEG HELPERS (kept as-is)
===========================================================
*/

func ffmpegTranscodeToH264Faststart(inputPath, outputPath string) error {
	_ = os.MkdirAll(filepath.Dir(outputPath), 0755)

	cmd := exec.Command(
		"ffmpeg",
		"-y",
		"-i", inputPath,
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-crf", "23",
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		"-b:a", "128k",
		"-movflags", "+faststart",
		outputPath,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func ffmpegCutClipToH264Faststart(
	inputPath string,
	outputPath string,
	startSec int,
	durationSec int,
) error {

	if startSec < 0 {
		startSec = 0
	}

	if durationSec <= 0 {
		durationSec = 20
	}

	cmd := exec.Command(

		"ffmpeg",

		"-y",

		"-ss",
		strconv.Itoa(startSec),

		"-i",
		inputPath,

		"-t",
		strconv.Itoa(durationSec),

		"-c:v",
		"libx264",

		"-preset",
		"veryfast",

		"-crf",
		"23",

		"-pix_fmt",
		"yuv420p",

		"-c:a",
		"aac",

		"-b:a",
		"128k",

		"-movflags",
		"+faststart",

		outputPath,
	)

	out, err := cmd.CombinedOutput()

	if err != nil {

		return fmt.Errorf(
			"ffmpeg failed: %v\n%s",
			err,
			string(out),
		)

	}

	return nil
}

var _ = bytes.NewBuffer
