package routes

import (
	"afrigoals.com/middleware"
	"afrigoals.com/services"
	"github.com/gofiber/fiber/v2"
)

// Called after authentication is attached to the API group.
func registerAcademyRoutes(api fiber.Router) {
	api.Get("/dashboards/coach", services.CoachDashboard)
	api.Get("/dashboards/:audience", services.StakeholderDashboard)
	api.Get("/media/matches/:match_id/brief", services.DownloadMediaBrief)
	api.Put("/matches/:match_id/publication", services.PublishMatchBrief)
	api.Get("/admin/competition-catalog", middleware.AdminOnly(), services.AdminCompetitionCatalog)
	api.Post("/admin/competition-catalog", middleware.AdminOnly(), services.SaveCompetitionCatalog)
	api.Put("/admin/competition-catalog/:league_id", middleware.AdminOnly(), services.SaveCompetitionCatalog)
	api.Get("/league/access-requests", middleware.LeagueAdminOrAbove(), services.ListAccountAccessRequests)
	api.Post("/league/access-requests/:request_id/review", middleware.LeagueAdminOrAbove(), services.ReviewAccountAccessRequest)
	api.Get("/my/access-requests", services.ListAccountAccessRequests)
	api.Get("/admin/access-requests", middleware.AdminOnly(), services.ListAccountAccessRequests)
	api.Post("/admin/access-requests/:request_id/review", middleware.AdminOnly(), services.ReviewAccountAccessRequest)
	api.Post("/clubs/:club_id/player-import", services.ImportTeamPlayers)
	api.Get("/professionals", middleware.AdminOnly(), services.ListProfessionals)
	api.Post("/professionals", middleware.AdminOnly(), services.CreateProfessional)
	api.Get("/clubs/:club_id/staff-appointments", services.TeamStaffAppointments)
	api.Post("/clubs/:club_id/staff-appointments", services.AddStaffAppointment)
	api.Get("/matches/:match_id/appointments", services.MatchAppointments)
	api.Post("/matches/:match_id/appointments", services.AddMatchAppointment)
	api.Get("/players/:player_id/private-passport", services.GetPrivatePassport)
	api.Put("/players/:player_id/private-passport", services.SavePrivatePassport)
	api.Post("/players/:player_id/education", services.AddPlayerEducation)
	api.Post("/players/:player_id/honours", services.AddPlayerHonour)
	api.Get("/users/:user_id/role-grants", services.ListRoleGrants)
	api.Post("/role-grants", middleware.AdminOnly(), services.CreateRoleGrant)
	api.Delete("/role-grants/:grant_id", middleware.AdminOnly(), services.RevokeRoleGrant)
	organisations := api.Group("/organisations")
	organisations.Get("", services.ListOrganisations)
	organisations.Post("", middleware.AdminOnly(), services.CreateOrganisation)
	organisations.Get("/:organisation_id/teams", services.ListOrganisationTeams)
	organisations.Post("/:organisation_id/teams", services.CreateOrganisationTeam)
	organisations.Put("/:organisation_id/teams/:club_id", middleware.AdminOnly(), services.LinkOrganisationTeam)
	api.Get("/leagues/:league_id/competition-format", services.GetCompetitionFormat)
	api.Put("/leagues/:league_id/competition-format", services.SetCompetitionFormat)
	api.Get("/leagues/:league_id/seasons", services.ListCompetitionSeasons)
	api.Post("/leagues/:league_id/seasons", services.CreateCompetitionSeason)
	api.Put("/seasons/:season_id/format", services.SetSeasonFormat)
	api.Put("/seasons/:season_id/fixture-slot", services.SaveCompetitionFixtureSlot)
	api.Get("/seasons/:season_id/configuration", services.GetSeasonConfiguration)
	api.Post("/seasons/:season_id/categories", services.CreateAgeCategory)
	api.Post("/seasons/:season_id/rules", services.CreateCompetitionRule)
	api.Post("/seasons/:season_id/entries", services.CreateCompetitionEntry)
}
