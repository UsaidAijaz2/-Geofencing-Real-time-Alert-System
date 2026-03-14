package kafka

import (
	"os"
	"time"

	kafka_client "github.com/segmentio/kafka-go"
)

var (
	Writer *kafka_client.Writer
	Reader *kafka_client.Reader
)

func InitKafka() {
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		brokers = "localhost:9092"
	}

	Writer = &kafka_client.Writer{
		Addr:     kafka_client.TCP(brokers),
		Topic:    "vehicle-locations",
		Balancer: &kafka_client.Hash{}, // Guarantees messages to the same partition by Key
	}

	Reader = kafka_client.NewReader(kafka_client.ReaderConfig{
		Brokers:  []string{brokers},
		Topic:    "vehicle-locations",
		GroupID:  "geofence-worker-group",
		MinBytes: 1,      // Process every message immediately
		MaxBytes: 10e6,   // 10MB
		MaxWait:  500 * time.Millisecond,
	})
}

func CloseKafka() {
	if Writer != nil {
		Writer.Close()
	}
	if Reader != nil {
		Reader.Close()
	}
}
