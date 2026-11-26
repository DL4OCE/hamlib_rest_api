package rigctld

import (
	"encoding/json"
	"fmt"
	"hamlib_rest_api/apihandlers/common"
	"net/http"
	"strconv"
	"strings"
)

// --- Tuning & Level ---

// GET /api/v1/rigs/{trx_id}/tuning-step
func HandleGetTuningStep(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "n")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	valStr := strings.TrimSpace(output[0])
	if idx := strings.Index(valStr, ":"); idx != -1 {
		valStr = strings.TrimSpace(valStr[idx+1:])
	}
	ts, _ := strconv.Atoi(valStr)

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"tuning_step": ts,
	})
}

// POST /api/v1/rigs/{trx_id}/tuning-step
func HandleSetTuningStep(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		TuningStep int `json:"tuning_step"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.TuningStep <= 0 {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("N %d", body.TuningStep)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetTuningStep(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "n")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"tuningstep": output[0]})
// }

// func HandleSetTuningStep(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("N %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

// func HandleGetLevels(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "l ?")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"levels": strings.Fields(output[0])})
// }

// func HandleGetLevel(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	level_name := r.PathValue("level_name")
// 	if level_name == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing parameter"})
// 		return
// 	}
// 	output, err := pollTrx(trxID, fmt.Sprintf("l %s", level_name))
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"level": output[0]})
// }

// func HandleSetLevel(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	level_name := r.PathValue("level_name")
// 	if level_name == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing parameter"})
// 		return
// 	}
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("L %s %s", level_name, body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

// GET /api/v1/rigs/{trx_id}/levels
func HandleGetLevels(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "l ?")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusOK, map[string]any{
			"levels": []string{"ATT", "RFPOWER", "MICGAIN", "SQL", "AF", "RF", "AGC", "COMP"},
		})
		return
	}

	var levels []string
	for _, line := range output {
		fields := strings.Fields(line)
		for _, f := range fields {
			if f != "Level" && f != "Value:" {
				levels = append(levels, f)
			}
		}
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"levels": levels,
	})
}

// GET /api/v1/rigs/{trx_id}/level?name=ATT
func HandleGetLevel(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	levelName := r.URL.Query().Get("name")
	if levelName == "" {
		levelName = "ATT" // Default
	}

	output, err := pollTrx(trxID, fmt.Sprintf("l %s", levelName))
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	valStr := strings.TrimSpace(output[0])
	if idx := strings.Index(valStr, ":"); idx != -1 {
		valStr = strings.TrimSpace(valStr[idx+1:])
	}

	valFloat, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		valFloat = 0.0
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"level": levelName,
		"value": valFloat,
	})
}

// POST /api/v1/rigs/{trx_id}/level
func HandleSetLevel(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		Level string  `json:"level"`
		Value float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Level == "" {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("L %s %v", body.Level, body.Value)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}
