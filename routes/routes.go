// routes/routes.go
package routes

import (
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cache"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"afrigoals.com/services"
)

func SetupRoutes(app *fiber.App) {
	// ========================================
	// GLOBAL MIDDLEWARES
	// ========================================
	app.Use(logger.New())

	// Ã¢Å“â€¦ IMPORTANT: Do NOT compress upload endpoints (chunked PUT/POST)
	app.Use(compress.New(compress.Config{
		Next: func(c *fiber.Ctx) bool {
			p := c.Path()
			// Skip compression for chunked upload endpoints
			if strings.Contains(p, "/videos/upload/") {
				return true
			}
			return false
		},
	}))

	app.Use(middleware.CORS())

	// API v1 Group
	api := app.Group("/api/v1")

	// ========================================
	// PUBLIC ROUTES (No Authentication)
	// ========================================

	api.Get("/countries", services.ListCountries)
	api.Get("/public/competitions/:league_id", services.PublicCompetitionOverview)
	api.Get("/public/competitions/:league_id/seasons", services.PublicCompetitionSeasons)
	api.Get("/public/seasons/:season_id", services.PublicCompetitionSeason)
	api.Get("/public/catalog", services.PublicFootballCatalog)
	api.Get("/public/matches", services.PublicFixtures)
	api.Get("/public/matches/:id", services.PublicFixture)
	api.Get("/public/matches/:id/insights", services.PublicMatchInsights)
	api.Get("/public/articles", services.PublicArticles)
	api.Get("/public/articles/:slug", services.PublicArticle)

	api.Get("/registration/competitions", services.RegistrationCatalog)
	api.Get("/registration/competitions/:league_id/teams", services.RegistrationTeams)
	// Authentication Routes
	auth := api.Group("/auth")
	{
		auth.Post("/register", services.RegisterUser)
		auth.Post("/login", services.LoginUser)
		auth.Post("/reset-password", services.ResetPasswordRequest)
		auth.Get("/verify/:token", services.VerifyEmail)
	}

	// ========================================
	// PROTECTED ROUTES (Authentication Required)
	// ========================================

	// Ã¢Å“â€¦ IMPORTANT: Never apply cache middleware to the whole protected API group.
	// It can break PUT/POST uploads (especially chunked binary).
	// Instead, apply cache only to safe GET endpoints/groups.

	// Apply authentication middleware (protected routes)
	api.Use(middleware.AuthMiddleware())

	// Optional: Cache middleware instance for safe GET endpoints only
	getCache := cache.New(cache.Config{
		Expiration:   30 * time.Second,
		CacheControl: true,
		Next: func(c *fiber.Ctx) bool {
			// Only cache GET requests
			return c.Method() != fiber.MethodGet
		},
	})

	// Auth Routes (Authenticated Users)
	authProtected := api.Group("/auth")
	{
		authProtected.Get("/me", services.GetCurrentUser)
		authProtected.Post("/logout", services.LogoutUser)
		authProtected.Post("/refresh", services.RefreshToken)
		authProtected.Post("/change-password", services.ChangePassword)
		authProtected.Put("/profile", services.UpdateProfile)
		authProtected.Get("/validate", services.ValidateToken)
	}

	// ========================================
	// USER ROUTES
	// ========================================
	api.Get("/articles", middleware.AdminOnly(), services.ListArticles)

	users := api.Group("/users")
	{
		users.Get("/:id", services.GetUserByID)
		users.Get("/uuid/:uuid", services.GetUserByUUID)

		moderatorUsers := users.Group("")
		moderatorUsers.Use(middleware.LeagueAdminOrAbove())
		{
			// Ã¢Å“â€¦ safe GET caching
			moderatorUsers.Get("", getCache, services.ListUsers)
			moderatorUsers.Get("/role/:role", getCache, services.GetUsersByRole)
			moderatorUsers.Get("/league/:league_id", getCache, services.GetUsersByLeague)
			moderatorUsers.Get("/club/:club_id", getCache, services.GetUsersByClub)
		}

		adminUsers := users.Group("")
		adminUsers.Use(middleware.AdminOnly())
		{
			adminUsers.Post("", services.CreateUser)
			adminUsers.Put("/:id", services.UpdateUser)
			adminUsers.Delete("/:id", services.DeleteUser)
		}
	}

	// ========================================
	// LEAGUE ROUTE
	// ========================================
	leagues := api.Group("/leagues")
	{
		leagues.Get("", getCache, services.ListLeagues)
		leagues.Get("/:id", getCache, services.GetLeagueByID)
		leagues.Get("/uuid/:uuid", getCache, services.GetLeagueByUUID)
		leagues.Get("/country/:country", getCache, services.GetLeaguesByCountry)
		leagues.Get("/:league_id/clubs", getCache, services.GetLeagueClubs)
		leagues.Get("/:league_id/users", getCache, services.GetLeagueUsers)
		leagues.Get("/:league_id/statistics", getCache, services.GetLeagueStatistics)

		adminLeagues := leagues.Group("")
		adminLeagues.Use(middleware.LeagueAdminOrAbove())
		{
			adminLeagues.Post("", services.CreateLeague)
			adminLeagues.Put("/:id", services.UpdateLeague)
			adminLeagues.Delete("/:id", services.DeleteLeague)
			adminLeagues.Post("/add-club", services.AddClubToLeague)
			adminLeagues.Post("/remove-club", services.RemoveClubFromLeague)
			adminLeagues.Get("/:league_id/report-queue", services.ListLeagueReportQueue)
			adminLeagues.Get("/:league_id/team-reports", services.ListLeagueTeamReports)
		}
	}

	// ========================================
	// CLUB ROUTES
	// ========================================
	clubs := api.Group("/clubs")
	clubs.Get("/:club_id/player-analysis", services.GetClubPlayerAnalysis)
	{
		clubs.Get("", services.ListClubs)
		clubs.Get("/:id", services.GetClubByID)
		clubs.Get("/uuid/:uuid", services.GetClubByUUID)
		clubs.Get("/league/:league_id", services.GetClubsByLeague)
		clubs.Get("/:club_id/players", services.GetClubPlayers)
		clubs.Get("/:club_id/leagues", services.GetClubLeagues)
		clubs.Get("/:club_id/statistics", services.GetClubStatistics)

		clubManagerRoutes := clubs.Group("")
		clubManagerRoutes.Use(middleware.ClubManagerOrAbove())
		{
			clubManagerRoutes.Post("/create-player", services.CreateAndAssignPlayerToClub)
			clubManagerRoutes.Put("/:club_id/call-ups/:player_id", services.SetNationalCallup)
		}

		moderatorClubs := clubs.Group("")
		moderatorClubs.Use(middleware.LeagueAdminOrAbove())
		{
			moderatorClubs.Post("", services.CreateClub)
			moderatorClubs.Put("/:id", services.UpdateClub)
			moderatorClubs.Delete("/:id", services.DeleteClub)
			moderatorClubs.Post("/assign-player", services.AssignPlayerToClub)
			moderatorClubs.Delete("/remove-player/:id", services.RemovePlayerFromClub)
		}
	}

	// ========================================
	// PLAYER ROUTES
	// ========================================
	api.Post("/scout-cv-requests", services.RequestScoutCV)
	api.Get("/scout-cv-requests", services.ListScoutCVRequests)
	api.Post("/scout-cv-requests/:id/respond", services.RespondScoutCVRequest)
	api.Post("/scout-cv-deliveries", services.SendScoutCV)
	scout := api.Group("/scout", middleware.RoleMiddleware(models.Scout, models.AfrigoalsAdmin))
	scout.Get("/received-cvs", services.ScoutCVInbox)
	scout.Get("/players", services.SearchScoutPlayers)
	scout.Get("/trial", services.ScoutTrialStatus)
	scout.Post("/ai-assistant", services.AskScoutAssistant)

	players := api.Group("/players")
	{
		players.Get("", services.ListPlayers)
		players.Get("/:id/club-history", services.GetPlayerClubHistory)
		players.Get("/:id/portfolio", services.GetPlayerPortfolio)
		players.Get("/:id/profile-analysis", services.GetPlayerProfileAnalysis)
		players.Get("/:id", services.GetPlayerByID)
		players.Get("/uuid/:uuid", services.GetPlayerByUUID)
		players.Get("/club/:club_id", services.GetPlayersByClub)
		players.Get("/position/:position", services.GetPlayersByPosition)
		players.Get("/nationality/:nationality", services.GetPlayersByNationality)
		players.Get("/free", services.GetFreePlayers)
		players.Get("/:player_id/statistics", services.GetPlayerStatistics)

		// Club managers create players through /clubs/create-player, so they
		// must be able to delete them too. DeletePlayer itself verifies the
		// player belongs to a club this user actually manages.
		//
		// The middleware is attached to the route rather than to a group:
		// moderatorPlayers below calls Use() on the same /players prefix, and
		// that applies to everything registered after it, so a grouped version
		// of this route would still be caught by LeagueAdminOrAbove.
		portfolioWrites := players.Group("/:id/portfolio", middleware.ClubManagerOrAbove())
		portfolioWrites.Post("/career", services.SavePlayerCareerEntry)
		portfolioWrites.Put("/career/:entry_id", services.SavePlayerCareerEntry)
		portfolioWrites.Delete("/career/:entry_id", services.DeletePlayerCareerEntry)
		portfolioWrites.Post("/highlights", services.SavePlayerHighlight)
		portfolioWrites.Put("/highlights/:highlight_id", services.SavePlayerHighlight)
		portfolioWrites.Delete("/highlights/:highlight_id", services.DeletePlayerHighlight)
		portfolioWrites.Post("/highlights/upload", services.InitPlayerHighlightUpload)
		portfolioWrites.Post("/highlights/:highlight_id/complete", services.CompletePlayerHighlightUpload)
		players.Put("/:id/national-team", middleware.ClubManagerOrAbove(), services.SetPlayerNationalTeam)
		players.Put("/:id", middleware.ClubManagerOrAbove(), services.UpdatePlayer)
		players.Delete("/:id", middleware.ClubManagerOrAbove(), services.DeletePlayer)

		moderatorPlayers := players.Group("")
		moderatorPlayers.Use(middleware.LeagueAdminOrAbove())
		{
			moderatorPlayers.Post("", services.CreatePlayer)
			moderatorPlayers.Post("/transfer", services.TransferPlayer)
		}
	}

	// ========================================
	// MATCH ROUTES
	// ========================================
	matches := api.Group("/matches")
	{
		matches.Get("", services.ListMatches)
		matches.Get("/:id", getCache, services.GetMatchByID)
		matches.Get("/uuid/:uuid", getCache, services.GetMatchByUUID)
		matches.Get("/club/:club_id", getCache, services.GetMatchesByClub)
		matches.Get("/upcoming", getCache, services.GetUpcomingMatches)
		matches.Get("/:match_id/summary", getCache, services.GetMatchSummary)
		matches.Get("/:match_id/events", getCache, services.GetMatchEvents)
		matches.Get("/:match_id/available-analysts", getCache, services.GetAvailableAnalysts)

		moderatorMatches := matches.Group("")
		moderatorMatches.Use(middleware.LeagueAdminOrAbove())
		{
			moderatorMatches.Post("", services.CreateMatch)
			moderatorMatches.Put("/:id", services.UpdateMatch)
			moderatorMatches.Delete("/:id", services.DeleteMatch)
		}
	}

	// ========================================
	// FORMATION ROUTES
	// ========================================
	formations := api.Group("/formations")
	{
		formations.Get("", getCache, services.ListFormations)
		formations.Get("/:id", getCache, services.GetFormationByID)
		formations.Get("/uuid/:uuid", getCache, services.GetFormationByUUID)
		formations.Get("/match/:match_id", getCache, services.GetFormationsByMatch)
		formations.Get("/club/:club_id", getCache, services.GetFormationsByClub)
		formations.Get("/match/:match_id/club/:club_id", getCache, services.GetFormationByMatchAndClub)
	}

	formationsWrite := api.Group("/formations")
	formationsWrite.Use(middleware.ClubManagerOrAbove())
	{
		formationsWrite.Post("", services.CreateFormation)
		formationsWrite.Put("/:id", services.UpdateFormation)
	}

	formationsDelete := api.Group("/formations")
	formationsDelete.Use(middleware.LeagueAdminOrAbove())
	{
		formationsDelete.Delete("/:id", services.DeleteFormation)
	}

	// ========================================
	// LINEUP PLAYER ROUTES
	// ========================================
	lineupPlayers := api.Group("/lineup-players")
	{
		lineupPlayers.Get("/:id", getCache, services.GetLineupPlayer)
	}

	lineupPlayersWrite := api.Group("/lineup-players")
	lineupPlayersWrite.Use(middleware.ClubManagerOrAbove())
	{
		lineupPlayersWrite.Put("/:id", services.UpdateLineupPlayer)
		lineupPlayersWrite.Delete("/:id", services.DeleteLineupPlayer)
	}

	// ========================================
	// MATCH EVENTS ROUTES
	// ========================================
	events := api.Group("/events")
	{
		events.Get("/match/:match_id", getCache, services.GetMatchEvents)

		moderatorEvents := events.Group("")
		moderatorEvents.Use(middleware.LeagueAdminOrAbove())
		{
			moderatorEvents.Post("", services.CreateMatchEvent)
			moderatorEvents.Put("/:id", services.UpdateMatchEvent)
			moderatorEvents.Delete("/:id", services.DeleteMatchEvent)
		}
	}

	// ========================================
	// ANALYST ROUTES
	// ========================================
	analysts := api.Group("/analysts")
	{
		analysts.Get("", getCache, services.GetAllAnalysts)
		analysts.Get("/league/:league_id", getCache, services.GetLeagueAnalysts)
		analysts.Get("/:analyst_id/matches", getCache, services.GetAnalystMatches)
	}

	// ========================================
	// MATCH ANALYST ASSIGNMENT ROUTES
	// ========================================
	matchAnalysts := api.Group("/matches/:match_id/analysts")
	{
		matchAnalysts.Get("", getCache, services.GetMatchAnalysts)

		moderatorAnalysts := matchAnalysts.Group("")
		moderatorAnalysts.Use(middleware.LeagueAdminOrAbove())
		{
			moderatorAnalysts.Post("", services.AssignAnalystToMatch)
			moderatorAnalysts.Delete("", services.RemoveAnalystFromMatch)
		}
	}

	// ========================================
	// VIDEO ROUTES
	// ========================================
	videos := api.Group("/videos")
	{
		videos.Get("", getCache, services.ListVideos)
		videos.Get("/:id", getCache, services.GetVideoByID)

		multipartVideos := videos.Group("/multipart")
		multipartVideos.Use(middleware.DataAnalystOrAbove())
		{
			multipartVideos.Post("/initiate", services.InitiateR2MultipartVideoUpload)
			multipartVideos.Post("/parts", services.SignR2MultipartUploadParts)
			multipartVideos.Post("/complete", services.CompleteR2MultipartVideoUpload)
			multipartVideos.Post("/cancel", services.CancelR2MultipartVideoUpload)
		}

		moderatorVideos := videos.Group("")
		moderatorVideos.Use(middleware.LeagueAdminOrAbove())
		{
			moderatorVideos.Post("", services.CreateVideo)
			moderatorVideos.Put("/:id", services.UpdateVideo)
			moderatorVideos.Delete("/:id", services.DeleteVideo)
		}
	}

	// ========================================
	// CLIP ROUTES
	// ========================================
	clips := api.Group("/clips")
	{
		clips.Get("", getCache, services.ListClips)
		clips.Get("/:id", getCache, services.GetClipByID)

		writerClips := clips.Group("")
		writerClips.Use(middleware.LeagueAdminOrAbove())
		{
			writerClips.Post("", services.CreateClip)
			writerClips.Put("/:id", services.UpdateClip)
			writerClips.Delete("/:id", services.DeleteClip)
		}
	}

	// ========================================
	// ANALYST MATCH ROUTES (Video Analysis Workspace)
	// ========================================
	analystMatches := api.Group("/analyst-matches/:match_id")
	{
		analystMatches.Get("/videos", getCache, services.ListMatchVideos)
		// Clip objects live in R2 and are mutated by generate/delete endpoints;
		// do not cache this list or deleted clips can reappear until cache expiry.
		analystMatches.Get("/clips", services.ListMatchClips)
		analystMatches.Get("/players", services.GetMatchRosterPlayers)
		analystMatches.Get("/substitutions", services.ListMatchSubstitutions)
		analystMatches.Get("/event-types", getCache, services.ListEventTypes)
		analystMatches.Get("/analysis-events", services.ListAnalysisEvents)
		analystMatches.Get("/analysis-events/:id", getCache, services.GetAnalysisEventByID)
		analystMatches.Get("/team-behaviour", middleware.MatchWorkspaceAccess(), services.GetTeamBehaviour)
		analystMatches.Get("/team-behaviour/possessions", middleware.MatchWorkspaceAccess(), services.ListObservedPhases)
		analystMatches.Get("/team-behaviour/sequences", middleware.MatchWorkspaceAccess(), services.ListObservedPhases)
		analystMatches.Get("/player-reports", getCache, services.ListPlayerAnalysisReports)
		analystMatches.Get("/player-reports/:report_id/pdf", services.DownloadPlayerAnalysisReportPDF)
		analystMatches.Get("/team-performance/pdf", services.DownloadTeamPerformanceReportPDF)

		// NEW: not wrapped in getCache - a manager must see a fresh status
		// right after approving/distributing, and getCache has no
		// invalidation hook to bust on write.
		analystMatches.Get("/report-review", services.GetMatchReportReview)
		analystMatches.Get("/team-reports", services.ListTeamMatchReports)
		analystMatches.Put("/team-reports/:club_id", middleware.DataAnalystOrAbove(), services.SaveTeamMatchReport)
		analystMatches.Post("/team-reports/:club_id/status", services.ChangeTeamMatchReportStatus)

		// NEW: Club Performance Intelligence - Phase 1 post-match report.
		// Not wrapped in getCache for the same reason as report-review: an
		// analyst tagging/correcting an event must see the report update
		// immediately. No static role gate here either - a club manager
		// must be let through for their own club's matches but not others,
		// which a single middleware can't express, so
		// canViewMatchPerformance() is checked explicitly inside the handler.
		analystMatches.Get("/performance-report", services.GetMatchPerformanceReport)
		analystMatches.Get("/performance-report/players/:player_id", services.GetPlayerPerformanceReport)

		// NEW: AI Coach Insights Q&A over the match's performance report,
		// saved to match_ai_insights so answers persist on the report page
		// for anyone who views it later. No static role gate here (same
		// reasoning as performance-report above): access must match who can
		// see the report itself (analyst/league-admin/admin, or the club
		// manager of either side), which loadMatchForAssistantAccess checks
		// inside the handler via canViewMatchPerformance().
		analystMatches.Post("/ai-assistant/ask", services.AskMatchAssistant)
		analystMatches.Get("/ai-assistant/insights", services.ListMatchAIInsights)
		analystMatches.Delete("/ai-assistant/insights/:insight_id", services.DeleteMatchAIInsight)

		// NEW: analyst submits their finished report to the league manager -
		// same tier as the rest of the analyst write endpoints.
		analystMatches.Post(
			"/report-review/submit",
			middleware.DataAnalystOrAbove(),
			services.SubmitMatchReport,
		)

		// NEW: review/approve/distribute - stricter than the
		// DataAnalystOrAbove() write group below: only league managers and
		// admins, never the analyst who authored the report. Same
		// per-route-handler reasoning as above.
		analystMatches.Post(
			"/report-review/review",
			middleware.LeagueAdminOrAbove(),
			services.ReviewMatchReport,
		)
		analystMatches.Post(
			"/report-review/distribute",
			middleware.LeagueAdminOrAbove(),
			services.DistributeMatchReport,
		)

		analystMatchesWrite := analystMatches.Group("")
		analystMatchesWrite.Use(middleware.DataAnalystOrAbove())
		{
			// Existing chunked upload endpoints
			analystMatchesWrite.Put("/score", services.UpdateAnalystMatchScore)
			analystMatchesWrite.Post("/substitutions", services.CreateMatchSubstitution)
			analystMatchesWrite.Put("/captain", services.SetMatchCaptain)
			analystMatchesWrite.Post("/videos/direct-upload/init", services.InitR2MatchVideoUpload)
			analystMatchesWrite.Post("/videos/direct-upload/complete", services.CompleteR2MatchVideoUpload)
			analystMatchesWrite.Post("/videos/upload", services.UploadMatchVideo)
			analystMatchesWrite.Post("/videos/upload/init", services.InitMatchVideoUpload)
			analystMatchesWrite.Put("/videos/upload/:upload_id/chunk", services.UploadMatchVideoChunk)
			analystMatchesWrite.Post("/videos/upload/:upload_id/complete", services.CompleteMatchVideoUpload)
			analystMatchesWrite.Get("/videos/upload/:upload_id/progress", services.GetUploadProgress)
			analystMatchesWrite.Delete("/videos/upload/:upload_id/cancel", services.CancelMatchVideoUpload)

			// NEW: upload to model server + create stored job row in DB
			analystMatchesWrite.Post("/videos/upload-to-models", services.UploadMatchVideoToModelsAndStoreJob)
			analystMatchesWrite.Post("/videos/:video_id/analyze-with-models", services.AnalyzeStoredMatchVideoWithModels)
			analystMatchesWrite.Get("/video-jobs/:job_id/vision", services.ProxyVideoReviewArtifact)

			// Stored job registry (DB)
			analystMatchesWrite.Post("/video-jobs", services.RegisterStoredMatchVideoJob)
			analystMatchesWrite.Get("/video-jobs", services.ListStoredMatchVideoJobs)
			analystMatchesWrite.Get("/video-jobs/:job_id", services.GetStoredVideoJob)
			analystMatchesWrite.Post("/video-jobs/:job_id/refresh", services.RefreshVideoJobStatus)
			analystMatchesWrite.Post("/video-jobs/:job_id/cancel", services.CancelStoredVideoJob)

			// NEW: fetch result from model server, optionally store in DB + link video
			analystMatchesWrite.Get("/video-jobs/:job_id/result", services.FetchAndStoreVideoJobResult)
			analystMatchesWrite.Get("/video-jobs/:job_id/tracks/:track_id/thumbnail", services.ProxyVideoReviewArtifact)
			analystMatchesWrite.Post("/video-jobs/:job_id/reviewed-stats", services.ProxyVideoReviewArtifact)
			analystMatchesWrite.Get("/video-jobs/:job_id/jersey", services.ProxyVideoReviewArtifact)
			analystMatchesWrite.Post("/video-jobs/:job_id/jersey", services.ProxyVideoReviewArtifact)
			analystMatchesWrite.Put("/video-jobs/:job_id/jersey", services.ProxyVideoReviewArtifact)
			analystMatchesWrite.Get("/video-jobs/:job_id/jersey/crop", services.ProxyVideoReviewArtifact)
			analystMatchesWrite.Get("/video-jobs/:job_id/review", services.GetVideoAnalysisReview)
			analystMatchesWrite.Put("/video-jobs/:job_id/review", services.SaveVideoAnalysisReview)
			analystMatchesWrite.Get("/video-jobs/:job_id/review/export", services.ExportVideoAnalysisReview)
			analystMatchesWrite.Get("/video-jobs/:job_id/artifacts/:artifact_type", services.DownloadVideoJobArtifact)

			// Video delete
			analystMatchesWrite.Delete("/videos/:video_id", services.DeleteMatchVideo)

			// Clip operations
			analystMatchesWrite.Post("/clips/cut-by-window", services.CutClipByWindow)
			analystMatchesWrite.Post("/clips/cut-by-filter", services.CutClipsByFilter)
			analystMatchesWrite.Delete("/clips/:event_id", services.DeleteMatchClip)

			// Analysis events
			analystMatchesWrite.Patch("/analysis-events/:id/pass-allocation", services.AllocatePassParticipants)
			// Structured (spatial) bodies go to the collection engine; legacy bodies
			// keep their existing handlers unchanged.
			if os.Getenv("ENABLE_AI_PASS_REVIEW") == "true" {
				analystMatchesWrite.Get("/ai-pass-candidates", services.ListAIPassCandidates)
				analystMatchesWrite.Post("/ai-pass-candidates/import", services.ImportAIPassCandidates)
				analystMatchesWrite.Post("/ai-pass-candidates/:candidate_id/confirm", services.ConfirmAIPassCandidate)
				analystMatchesWrite.Post("/ai-pass-candidates/:candidate_id/reject", services.RejectAIPassCandidate)
			}
			analystMatchesWrite.Post("/analysis-events", services.SaveAnalysisEventRoute)
			analystMatchesWrite.Put("/analysis-events/:id", services.SaveAnalysisEventRoute)
			analystMatchesWrite.Patch("/analysis-events/:id", services.SaveAnalysisEventRoute)
			analystMatchesWrite.Post("/analysis-events/:id/regenerate-clip", services.RegenerateAutomaticEvidence)
			analystMatchesWrite.Delete("/analysis-events/:id", services.DeleteAnalysisEvent)

			// Player reports
			analystMatchesWrite.Post("/player-reports", services.SavePlayerAnalysisReport)
			analystMatchesWrite.Delete("/player-reports/:report_id", services.DeletePlayerAnalysisReport)

			// Stats
			analystMatchesWrite.Post("/analysis-events/:event_id/stats", services.AttachStatsToAnalysisEvent)
			analystMatchesWrite.Get("/analysis-events/:event_id/stats", services.GetAnalysisEventStats)
			analystMatchesWrite.Put("/analysis-events/:event_id/stats/:stats_id", services.UpdateAnalysisEventStats)
			analystMatchesWrite.Delete("/analysis-events/:event_id/stats/:stats_id", services.DeleteAnalysisEventStats)

			analystMatchesWrite.Post("/stats/batch-attach", services.BatchAttachStatsFromJobResult)
		}
	}

	// ========================================
	// HEALTH CHECK & API INFO
	// ========================================
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Afrigoals API is running",
			"version": "1.0.0",
		})
	})

	api.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to Afrigoals API",
			"version": "1.0.0",
			"endpoints": fiber.Map{
				"auth":       "/api/v1/auth",
				"users":      "/api/v1/users",
				"leagues":    "/api/v1/leagues",
				"clubs":      "/api/v1/clubs",
				"players":    "/api/v1/players",
				"matches":    "/api/v1/matches",
				"formations": "/api/v1/formations",
				"events":     "/api/v1/events",
				"analysts":   "/api/v1/analysts",
			},
		})
	})

	// ========================================
	// 404 HANDLER
	// ========================================
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Route not found",
			"path":    c.Path(),
			"method":  c.Method(),
			"message": "The requested resource does not exist",
		})
	})
}
