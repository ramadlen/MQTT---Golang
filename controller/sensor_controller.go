package controller

import (
	"encoding/json"
	"log"
	"mqqt/model"
	"mqqt/usecase"
	"net/http"
	"time"
)

type SensorController struct {
	uc *usecase.SensorUsecase
}

func NewSensorController(uc *usecase.SensorUsecase) *SensorController {
	return &SensorController{uc: uc}
}

func (c *SensorController) PostSensorData(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		if r := recover(); r != nil {
			done := time.Now()
			log.Printf("%s |\u001B[97;44m PANIC \u001B[0m| Sensor Controller - PostSensorData | Completed With Panic | %13v ", done.Format("2006/01/02 15:04:05"), done.Sub(start))
		}
	}()
	w.Header().Set("Content-Type", "application/json")

	var raw map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 400, "message": "Invalid JSON: " + err.Error()})
		return
	}

	// Allowed keys
	allowedKeys := map[string]bool{
		"id":          true,
		"device_id":   true,
		"temperature": true,
		"humidity":    true,
		"timestamp":   true,
	}

	for key := range raw {
		if !allowedKeys[key] {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{"code": 400, "message": "Invalid JSON key: " + key})
			return
		}
	}

	// Now decode to struct
	var req model.SensorData
	data, _ := json.Marshal(raw) // Re-encode to decode again
	if err := json.Unmarshal(data, &req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 400, "message": "Failed to parse data: " + err.Error()})
		return
	}

	if err := c.uc.Ingest(r.Context(), &req); err != nil {
		if usecase.IsValidationError(err) {
			done := time.Now()
			log.Printf("%s |\u001B[97;41m ERRO \u001B[0m| Completed with Error | Sensor Controller - PostSensorData : %v | %13v ", done.Format("2006/01/02 15:04:05"), err, done.Sub(start))
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{"code": 400, "message": err.Error()})
		} else {
			done := time.Now()
			log.Printf("%s |\u001B[97;41m ERRO \u001B[0m| Completed with Error | Sensor Controller - PostSensorData : Internal server error | %13v ", done.Format("2006/01/02 15:04:05"), done.Sub(start))
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{"code": 500, "message": "Internal server error"})
		}
		return
	}

	done := time.Now()
	log.Printf("%s |\u001B[97;44m INFO \u001B[0m| Sensor Controller - PostSensorData | Completed | %13v ", done.Format("2006/01/02 15:04:05"), done.Sub(start))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"code": 201, "message": "Sensor data ingested successfully"})
}
