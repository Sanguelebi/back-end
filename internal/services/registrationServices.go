package services

import (
	"context"
	"course-selection-platform/config"
	"course-selection-platform/internal/models"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidRegistrationRange    = errors.New("End time must be after start time")
	ErrActiveRegistrationExists    = errors.New("An active registration already exists")
	ErrMultipleActiveRegistrations = errors.New(
		"Multiple active registrations exist; Expected at most one",
	)
)

func CreateActiveRegistrationService(
	ctx context.Context,
	app *config.AppData,
	from time.Time,
	to time.Time,
) (models.ActiveRegistration, error) {
	// If Ending time is BEFORE start time, error please.
	if !to.After(from) {
		return models.ActiveRegistration{}, ErrInvalidRegistrationRange
	}

	registration := models.ActiveRegistration{
		From: from,
		To:   to,
	}

	// Let's open a DB transaction for this one, to make sure all of this happens
	// in one transaction.
	err := app.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&models.ActiveRegistration{}).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrActiveRegistrationExists
		}

		return tx.Create(&registration).Error
	})
	if err != nil {
		return models.ActiveRegistration{}, err
	}

	app.RegistrationCache.Set(&registration)

	return registration, nil
}

func EditActiveRegistrationService(
	ctx context.Context,
	app *config.AppData,
	id uint,
	from time.Time,
	to time.Time,
) error {
	if !to.After(from) {
		return ErrInvalidRegistrationRange
	}

	// If we can't find the row with that ID, we just say bye bye.
	return app.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var registration models.ActiveRegistration

		if err := tx.First(&registration, id).Error; err != nil {
			return err
		}

		registration.From = from
		registration.To = to

		app.RegistrationCache.Set(&models.ActiveRegistration{
			ID:   id,
			From: registration.From,
			To:   registration.To,
		})

		return tx.Save(&registration).Error
	})
}

func GetActiveRegistrationService(
	ctx context.Context,
	app *config.AppData,
) (models.ActiveRegistration, error) {
	var registrations []models.ActiveRegistration

	// Read up to two rows from the active table, this will come in handy
	// if there was a weird fuckin error with adding registrations.
	if err := app.DB.WithContext(ctx).
		Limit(2).
		Find(&registrations).Error; err != nil {
		return models.ActiveRegistration{}, err
	}

	switch len(registrations) {
	case 0:
		return models.ActiveRegistration{}, gorm.ErrRecordNotFound
	case 1:
		return registrations[0], nil
	default:
		return models.ActiveRegistration{}, ErrMultipleActiveRegistrations
	}
}

func ArchiveActiveRegistrationService(
	ctx context.Context,
	app *config.AppData,
	id uint,
) error {
	return app.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var active models.ActiveRegistration

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&active, id).Error; err != nil {
			return err
		}

		archived := models.InactiveRegistration{
			OriginalID: active.ID,
			From:       active.From,
			To:         active.To,
			ArchivedAt: time.Now().UTC(),
		}

		if err := tx.Create(&archived).Error; err != nil {
			return err
		}

		result := tx.Delete(&active)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("active registration was not removed")
		}

		app.RegistrationCache.Set(nil)

		return nil
	})
}

func GetInactiveRegistrationsService(
	ctx context.Context,
	app *config.AppData,
	limit int,
	offset int,
) ([]models.InactiveRegistration, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var registrations []models.InactiveRegistration

	err := app.DB.WithContext(ctx).
		Order("archived_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&registrations).Error

	return registrations, err
}
