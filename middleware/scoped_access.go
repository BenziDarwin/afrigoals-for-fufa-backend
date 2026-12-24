package middleware

import (
	"time"

	"afrigoals.com/database"
	"afrigoals.com/models"
	"gorm.io/gorm"
)

type RecordScope struct {
	OrganisationID uint
	LeagueID       uint
	ClubID         uint
	MatchID        uint
	PersonID       uint
}

func activeRoleGrants(userID uint, roles []models.UserRole) *gorm.DB {
	now := time.Now().UTC()
	return database.DB.Model(&models.RoleGrant{}).
		Where("user_id=? AND role IN ? AND revoked_at IS NULL AND starts_at<=? AND (ends_at IS NULL OR ends_at>?)", userID, roles, now, now)
}

// Scope ancestry is resolved from database records, never supplied request claims.
func HasScopedRole(user *models.User, roles []models.UserRole, scope RecordScope) bool {
	if user == nil || user.ID == 0 || len(roles) == 0 {
		return false
	}
	query := activeRoleGrants(user.ID, roles)
	if scope.MatchID > 0 {
		var match models.Match
		if err := database.DB.First(&match, scope.MatchID).Error; err != nil {
			return false
		}
		query = query.Where(`match_id=? OR club_id IN (?,?) OR organisation_id IN
 (SELECT organisation_id FROM clubs WHERE id IN (?,?) AND deleted_at IS NULL)
 OR league_id=?`, match.ID, match.HomeClubID, match.AwayClubID, match.HomeClubID, match.AwayClubID, match.LeagueID)
	} else if scope.ClubID > 0 {
		query = query.Where(`club_id=? OR organisation_id IN
 (SELECT organisation_id FROM clubs WHERE id=? AND deleted_at IS NULL)
 OR league_id IN (SELECT league_id FROM club_leagues WHERE club_id=?)`, scope.ClubID, scope.ClubID, scope.ClubID)
	} else if scope.OrganisationID > 0 {
		query = query.Where("organisation_id=?", scope.OrganisationID)
	} else if scope.LeagueID > 0 {
		query = query.Where("league_id=?", scope.LeagueID)
	} else if scope.PersonID > 0 {
		query = query.Where("person_id=?", scope.PersonID)
	} else {
		return false
	}
	var count int64
	return query.Count(&count).Error == nil && count > 0
}

func HasAnyApprovedRole(user *models.User, roles ...models.UserRole) bool {
	if user == nil {
		return false
	}
	var count int64
	return activeRoleGrants(user.ID, roles).Count(&count).Error == nil && count > 0
}

func CanReadClub(user *models.User, clubID uint) bool {
	if CanManageClub(user, clubID) {
		return true
	}
	return HasScopedRole(user, []models.UserRole{models.Coach, models.DataAnalyst, models.QualityOfficer}, RecordScope{ClubID: clubID})
}

func CanAnalyseMatch(user *models.User, match *models.Match) bool {
	if user == nil || match == nil {
		return false
	}
	if user.Role == models.AfrigoalsAdmin {
		return true
	}
	if user.ID == 0 {
		return false
	}
	if user.Role == models.LeagueAdmin && (CanManageClub(user, match.HomeClubID) || CanManageClub(user, match.AwayClubID)) {
		return true
	}
	if user.Role == models.DataAnalyst {
		var count int64
		if err := database.DB.Table("match_analysts").Where("match_id=? AND user_id=?", match.ID, user.ID).Count(&count).Error; err == nil && count > 0 {
			return true
		}
	}
	return HasScopedRole(user, []models.UserRole{models.DataAnalyst, models.QualityOfficer, models.LeagueAdmin}, RecordScope{MatchID: match.ID})
}

func CanReadPrivatePlayer(user *models.User, player *models.Player) bool {
	if user == nil || player == nil {
		return false
	}
	if CanManagePlayer(user, player) {
		return true
	}
	if player.PersonID == nil || user.PersonID == nil {
		return false
	}
	if *player.PersonID == *user.PersonID {
		return true
	}
	if !HasScopedRole(user, []models.UserRole{models.Guardian}, RecordScope{PersonID: *player.PersonID}) {
		return false
	}
	now := time.Now().UTC()
	var count int64
	return database.DB.Model(&models.SafeguardingRelationship{}).
		Where("person_id=? AND related_person_id=? AND kind='guardian' AND verification_status='verified' AND adult_authority_verified AND starts_at<=? AND (ends_at IS NULL OR ends_at>?)", *player.PersonID, *user.PersonID, now, now).
		Count(&count).Error == nil && count > 0
}
