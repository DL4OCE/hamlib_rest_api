package rigctld

import (
	"encoding/json"
	"fmt"
	"hamlib_rest_api/apihandlers/common"
	"net/http"
	"strconv"
	"strings"
)

// --- Repeater, Tone, SQL, VFO ---

// func HandleGetRepeaterShift(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "r")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"shift_direction": output[0]})
// }

// func HandleSetRepeaterShift(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("R %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetRepeaterShift(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "r")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	valStr := strings.TrimSpace(output[0])
	if idx := strings.Index(valStr, ":"); idx != -1 {
		valStr = strings.TrimSpace(valStr[idx+1:])
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"shift_direction": valStr,
	})
}

func HandleSetRepeaterShift(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		ShiftDirection string `json:"shift_direction"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ShiftDirection == "" {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("R %s", body.ShiftDirection)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetRepeaterOffset(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "o")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"repeater_offset": output[0]})
// }

// func HandleSetRepeaterOffset(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("O %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetRepeaterOffset(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "o")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	valStr := strings.TrimSpace(output[0])
	if idx := strings.Index(valStr, ":"); idx != -1 {
		valStr = strings.TrimSpace(valStr[idx+1:])
	}
	offsetInt, _ := strconv.Atoi(valStr)

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"repeater_offset_hz": offsetInt,
	})
}

func HandleSetRepeaterOffset(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		RepeaterOffsetHz int `json:"repeater_offset_hz"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("O %d", body.RepeaterOffsetHz)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetCtcssTone(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "c")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"ctcss_tone": output[0]})
// }

// func HandleSetCtcssTone(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("C %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetCtcssTone(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "c")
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
		"ctcss_tone": valFloat,
	})
}

func HandleSetCtcssTone(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		CtcssTone float64 `json:"ctcss_tone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("C %v", body.CtcssTone)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetDcsTone(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "d")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"dcs_tone": output[0]})
// }

// func HandleSetDcsTone(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("D %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetDcsTone(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "d")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	valStr := strings.TrimSpace(output[0])
	if idx := strings.Index(valStr, ":"); idx != -1 {
		valStr = strings.TrimSpace(valStr[idx+1:])
	}
	dcsInt, _ := strconv.Atoi(valStr)

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"dcs_tone": dcsInt,
	})
}

func HandleSetDcsTone(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		DcsTone int `json:"dcs_tone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("D %d", body.DcsTone)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetCtcssSql(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "get_ctcss_sql")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"ctcss_sql": output[0]})
// }

// func HandleSetCtcssSql(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	output, err := pollTrx(trxID, fmt.Sprintf("set_ctcss_sql %s", body.NewValue))
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Error setting SQL"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"response": output})
// }

// func HandleGetDcsSql(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "get_dcs_sql")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"dcs_sql": output[0]})
// }

// func HandleSetDcsSql(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	output, err := pollTrx(trxID, fmt.Sprintf("set_dcs_sql %s", body.NewValue))
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Error setting SQL"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"response": output})
// }

// func HandleGetVFO(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "v")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"vfo_name": output[0]})
// }

// func HandleSetVFO(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("V %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetVFOs(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "V ?")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusOK, map[string]any{
			"vfos": []string{"VFOA", "VFOB", "VFOC", "MEM"},
		})
		return
	}

	var vfos []string
	for _, line := range output {
		fields := strings.Fields(line)
		for _, f := range fields {
			vfos = append(vfos, f)
		}
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"vfos": vfos,
	})
}

func HandleGetVFO(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "v")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	valStr := strings.TrimSpace(output[0])
	if idx := strings.Index(valStr, ":"); idx != -1 {
		valStr = strings.TrimSpace(valStr[idx+1:])
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"vfo": valStr,
	})
}

func HandleSetVFO(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		Vfo string `json:"vfo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Vfo == "" {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("V %s", body.Vfo)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}
