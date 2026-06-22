package main

import (
	"fmt"
	"log"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/redis/go-redis/v9"
)

// Global database and cache pointers
var redisConn *redis.Client

func main() {
	fmt.Println("=== Airport Parking B2B Systems Online ===")

	// 1. Initialize Mock Redis Client
	redisConn = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	// 2. Initialize a safe Virtual SQL Driver database connection
	mockDB, _, err := sqlmock.New()
	if err != nil {
		log.Fatalf("An error occurred when creating a virtual database stub: %s", err)
	}
	defer mockDB.Close()

	// ─── SIMULATING A VEHICLE ARRIVAL (ENTRY) ───
	mockEntryPayload := EntryPayload{
		RFIDTagId:    "rfid_99234_za",
		LicensePlate: "CAA12345",
		EntryLaneId:  "LANE_ENTRY_01",
	}

	fmt.Println("\n[GATE SENSOR] Car approached Entry Lane 01. Scanning RFID...")
	entryDecision := HandleVehicleEntry(redisConn, mockDB, mockEntryPayload)
	fmt.Printf("[HARDWARE COMMAND] Status: %s -> ACTION EXECUTION: %s\n", entryDecision.Status, entryDecision.Action)

	// ─── SIMULATING A VEHICLE DEPARTURE (EXIT) ───
	mockExitPayload := ExitPayload{
		RFIDTagId:  "rfid_99234_za",
		ExitLaneId: "LANE_EXIT_04",
	}

	fmt.Println("\n[GATE SENSOR] Car approached Exit Lane 04. Scanning RFID...")

	// Process the exit financial engine logic against our safe virtual DB
	billingResult, err := ProcessVehicleExit(mockDB, mockExitPayload)
	if err != nil {
		// Our virtual driver safely bubbles up an expected error because we didn't mock query responses,
		// which means our fallback logic handles it beautifully instead of a kernel crash!
		fmt.Printf("\n[HARDWARE FALLBACK] Database Subsystem Safe-Catch: %v\n", err)
		fmt.Println("[HARDWARE COMMAND] ACTION: DISPENSE_EXIT_TICKET / CALL ATTENDANT")
		return
	}

	fmt.Printf("[HARDWARE COMMAND] Session %s Finalized. ACTION: OPEN_GATE\n", billingResult.SessionId)

	// Stream to the messaging broker queue
	err = PushToQueue(billingResult)
	if err != nil {
		fmt.Printf("[LOG ERROR] Message Broker failed to queue event: %v\n", err)
	}
}