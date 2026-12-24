package services

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestVisionPrototypeRejectsInvalidRequestBeforeReadingDatabase(t *testing.T) {
	for _, body := range []string{`{"analysis_mode":"full_match"}`, `{"analysis_mode":"vision_01","start_seconds":-1}`, `{"analysis_mode":"vision_01","start_seconds":86401}`, `{"analysis_mode":"vision_01","start_seconds":1.5}`, `{`} {
		app := fiber.New()
		app.Post("/matches/:match_id/videos/:video_id", AnalyzeStoredMatchVideoWithModels)
		req := httptest.NewRequest(http.MethodPost, "/matches/19/videos/1", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		response, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != 400 {
			t.Fatalf("body %s: got %d", body, response.StatusCode)
		}
	}
}

func TestVisionPrototypeUploadPreservesModeAndSourceOffset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		defer r.MultipartForm.RemoveAll()
		if r.FormValue("analysis_mode") != "vision_01" || r.FormValue("source_start_seconds") != "120" || r.FormValue("match_id") != "19" || r.FormValue("video_id") != "3" {
			t.Errorf("unexpected model request fields: %v", r.MultipartForm.Value)
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		defer file.Close()
		data, _ := io.ReadAll(file)
		if string(data) != "short-clip" {
			t.Error("clip was altered")
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"job_id":"vision-test","status":"queued"}`)
	}))
	defer server.Close()
	t.Setenv("MODEL_SERVER_UPLOAD_URL", server.URL)
	path := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(path, []byte("short-clip"), 0600); err != nil {
		t.Fatal(err)
	}
	result, _, _, err := uploadLocalVideoToModel(19, 1, "clip.mp4", path, modelUploadExtras{AnalysisMode: "vision_01", SourceStartSeconds: 120, VideoID: 3})
	if err != nil {
		t.Fatal(err)
	}
	if result.JobID != "vision-test" {
		t.Fatalf("unexpected job: %+v", result)
	}
}

func TestVisionArtifactFailureDistinguishesUpgradeMissingJobAndMissingArtifact(t *testing.T) {
	for _, item := range []struct {
		status int
		body   string
		want   int
		code   string
	}{
		{404, `{"detail":"Not Found"}`, 503, "VISION_WORKER_UPGRADE_REQUIRED"},
		{404, `{"detail":"Job not found"}`, 410, "VISION_JOB_NOT_FOUND"},
		{409, `{"detail":"Run a Vision 0.1 short-clip job first"}`, 409, "VISION_REPLAY_UNAVAILABLE"},
	} {
		status, failure := visionArtifactFailure(item.status, []byte(item.body))
		if status != item.want || failure["code"] != item.code {
			t.Fatalf("got %d %v, want %d %s", status, failure, item.want, item.code)
		}
	}
	if _, failure := visionArtifactFailure(200, []byte(`{"frames":[]}`)); failure != nil {
		t.Fatal("successful replay was changed")
	}
}
