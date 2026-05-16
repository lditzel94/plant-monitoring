package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/google/uuid"
)

type sensorPayload struct {
	PlantID    string            `json:"plant_id"`
	SensorID   string            `json:"sensor_id"`
	Type       string            `json:"type"`
	Value      float64           `json:"value"`
	Unit       string            `json:"unit"`
	RecordedAt string            `json:"recorded_at"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

type measurementSpec struct {
	Type string
	Unit string
	Min  float64
	Max  float64
}

func main() {
	var (
		broker   = flag.String("broker", "tcp://localhost:1883", "MQTT broker URL")
		plantID  = flag.String("plant-id", "550e8400-e29b-41d4-a716-446655440001", "Plant ID to include in the message")
		topic    = flag.String("topic", "", "MQTT topic. Defaults to sensors/{plant-id}")
		sensorID = flag.String("sensor-id", "550e8400-e29b-41d4-a716-446655440002", "Sensor ID to include in the message")
		measure  = flag.String("type", "", "Measurement type; one of temperature, humidity, light, soil_moisture, soil_ph. Empty rotates through all types")
		value    = flag.Float64("value", math.NaN(), "Measurement value. Empty generates a realistic random value")
		qos      = flag.Int("qos", 1, "MQTT QoS level")
		retained = flag.Bool("retained", false, "Publish retained messages")
		count    = flag.Int("count", 1, "Number of messages to publish; use 0 to publish until interrupted")
		interval = flag.Duration("interval", 2*time.Second, "Delay between messages")
	)
	flag.Parse()
	if *topic == "" {
		*topic = "sensors/" + *plantID
	}

	clientID := "plant-monitoring-test-publisher-" + uuid.NewString()[:8]
	opts := mqtt.NewClientOptions().
		AddBroker(*broker).
		SetClientID(clientID).
		SetCleanSession(true).
		SetConnectTimeout(10 * time.Second)

	client := mqtt.NewClient(opts)
	token := client.Connect()
	if !token.WaitTimeout(10 * time.Second) {
		log.Fatalf("connect timeout: %s", *broker)
	}
	if err := token.Error(); err != nil {
		log.Fatalf("connect to broker: %v", err)
	}
	defer client.Disconnect(250)

	log.Printf("connected to %s as %s", *broker, clientID)
	log.Printf("publishing to %s; open http://localhost:8888 and subscribe to sensors/#", *topic)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	published := 0
	for {
		select {
		case <-stop:
			log.Printf("stopped after publishing %d message(s)", published)
			return
		default:
		}

		payload, err := newSensorPayload(*plantID, *sensorID, *measure, *value, published)
		if err != nil {
			log.Fatalf("build payload: %v", err)
		}
		data, err := json.Marshal(payload)
		if err != nil {
			log.Fatalf("marshal payload: %v", err)
		}

		token := client.Publish(*topic, byte(*qos), *retained, data)
		if !token.WaitTimeout(5 * time.Second) {
			log.Fatalf("publish timeout")
		}
		if err := token.Error(); err != nil {
			log.Fatalf("publish message: %v", err)
		}

		published++
		fmt.Printf("[%s] %s\n", time.Now().Format(time.RFC3339), data)

		if *count > 0 && published >= *count {
			return
		}
		time.Sleep(*interval)
	}
}

func newSensorPayload(plantID, sensorID, measure string, value float64, sequence int) (sensorPayload, error) {
	spec, err := selectMeasurement(measure, sequence)
	if err != nil {
		return sensorPayload{}, err
	}
	measuredValue := value
	if math.IsNaN(measuredValue) {
		measuredValue = round(spec.Min+rand.Float64()*(spec.Max-spec.Min), 1)
	}

	return sensorPayload{
		PlantID:    plantID,
		SensorID:   sensorID,
		Type:       spec.Type,
		Value:      measuredValue,
		Unit:       spec.Unit,
		RecordedAt: time.Now().UTC().Format(time.RFC3339),
		Metadata: map[string]string{
			"device_id":         "esp32-test-001",
			"firmware_version":  "test",
			"publisher":         "cmd/mqtt-publisher",
			"test_only":         "true",
			"battery_level_pct": "85",
		},
	}, nil
}

func selectMeasurement(measure string, sequence int) (measurementSpec, error) {
	measurements := []measurementSpec{
		{Type: "temperature", Unit: "celsius", Min: 18, Max: 30},
		{Type: "humidity", Unit: "percent", Min: 35, Max: 85},
		{Type: "light", Unit: "lux", Min: 200, Max: 1200},
		{Type: "soil_moisture", Unit: "percent", Min: 15, Max: 80},
		{Type: "soil_ph", Unit: "ph", Min: 5.5, Max: 7.5},
	}
	if measure == "" {
		return measurements[sequence%len(measurements)], nil
	}
	for _, spec := range measurements {
		if spec.Type == measure {
			return spec, nil
		}
	}
	return measurementSpec{}, fmt.Errorf("unsupported measurement type %q", measure)
}

func round(value float64, places int) float64 {
	scale := math.Pow(10, float64(places))
	return math.Round(value*scale) / scale
}
