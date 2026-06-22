package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// WebhookTask represents the standard event schema we will push onto our broker
type WebhookTask struct {
	EventID       string    `json:"event_id"`
	SessionID     string    `json:"session_id"`
	AmountCharged float64   `json:"amount_charged"`
	Timestamp     time.Time `json:"timestamp"`
}

// PushToQueue simulates sending our billing confirmation out to Apache Kafka or AWS SQS
func PushToQueue(result *BillingResult) error {
	// 1. Construct the data container for the queue task
	task := WebhookTask{
		EventID:       fmt.Sprintf("evt_%d", time.Now().UnixNano()),
		SessionID:     result.SessionId,
		AmountCharged: result.AmountDue,
		Timestamp:     time.Now(),
	}

	// 2. Marshal (convert) our Go struct data into standard JSON bytes
	jsonData, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to encode transaction payload to JSON: %w", err)
	}

	// 3. Print out the serialized data to simulate putting it onto the message broker wire
	fmt.Printf("[QUEUE-PRODUCER] Message successfully published to broker: %s\n", string(jsonData))

	return nil
}