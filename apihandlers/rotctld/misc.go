package rotctld

import (
	"encoding/json"
	"fmt"
	"hamlib_rest_api/apihandlers/common"
	"net/http"
	"strconv"
)

// HandleGetInfo maps to GET /rotator/{rotator_id}/info
// Retrieves the hardware or firmware information string.
func HandleGetInfo(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	// Hamlib '_' command requests general backend info
	output, err := PollRotctlDaemon(rotID, "_")
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"info": output,
	})
}

// HandleGetStatus maps to GET /rotator/{rotator_id}/status
// Retrieves the current mechanical status or operational state flag.
func HandleGetStatus(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	// Hamlib 's' command fetches status flags
	output, err := PollRotctlDaemon(rotID, "s")
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"status": output,
	})
}

// HandleGetState maps to GET /rotator/{rotator_id}/state
// Requests a complete raw dump of the internal state values.
func HandleGetState(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	// Hamlib 'dump_state' prints out all config/state blocks
	output, err := PollRotctlDaemon(rotID, "dump_state")
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"state": output,
	})
}

// HandleGetCapabilities maps to GET /rotator/{rotator_id}/capabilities
// Retrieves the rotator capabilities mask.
func HandleGetCapabilities(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}

	// Hamlib '1' lists out capability parameters
	output, err := PollRotctlDaemon(rotID, "1")
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"capabilities": output,
	})
}

// HandleGetLevel maps to GET /rotator/{rotator_id}/level/{level}
func HandleGetLevel(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}
	levelName := r.PathValue("level_name")

	// Hamlib 'v' syntax: v <level_parameter>
	output, err := PollRotctlDaemon(rotID, "v "+levelName)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"level":    levelName,
		"response": output,
	})
}

// HandleSetLevel maps to POST /rotator/{rotator_id}/level/{level}
func HandleSetLevel(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}
	levelName := r.PathValue("level_name")

	var body struct {
		Value float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON payload"})
		return
	}

	// Hamlib 'V' syntax: V <level_parameter> <value>
	valStr := strconv.FormatFloat(body.Value, 'f', -1, 64)
	_, err = PollRotctlDaemon(rotID, fmt.Sprintf("V %s %s", levelName, valStr))
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{"status": "success"})
}

// HandleGetFunction maps to GET /rotator/{rotator_id}/function/{function}
func HandleGetFunction(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}
	functionName := r.PathValue("function_name")

	output, err := PollRotctlDaemon(rotID, "u "+functionName)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"function": functionName,
		"response": output,
	})
}

// HandleSetFunction maps to POST /rotator/{rotator_id}/function/{function}
func HandleSetFunction(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}
	functionName := r.PathValue("function_name")

	var body struct {
		Status int `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON payload"})
		return
	}

	_, err = PollRotctlDaemon(rotID, fmt.Sprintf("U %s %d", functionName, body.Status))
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{"status": "success"})
}

// HandleGetParameter maps to GET /rotator/{rotator_id}/parameter/{parameter}
func HandleGetParameter(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}
	parameterName := r.PathValue("parameter_name")

	output, err := PollRotctlDaemon(rotID, "P "+parameterName)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"parameter": parameterName,
		"response":  output,
	})
}

// HandleSetParameter maps to POST /rotator/{rotator_id}/parameter/{parameter}
func HandleSetParameter(w http.ResponseWriter, r *http.Request) {
	rotID, err := strconv.Atoi(r.PathValue("rotator_id"))
	if err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid rotator ID format"})
		return
	}
	parameterName := r.PathValue("parameter_name")

	var body struct {
		Value float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON payload"})
		return
	}

	valStr := strconv.FormatFloat(body.Value, 'f', -1, 64)
	_, err = PollRotctlDaemon(rotID, fmt.Sprintf("P %s %s", parameterName, valStr))
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{"status": "success"})
}
