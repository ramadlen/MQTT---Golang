package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ValidationError represents validation errors (400)
type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}

// IsValidationError checks if error is validation
func IsValidationError(err error) bool {
	var vErr ValidationError
	return errors.As(err, &vErr)
}

type MQTTPublisher interface {
	Publish(ctx context.Context, topic string, payload []byte) error
}

type DeviceControlUsecase struct {
	mqtt MQTTPublisher
}

func NewDeviceControlUsecase(m MQTTPublisher) *DeviceControlUsecase {
	return &DeviceControlUsecase{mqtt: m}
}

func (u *DeviceControlUsecase) SendCommand(ctx context.Context, deviceID, command string) error {
	if deviceID == "" {
		return ValidationError{Message: "device_id is required"}
	}

	cmd := strings.ToUpper(command)
	if cmd != "ON" && cmd != "OFF" {
		return ValidationError{Message: "command must be ON or OFF"}
	}

	topic := "greenhouse/control/" + deviceID
	payload := []byte(cmd)

	err := u.mqtt.Publish(ctx, topic, payload)
	if err != nil {
		return fmt.Errorf("failed to publish command: %w", err)
	}
	return nil
}
