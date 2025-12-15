package repository

import (
	"context"
	"database/sql"
	"mqqt/model"
)

type SensorPGRepository struct {
	db *sql.DB
}

func NewSensorPGRepository(db *sql.DB) *SensorPGRepository {
	return &SensorPGRepository{db: db}
}

func (r *SensorPGRepository) Insert(ctx context.Context, d *model.SensorData) error {
	query := `
		INSERT INTO sensor_data (device_id, temperature, humidity, timestamp)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		d.DeviceID,
		d.Temperature,
		d.Humidity,
		d.Timestamp,
	)
	return err
}
