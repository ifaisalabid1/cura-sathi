package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/auth"
	"github.com/ifaisalabid1/cura-sathi/internal/config"
	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/database/db"
	"github.com/ifaisalabid1/cura-sathi/internal/media"
)

var errUsage = errors.New(`usage:
  server                              start the web server
  server migrate up                   apply pending migrations
  server migrate down                 roll back the most recent migration
  server create-admin <email> <name>  add an admin and print their setup link
  server reset-login <email>          print a new setup link for a user
  server upload-image <file> <alt>    add an image to the library`)

// app holds what every command needs.
type app struct {
	cfg    config.Config
	logger *slog.Logger
	pool   *pgxpool.Pool
}

type command func(ctx context.Context, a app) error

// parseCommand checks the arguments before config or the database is touched.
func parseCommand(args []string) (command, error) {
	if len(args) == 0 {
		return serve, nil
	}

	switch name, rest := args[0], args[1:]; {
	case name == "migrate" && len(rest) == 1 && rest[0] == "up":
		return migrateUp, nil
	case name == "migrate" && len(rest) == 1 && rest[0] == "down":
		return migrateDown, nil
	case name == "create-admin" && len(rest) == 2:
		return createAdmin(rest[0], rest[1]), nil
	case name == "reset-login" && len(rest) == 1:
		return resetLogin(rest[0]), nil
	case name == "upload-image" && len(rest) == 2:
		return uploadImage(rest[0], rest[1]), nil
	default:
		return nil, errUsage
	}
}

func migrateUp(ctx context.Context, a app) error {
	return database.MigrateUp(ctx, a.pool, a.logger)
}

func migrateDown(ctx context.Context, a app) error {
	return database.MigrateDown(ctx, a.pool, a.logger)
}

func createAdmin(email, name string) command {
	return func(ctx context.Context, a app) error {
		users, err := auth.NewService(a.pool, a.cfg.EncryptionKey)
		if err != nil {
			return err
		}

		user, link, err := users.CreateUser(ctx, auth.UserInput{
			Email: email,
			Name:  name,
			Role:  db.UserRoleAdmin,
		})
		if err != nil {
			return err
		}

		printSetupLink(a.cfg, user, link)

		return nil
	}
}

func resetLogin(email string) command {
	return func(ctx context.Context, a app) error {
		users, err := auth.NewService(a.pool, a.cfg.EncryptionKey)
		if err != nil {
			return err
		}

		user, err := users.UserByEmail(ctx, email)
		if err != nil {
			return err
		}

		link, err := users.NewSetupLink(ctx, user.ID)
		if err != nil {
			return err
		}

		printSetupLink(a.cfg, user, link)

		return nil
	}
}

// printSetupLink writes to the terminal, not the log, because the link is a
// secret until it is used.
func printSetupLink(cfg config.Config, user db.User, link auth.SetupLink) {
	fmt.Printf("Setup link for %s (%s), valid until %s:\n\n  %s%s\n\n",
		user.Name, user.Email, link.ExpiresAt.Format("2 Jan 2006 15:04 MST"), cfg.BaseURL, link.Path())
}

func uploadImage(path, alt string) command {
	return func(ctx context.Context, a app) error {
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = file.Close() }()

		images := newMediaService(a)

		image, err := images.UploadImage(ctx, media.UploadInput{File: file, Alt: alt})
		if err != nil {
			return err
		}

		fmt.Printf("Image %d, %d×%d pixels:\n\n  %s\n\n", image.ID, image.Width, image.Height, images.ImageURL(image.Key, 1600))

		return nil
	}
}

func newMediaService(a app) *media.Service {
	return media.NewService(a.pool, a.logger, media.Config{
		Endpoint:        a.cfg.Storage.Endpoint,
		AccessKeyID:     a.cfg.Storage.AccessKeyID,
		SecretAccessKey: a.cfg.Storage.SecretAccessKey,
		ImagesBucket:    a.cfg.Storage.ImagesBucket,
		ImagesURL:       a.cfg.Storage.ImagesURL,
		ResizeImages:    a.cfg.Storage.ResizeImages,
		ReportsBucket:   a.cfg.Storage.ReportsBucket,
	})
}
