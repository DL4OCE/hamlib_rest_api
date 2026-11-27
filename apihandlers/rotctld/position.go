package rotctld

import (
	"encoding/json"
	"fmt"
	"hamlib_rest_api/apihandlers/common"
	"net/http"
	"strconv"
	"strings"
)

// HandleGetPosition maps to GET /rotator/{rotator_id}/position
// Retrieves the current Azimuth and Elevation from the rotator.
func HandleGetPosition(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	// Hamlib 'p' command returns Azimuth and Elevation on separate lines
	output, err := PollRotctlDaemon(rotID, "p")
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	azimuth := "0.0"
	elevation := "0.0"
	if len(output) > 0 {
		azimuth = output[0]
	}
	if len(output) > 1 {
		elevation = output[1]
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{
		"azimuth":   azimuth,
		"elevation": elevation,
	})
}

// HandleSetPosition maps to POST /rotator/{rotator_id}/position
// Sets the target Azimuth and Elevation for the rotator.
func HandleSetPosition(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	var body struct {
		Azimuth   float64 `json:"azimuth"`
		Elevation float64 `json:"elevation"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON request payload"})
		return
	}

	// Hamlib 'P' command syntax: P <azimuth> <elevation>
	azStr := strconv.FormatFloat(body.Azimuth, 'f', -1, 64)
	elStr := strconv.FormatFloat(body.Elevation, 'f', -1, 64)
	command := fmt.Sprintf("P %s %s", azStr, elStr)
	_, err = PollRotctlDaemon(rotID, command)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Target position updated"})
}

// HandlePark maps to POST /rotator/{rotator_id}/park
// Commands the rotator to go to its predefined park position.
func HandlePark(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	// Hamlib 'K' commands the rotator to park
	_, err = PollRotctlDaemon(rotID, "K")
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Rotator moving to park position"})
}

// HandleStop maps to POST /rotator/{rotator_id}/stop
// Immediately aborts any ongoing movement of the rotator.
func HandleStop(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	// Hamlib 'S' immediately stops the rotator
	_, err = PollRotctlDaemon(rotID, "S")
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Rotator stopped immediately"})
}

// HandleMove maps to POST /rotator/{rotator_id}/move
// Commands continuous movement in a given direction at a specific speed.
func HandleMove(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	var body struct {
		Direction string `json:"direction"`
		Speed     int    `json:"speed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON request payload"})
		return
	}

	direction := strings.TrimSpace(body.Direction)
	if direction == "" {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Direction cannot be empty"})
		return
	}

	// Hamlib 'M' command syntax: M <direction> <speed>
	command := fmt.Sprintf("M %s %d", direction, body.Speed)
	_, err = PollRotctlDaemon(rotID, command)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Rotator continuous movement initialized"})
}

// HandleReset maps to POST /rotator/{rotator_id}/reset
// Triggers a hardware or controller reset.
func HandleReset(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	// Hamlib 'R' resets the rotator controller
	_, err = PollRotctlDaemon(rotID, "R")
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Rotator controller reset command issued"})
}
