package cmd

import (
	"fmt"
	"os"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/database"
	"golang.org/x/crypto/bcrypt"
)

func CreateUser(email, password, role, displayName, dsn string) error {
	db, err := database.Open(dsn)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	if err := db.RunMigrations(); err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hashing password: %w", err)
	}

	user, err := db.CreateUser(email, string(hash), displayName, role)
	if err != nil {
		return fmt.Errorf("creating user: %w", err)
	}

	site, err := db.EnsureDefaultSite("My Site", user.ID)
	if err != nil {
		return fmt.Errorf("ensuring default site: %w", err)
	}

	if _, err := db.EnsurePersonalProfile(site.ID, user.ID, displayName); err != nil {
		fx.Flogln(os.Stderr, "Warning: could not create personal profile: {}", err)
	}

	if role == "contributor" {
		folderName := displayName + "'s Uploads"
		if _, err := db.EnsureContributorFolder(site.ID, user.ID, folderName); err != nil {
			fx.Flogln(os.Stderr, "Warning: could not create contributor folder: {}", err)
		}
	}

	fx.Fprintln(os.Stderr, "User created: {} (id={}, role={})", user.Email, user.ID, user.Role)
	return nil
}
