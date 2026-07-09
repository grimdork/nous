package plugin

import (
	"github.com/grimdork/nous/internal/models"
)

func testUser(role string) *models.User {
	return &models.User{
		ID:          1,
		Email:       "test@test.com",
		DisplayName: "Test",
		Role:        role,
	}
}
