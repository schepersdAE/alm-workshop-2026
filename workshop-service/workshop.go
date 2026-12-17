package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

type Workshop struct {
	Name         string   `json:"name"`
	Date         string   `json:"date"`
	Presentator  string   `json:"presentator"`
	Participants []string `json:"participants"`
	SweaterScore int      `json:"sweaterScore"`
}

const (
	defaultSweaterScore    = 5
	sweaterScoreEnvVarName = "DEFAULT_SWEATER_SCORE"
)

var workshop = Workshop{
	Name:         "ALM Workshop",
	Date:         "17/12/2026",
	Presentator:  "AE Consultants",
	Participants: []string{"John Doe", "Mary Little Lamb", "Chuck Norris", "Daan"},
	SweaterScore: defaultSweaterScore,
}

func isValidSweaterScore(score int) bool {
	return score >= 1 && score <= 10
}

func defaultSweaterScoreFromEnv() (int, error) {
	value := os.Getenv(sweaterScoreEnvVarName)
	if value == "" {
		return defaultSweaterScore, nil
	}

	score, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer between 1 and 10: %w", sweaterScoreEnvVarName, err)
	}
	if !isValidSweaterScore(score) {
		return 0, fmt.Errorf("%s must be between 1 and 10", sweaterScoreEnvVarName)
	}

	return score, nil
}

func getWorkshopHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Encode the struct to JSON and write it to the response
	json.NewEncoder(w).Encode(workshop)
}

func postWorkshopHandler(w http.ResponseWriter, r *http.Request) {
	// Decode the incoming JSON data into a new Workshop struct
	var newWorkshop Workshop
	err := json.NewDecoder(r.Body).Decode(&newWorkshop)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid JSON data"))
		return
	}
	if !isValidSweaterScore(newWorkshop.SweaterScore) {
		http.Error(w, "sweaterScore must be between 1 and 10", http.StatusBadRequest)
		return
	}

	// Update the workshop details
	workshop = newWorkshop

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(workshop)
}

func WorkshopHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		getWorkshopHandler(w, r)
	case "POST":
		postWorkshopHandler(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte("Method not allowed"))
	}
}
