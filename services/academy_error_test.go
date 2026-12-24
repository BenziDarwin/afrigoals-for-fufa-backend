package services

import (
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"strings"
	"testing"
)

func TestMissingAcademySchemaIsActionable(t *testing.T) {
	for _, code := range []string{"42P01", "42703"} {
		err := academyWriteError(&pgconn.PgError{Code: code, Message: "private internal SQL detail"})
		var response *fiber.Error
		if !errors.As(err, &response) || response.Code != 503 || !strings.Contains(response.Message, "migrations") {
			t.Fatalf("unhelpful schema failure: %v", err)
		}
		if strings.Contains(response.Message, "private internal") {
			t.Fatal("internal SQL detail disclosed")
		}
	}
}
