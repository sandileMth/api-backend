package main

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

)

//exit pay load represents incoming request from the exit gantry hardware
type ExitPayload struct{
	RFIDTagId string `json:"rfid_tag_id"`
	ExitLaneId string `json:"exit_lane_id"`

}

//billingresult holds the computed metrics for the session
type BillingResult struct {
	SessionId string
	Duration time.Duration
	AmountDue float64
	PartnerId string
}

//CalculateFee determines the cost of parking based on duration

func CalculateFee(duration time.Duration) float64{
	hours :=math.Ceil(duration.Hours())

	switch {
	case hours <= 1:
		return 30.00
		case hours <= 2:
		return 45.00
		case hours <= 4:
		return 60.00
		default:
			return 120.00
	}
    }
	func ProcessVehicleExit(db *sql.DB, payload ExitPayload) (*BillingResult, error){
	// starting sql transaction
	tx, err :=db.Begin()
	if err != nil {
		return nil, fmt.Errorf("Failed to start transaction: %w", err)

	}
	//defer a rollback, safely reverts changes if function exits without tx.Commit()
	defer tx.Rollback()

	var sessionID string
	var partnerID string
	var entryTimestamp time.Time

	// locate the active session using the RFID tag via the fleet mapping table
	querySession :=`
    SELECT s.session_id, s.partner_id, s.entry_timestamp
    FROM parking_sessions s
    JOIN partner_fleet f ON s.partner_id = f.partner_id
    WHERE f.rfid_tag_id = $1 
      AND s.status = 'ACTIVE' 
      AND s.exit_timestamp IS NULL
    ORDER BY s.entry_timestamp DESC
    LIMIT 1
    FOR UPDATE OF s;`
	//for update locks the row to prevent race conditions if the hardware double-fires

	err = tx.QueryRow(querySession, payload.RFIDTagId).Scan(&sessionID, &partnerID, &entryTimestamp)
	if err != nil{
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("no active parking session found for this tag")

		}
		return nil, fmt.Errorf("failed to fetch active session: %w", err)

	}
	//calculating duration and prices
	exitTime := time.Now()
	duration := exitTime.Sub(entryTimestamp)
	amountDue := CalculateFee(duration)

	// update parking session status

	updateSession := `
	UPDATE parking_sessions
	SET exit_timestamp = $1, exit_lane_id = $2, raw_amount = $3, status = 'COMPLETED'
	WHERE session_id = $4;`

	_, err = tx.Exec(updateSession, exitTime, payload.ExitLaneId, amountDue, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to update parking session: %w", err)
    }

	updatePartner := `
	UPDATE partners
	SET balance = balance - $1
	WHERE partner_id = $2 AND is_active = true;`

	_, err = tx.Exec(updatePartner, amountDue, partnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to update partner balance: %w", err)
	}
	
	//commit all changes to PostgreSQL
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)

	}
	return &BillingResult{
		SessionId: sessionID,
		Duration: duration,
		AmountDue: amountDue,
		PartnerId : partnerID,
	}, nil
}