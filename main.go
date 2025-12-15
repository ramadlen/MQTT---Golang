package main

import (
	"database/sql"
	"log"
	"mqqt/controller"
	mqttpub "mqqt/mqtt"
	"mqqt/repository"
	"mqqt/usecase"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	log.SetFlags(0) // Disable default timestamp to avoid double logging
	// ======================
	// Database
	// ======================
	db, err := sql.Open(
		"postgres",
		"postgres://postgres:password_baru@127.0.0.0:5432/postgres?sslmode=disable",
	)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Printf("%s |\u001B[97;41m ERRO \u001B[0m| Main | DB not connected: %v | 0s", time.Now().Format("2006/01/02 15:04:05"), err)
		os.Exit(1)
	}
	log.Printf("%s |\u001B[97;44m INFO \u001B[0m| Main | Database connected | 0s", time.Now().Format("2006/01/02 15:04:05"))

	// ======================
	// MQTT
	// ======================
	opts := mqtt.NewClientOptions().
		AddBroker("tcp://localhost:1883").
		SetClientID("greenhouse-backend").
		SetConnectTimeout(5 * time.Second)

	mqttClient := mqtt.NewClient(opts)
	if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
		log.Printf("%s |\u001B[97;41m ERRO \u001B[0m| Main | MQTT connect error: %v | 0s", time.Now().Format("2006/01/02 15:04:05"), token.Error())
		os.Exit(1)
	}
	log.Printf("%s |\u001B[97;44m INFO \u001B[0m| Main | MQTT connected | 0s", time.Now().Format("2006/01/02 15:04:05"))

	// ======================
	// Repository
	// ======================
	sensorRepo := repository.NewSensorPGRepository(db)

	// ======================
	// Usecase
	// ======================
	sensorUC := usecase.NewSensorUsecase(sensorRepo)
	deviceUC := usecase.NewDeviceControlUsecase(
		mqttpub.NewPublisher(mqttClient),
	)

	// ======================
	// Controller
	// ======================
	sensorCtrl := controller.NewSensorController(sensorUC)
	deviceCtrl := controller.NewDeviceController(deviceUC)
	statusCtrl := &controller.StatusController{
		DB:   db,
		MQTT: mqttClient,
	}

	// ======================
	// Routes
	// ======================
	http.HandleFunc("/sensor-data", sensorCtrl.PostSensorData)
	http.HandleFunc("/device-control", deviceCtrl.ControlDevice)
	http.HandleFunc("/status", statusCtrl.Status)

	log.Printf("%s |\u001B[97;44m INFO \u001B[0m| Main | HTTP server running on :10102 | 0s", time.Now().Format("2006/01/02 15:04:05"))
	if err := http.ListenAndServe(":10102", nil); err != nil {
		log.Printf("%s |\u001B[97;41m ERRO \u001B[0m| Main | HTTP server failed: %v | 0s", time.Now().Format("2006/01/02 15:04:05"), err)
		os.Exit(1)
	}
}
