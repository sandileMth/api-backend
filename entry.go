package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// Global context for Redis operations
var redisCtx = context.Background()

// EntryPayload represents the hardware data sent by the entrance gantry
type EntryPayload struct {
	RFIDTagId    string `json:"rfid_tag_id"`
	LicensePlate string `json:"license_plate"`
	EntryLaneId  string `json:"entry_lane_id"`
}

// EntryResponse is the fast packet we send back to the physical gate hardware
type EntryResponse struct {
	Status string `json:"status"`
	Action string `json:"action"` // OPEN_GATE or DISPENSE_TICKET
}

// HandleVehicleEntry processes the fast-path entry validation
func HandleVehicleEntry(rdb *redis.Client, db *sql.DB, payload EntryPayload) EntryResponse {
	// 1. FAST PATH: Check Redis memory cache for the RFID tag
	cacheKey := fmt.Sprintf("tag:%s", payload.RFIDTagId)
	partnerID, err := rdb.Get(redisCtx, cacheKey).Result()

	// If the tag isn't in Redis, or Redis errors out, fail safely and drop to paper ticket
	if err == redis.Nil || partnerID == "" {
		return EntryResponse{
			Status: "unknown",
			Action: "DISPENSE_TICKET",
		}
	} else if err != nil {
		log.Printf("[WARNING] Redis connection issue: %v\n", err)
		return EntryResponse{Status: "error", Action: "DISPENSE_TICKET"}
	}

	// 2. ASYNCHRONOUS SLOW PATH: Fire-and-forget database logging using a Goroutine
	go saveEntryToPostgres(db, payload, partnerID)

	// 3. RESPOND IMMEDIATELY (Sub-50ms)
	return EntryResponse{
		Status: "authorized",
		Action: "OPEN_GATE",
	}
}

// Background worker function to record the entry row permanently
func saveEntryToPostgres(db *sql.DB, payload EntryPayload, partnerID string) {
	query := `
		INSERT INTO parking_sessions (partner_id, entry_timestamp, entry_lane_id, status)
		VALUES ($1, $2, $3, 'ACTIVE');`

	// Fixed the variable name typo here from EntryEntryLaneId to EntryLaneId
	_, err := db.Exec(query, partnerID, time.Now(), payload.EntryLaneId)
	if err != nil {
		log.Printf("[CRITICAL ERROR] Background entry sync failed for tag %s: %v\n", payload.RFIDTagId, err)
	}
}