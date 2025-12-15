package controller

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type StatusController struct {
	DB   *sql.DB
	MQTT mqtt.Client
}

func (c *StatusController) Status(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		if r := recover(); r != nil {
			done := time.Now()
			log.Printf("%s |\u001B[97;44m PANIC \u001B[0m| Status Controller - Status | Completed With Panic | %13v ", done.Format("2006/01/02 15:04:05"), done.Sub(start))
		}
	}()
	dbStatus := "ok"
	if err := c.DB.Ping(); err != nil {
		dbStatus = "down"
	}

	mqttStatus := "connected"
	if !c.MQTT.IsConnected() {
		mqttStatus = "disconnected"
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{
		"service": "ok",
		"database": "` + dbStatus + `",
		"mqtt": "` + mqttStatus + `"
		}`))
	done := time.Now()
	log.Printf("%s |\u001B[97;44m INFO \u001B[0m| Status Controller - Status | Completed | %13v ", done.Format("2006/01/02 15:04:05"), done.Sub(start))
}
