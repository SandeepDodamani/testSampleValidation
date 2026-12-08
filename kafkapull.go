package main

import (
	"context"
	"time"

	"github.com/IBM/sarama"
	"github.com/confluentinc/confluent-kafka-go/kafka"
	kafkago "github.com/segmentio/kafka-go"
)

func readLoop(ctx context.Context) {
	r := kafkago.NewReader(kafkago.ReaderConfig{Brokers: []string{"b:9092"}, Topic: "orders"})
	m, _ := r.ReadMessage(ctx)
	_ = m
}

func fetchLoop(ctx context.Context) {
	r := kafkago.NewReader(kafkago.ReaderConfig{Brokers: []string{"b:9092"}, Topic: "payments"})
	m, _ := r.FetchMessage(ctx)
	_ = m
}

func saramaPull(c sarama.Consumer) {
	pc, _ := c.ConsumePartition("shipments", 0, 0)
	_ = pc
}

func confluentPull(c *kafka.Consumer) {
	c.Subscribe("audit", nil)
	c.SubscribeTopics([]string{"audit2", "audit3"}, nil)
}

func ticks() {
	t := time.NewTicker(5 * time.Second)
	_ = t
	for range time.Tick(time.Minute) {
	}
}
