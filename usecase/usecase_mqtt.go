package usecase

import (
	"context"
	"fmt"
	"mqqt/model"
	"time"
)

type SensorRepository interface {
	Insert(ctx context.Context, data *model.SensorData) error
}

type SensorUsecase struct {
	repo SensorRepository
}

func NewSensorUsecase(r SensorRepository) *SensorUsecase {
	return &SensorUsecase{repo: r}
}

func (u *SensorUsecase) Ingest(ctx context.Context, d *model.SensorData) error {
	if d.DeviceID == "" {
		return ValidationError{Message: "device_id is required"}
	}
	if d.Humidity <= 0 {
		return ValidationError{Message: "humidity must be greater than 0"}
	}
	if d.Timestamp.IsZero() {
		d.Timestamp = time.Now()
	}
	err := u.repo.Insert(ctx, d)
	if err != nil {
		return fmt.Errorf("failed to insert data: %w", err)
	}
	return nil
}
