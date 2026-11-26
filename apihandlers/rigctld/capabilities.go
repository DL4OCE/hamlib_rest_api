package rigctld

import (
	"encoding/json"
	"fmt"
	"hamlib_rest_api/apihandlers/common"
	"net/http"
	"strconv"
	"strings"
)

// func HandleGetFunctions(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "u ?")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"functions": strings.Fields(output[0])})
// }

// func HandleGetFunction(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	function_name := r.PathValue("function_name")
// 	output, err := pollTrx(trxID, fmt.Sprintf("u %s", function_name))
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"function": function_name, "value": output[0]})
// }

// func HandleSetFunction(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	function_name := r.PathValue("function_name")
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("U %s %s", function_name, body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetFunctions(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "u ?")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusOK, map[string]any{
			"functions": []string{"FAGC", "NB", "COMP", "VOX", "TONE", "TSQL", "ANF", "NR", "LOCK"},
		})
		return
	}

	var funcs []string
	for _, line := range output {
		fields := strings.Fields(line)
		for _, f := range fields {
			if f != "Func:" {
				funcs = append(funcs, f)
			}
		}
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"functions": funcs,
	})
}

func HandleGetFunction(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	funcName := r.PathValue("function_name")

	output, err := pollTrx(trxID, fmt.Sprintf("u %s", funcName))
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	valStr := strings.TrimSpace(output[0])
	if idx := strings.Index(valStr, ":"); idx != -1 {
		valStr = strings.TrimSpace(valStr[idx+1:])
	}
	valInt, _ := strconv.Atoi(valStr)

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"function": funcName,
		"status":   valInt,
	})
}

func HandleSetFunction(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	funcName := r.PathValue("function_name")

	var body struct {
		Status int `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("U %s %d", funcName, body.Status)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// --- Parameter (p) ---

// func HandleGetParameters(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "p ?")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"parameters": strings.Fields(output[0])})
// }

// func HandleGetParameter(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	parameter_name := r.PathValue("parameter_name")
// 	output, err := pollTrx(trxID, fmt.Sprintf("p %s", parameter_name))
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"parameter": parameter_name, "value": output[0]})
// }

// func HandleSetParameter(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	parameter_name := r.PathValue("parameter_name")
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("P %s %s", parameter_name, body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

// GET /api/v1/rigs/{trx_id}/parameters
func HandleGetParameters(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "p ?")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusOK, map[string]any{
			"parameters": []string{"ANN", "APO", "BACKLIGHT", "BEEP"},
		})
		return
	}

	var params []string
	for _, line := range output {
		fields := strings.Fields(line)
		for _, f := range fields {
			if f != "Parm" && f != "Value:" {
				params = append(params, f)
			}
		}
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"parameters": params,
	})
}

// GET /api/v1/rigs/{trx_id}/parameters/{parameter_name}
func HandleGetParameter(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	paramName := r.PathValue("parameter_name")

	output, err := pollTrx(trxID, fmt.Sprintf("p %s", paramName))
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
		"parameter": paramName,
		"value":     valFloat,
	})
}

// POST /api/v1/rigs/{trx_id}/parameters/{parameter_name}
func HandleSetParameter(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	paramName := r.PathValue("parameter_name")

	var body struct {
		Value float64 `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("P %s %v", paramName, body.Value)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetScanFunctions(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "g ?")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"scan_functions": strings.Fields(output[0])})
// }

// func HandleGetScan(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	scan_parameter := r.PathValue("scan_parameter")
// 	output, err := pollTrx(trxID, fmt.Sprintf("g %s", scan_parameter))
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"scan_state": scan_parameter, "value": output[0]})
// }

// func HandleSetScan(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	scan_parameter := r.PathValue("scan_parameter")
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("G %s %s", scan_parameter, body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetScanFunctions(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "g ?")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusOK, map[string]any{
			"scan_functions": []string{"MEM", "SLCT", "PRIO", "PROG", "DELTA", "VFO", "PLT", "STOP"},
		})
		return
	}

	var funcs []string
	for _, line := range output {
		fields := strings.Fields(line)
		for _, f := range fields {
			funcs = append(funcs, f)
		}
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"scan_functions": funcs,
	})
}

func HandleGetScan(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	scanFunc := r.URL.Query().Get("scan_function")
	scanChannel := r.URL.Query().Get("scan_channel")
	if scanFunc == "" {
		scanFunc = "MEM"
	}
	if scanChannel == "" {
		scanChannel = "0"
	}

	fullCmd := fmt.Sprintf("g %s %s", scanFunc, scanChannel)
	output, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"scan_function": scanFunc,
		"scan_channel":  scanChannel,
		"raw_response":  output,
	})
}

func HandleSetScan(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		MemOrVfoOperation string `json:"mem_or_vfo_operation"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.MemOrVfoOperation == "" {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("G %s", body.MemOrVfoOperation)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetTransceiveModes(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "A ?")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"transceive_modes": strings.Fields(output[0])})
// }

// func HandleGetTransceiveMode(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "a")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"transceive_mode": output[0]})
// }

// func HandleSetTransceiveMode(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("A %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

// func HandleGetCapabilities(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "1")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"capabilities": output})
// }

// func HandleGetCapabilities(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

// 	output, err := pollTrx(trxID, "1")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}

// 	modelName := ""
// 	mfgName := ""
// 	hamlibVersion := ""
// 	backendVersion := ""
// 	backendCopyright := ""
// 	backendStatus := ""
// 	rigType := ""
// 	pttType := ""
// 	dcdType := ""
// 	portType := ""
// 	writeDelayMs := 0
// 	timeoutMs := 0
// 	retryCount := 0
// 	postWriteDelayMs := 0
// 	hasTargetableVfo := false
// 	targetableFeatures := []string{}
// 	hasAsyncDataSupport := false
// 	announce := 0
// 	maxRitHz := ""
// 	maxXitHz := ""
// 	maxIfShiftHz := ""
// 	preamp := []string{}
// 	attenuator := []string{}
// 	agcLevels := map[int]string{}
// 	ctcssTones := []float64{}
// 	dcsCodes := []int{}
// 	getFunctions := []string{}
// 	setFunctions := []string{}
// 	modeList := []string{}
// 	vfoList := []string{}
// 	vfoOps := []string{}
// 	scanOps := []string{}
// 	numberOfBanks := 0
// 	memoryNameDescSize := 0
// 	tuningSteps := map[string][]string{}
// 	filters := map[string][]string{}
// 	spectrumScopes := map[int]string{}
// 	spectrumModes := map[int]string{}
// 	spectrumSpans := []int{}
// 	spectrumAveragingModes := map[int]string{}
// 	spectrumAttenuator := []string{}
// 	capabilitiesFlags := map[string]bool{}
// 	overallBackendWarnings := 0

// 	for _, line := range output {
// 		trimmed := strings.TrimSpace(line)
// 		if trimmed == "" {
// 			continue
// 		}

// 		if strings.HasPrefix(trimmed, "Model name:") {
// 			modelName = strings.TrimSpace(strings.TrimPrefix(trimmed, "Model name:"))
// 		} else if strings.HasPrefix(trimmed, "Mfg name:") {
// 			mfgName = strings.TrimSpace(strings.TrimPrefix(trimmed, "Mfg name:"))
// 		} else if strings.HasPrefix(trimmed, "Hamlib version:") {
// 			hamlibVersion = strings.TrimSpace(strings.TrimPrefix(trimmed, "Hamlib version:"))
// 		} else if strings.HasPrefix(trimmed, "Backend version:") {
// 			backendVersion = strings.TrimSpace(strings.TrimPrefix(trimmed, "Backend version:"))
// 		} else if strings.HasPrefix(trimmed, "Backend copyright:") {
// 			backendCopyright = strings.TrimSpace(strings.TrimPrefix(trimmed, "Backend copyright:"))
// 		} else if strings.HasPrefix(trimmed, "Backend status:") {
// 			backendStatus = strings.TrimSpace(strings.TrimPrefix(trimmed, "Backend status:"))
// 		} else if strings.HasPrefix(trimmed, "Rig type:") {
// 			rigType = strings.TrimSpace(strings.TrimPrefix(trimmed, "Rig type:"))
// 		} else if strings.HasPrefix(trimmed, "PTT type:") {
// 			pttType = strings.TrimSpace(strings.TrimPrefix(trimmed, "PTT type:"))
// 		} else if strings.HasPrefix(trimmed, "DCD type:") {
// 			dcdType = strings.TrimSpace(strings.TrimPrefix(trimmed, "DCD type:"))
// 		} else if strings.HasPrefix(trimmed, "Port type:") {
// 			portType = strings.TrimSpace(strings.TrimPrefix(trimmed, "Port type:"))
// 		} else if strings.HasPrefix(trimmed, "Write delay:") {
// 			// e.g. Write delay: 0ms, timeout 0ms, 0 retry
// 			fmt.Sscanf(trimmed, "Write delay: %dms, timeout %dms, %d retry", &writeDelayMs, &timeoutMs, &retryCount)
// 		} else if strings.HasPrefix(trimmed, "Post write delay:") {
// 			fmt.Sscanf(trimmed, "Post write delay: %dms", &postWriteDelayMs)
// 		} else if strings.HasPrefix(trimmed, "Has targetable VFO:") {
// 			hasTargetableVfo = strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(trimmed, "Has targetable VFO:")), "Y")
// 		} else if strings.HasPrefix(trimmed, "Targetable features:") {
// 			feat := strings.TrimSpace(strings.TrimPrefix(trimmed, "Targetable features:"))
// 			if feat != "" {
// 				targetableFeatures = strings.Fields(feat)
// 			}
// 		} else if strings.HasPrefix(trimmed, "Has async data support:") {
// 			hasAsyncDataSupport = strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(trimmed, "Has async data support:")), "Y")
// 		} else if strings.HasPrefix(trimmed, "Announce:") {
// 			_, _ = fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(trimmed, "Announce:")), "%x", &announce)
// 		} else if strings.HasPrefix(trimmed, "Max RIT:") {
// 			maxRitHz = strings.TrimSpace(strings.TrimPrefix(trimmed, "Max RIT:"))
// 		} else if strings.HasPrefix(trimmed, "Max XIT:") {
// 			maxXivStr := strings.TrimSpace(strings.TrimPrefix(trimmed, "Max XIT:"))
// 			maxXivStr = strings.TrimSpace(maxXivStr)
// 			maxXivStr = strings.TrimSpace(maxXivStr) // placeholder logic
// 			maxXivStr = strings.TrimSpace(strings.TrimPrefix(trimmed, "Max XIT:"))
// 			maxXitHz = maxXivStr
// 		} else if strings.HasPrefix(trimmed, "Max IF-SHIFT:") {
// 			maxIfShiftHz = strings.TrimSpace(strings.TrimPrefix(trimmed, "Max IF-SHIFT:"))
// 		} else if strings.HasPrefix(trimmed, "Preamp:") {
// 			preamp = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Preamp:")))
// 		} else if strings.HasPrefix(trimmed, "Attenuator:") {
// 			attenuator = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Attenuator:")))
// 		} else if strings.HasPrefix(trimmed, "AGC levels:") {
// 			parts := strings.Fields(strings.TrimPrefix(trimmed, "AGC levels:"))
// 			for _, p := range parts {
// 				kv := strings.SplitN(p, "=", 2)
// 				if len(kv) == 2 {
// 					id, _ := strconv.Atoi(kv[0])
// 					agcLevels[id] = kv[1]
// 				}
// 			}
// 		} else if strings.HasPrefix(trimmed, "CTCSS:") {
// 			// Parse tones until Hz
// 			fields := strings.Fields(trimmed)
// 			for _, f := range fields {
// 				if f == "Hz," || strings.HasSuffix(f, "tones") {
// 					continue
// 				}
// 				fClean := strings.TrimSuffix(f, "Hz")
// 				if val, err := strconv.ParseFloat(fClean, 64); err == nil {
// 					ctcssTones = append(ctcssTones, val)
// 				}
// 			}
// 		} else if strings.HasPrefix(trimmed, "DCS:") {
// 			fields := strings.Fields(trimmed)
// 			for _, f := range fields {
// 				if strings.HasSuffix(f, "codes") {
// 					continue
// 				}
// 				if val, err := strconv.Atoi(strings.TrimSuffix(f, ",")); err == nil {
// 					dcsCodes = append(dcsCodes, val)
// 				}
// 			}
// 		} else if strings.HasPrefix(trimmed, "Get functions:") {
// 			getFunctions = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Get functions:")))
// 		} else if strings.HasPrefix(trimmed, "Set functions:") {
// 			setFunctions = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Set functions:")))
// 		} else if strings.HasPrefix(trimmed, "Mode list:") {
// 			modeList = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Mode list:")))
// 		} else if strings.HasPrefix(trimmed, "VFO list:") {
// 			vfoList = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "VFO list:")))
// 		} else if strings.HasPrefix(trimmed, "VFO Ops:") {
// 			vfoOps = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "VFO Ops:")))
// 		} else if strings.HasPrefix(trimmed, "Scan Ops:") {
// 			scanOps = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Scan Ops:")))
// 		} else if strings.HasPrefix(trimmed, "Number of banks:") {
// 			numberOfBanks, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(trimmed, "Number of banks:")))
// 		} else if strings.HasPrefix(trimmed, "Memory name desc size:") {
// 			memoryNameDescSize, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(trimmed, "Memory name desc size:")))
// 		} else if strings.HasPrefix(trimmed, "Spectrum scopes:") {
// 			// e.g. 0="Main" 1="Sub"
// 			parts := strings.Fields(strings.TrimPrefix(trimmed, "Spectrum scopes:"))
// 			for _, p := range parts {
// 				kv := strings.SplitN(p, "=", 2)
// 				if len(kv) == 2 {
// 					id, _ := strconv.Atoi(kv[0])
// 					spectrumScopes[id] = strings.Trim(kv[1], "\"")
// 				}
// 			}
// 		} else if strings.HasPrefix(trimmed, "Spectrum modes:") {
// 			parts := strings.Fields(strings.TrimPrefix(trimmed, "Spectrum modes:"))
// 			for _, p := range parts {
// 				kv := strings.SplitN(p, "=", 2)
// 				if len(kv) == 2 {
// 					id, _ := strconv.Atoi(kv[0])
// 					spectrumModes[id] = kv[1]
// 				}
// 			}
// 		} else if strings.HasPrefix(trimmed, "Spectrum spans:") {
// 			parts := strings.Fields(strings.TrimPrefix(trimmed, "Spectrum spans:"))
// 			for _, p := range parts {
// 				val, _ := strconv.Atoi(p)
// 				spectrumSpans = append(spectrumSpans, val)
// 			}
// 		} else if strings.HasPrefix(trimmed, "Spectrum averaging modes:") {
// 			parts := strings.Fields(strings.TrimPrefix(trimmed, "Spectrum averaging modes:"))
// 			for _, p := range parts {
// 				kv := strings.SplitN(p, "=", 2)
// 				if len(kv) == 2 {
// 					id, _ := strconv.Atoi(kv[0])
// 					spectrumAveragingModes[id] = strings.Trim(kv[1], "\"")
// 				}
// 			}
// 		} else if strings.HasPrefix(trimmed, "Spectrum attenuator:") {
// 			spectrumAttenuator = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Spectrum attenuator:")))
// 		} else if strings.HasPrefix(trimmed, "Overall backend warnings:") {
// 			_, _ = fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(trimmed, "Overall backend warnings:")), "%d", &overallBackendWarnings)
// 		} else if strings.HasPrefix(trimmed, "Can ") || strings.HasPrefix(trimmed, "Has ") {
// 			kv := strings.SplitN(trimmed, ":", 2)
// 			if len(kv) == 2 {
// 				key := strings.TrimSpace(kv[0])
// 				val := strings.TrimSpace(kv[1])
// 				capabilitiesFlags[key] = (val == "Y")
// 			}
// 		}
// 	}

// 	common.WriteJSON(w, http.StatusOK, map[string]any{
// 		"model_name":               modelName,
// 		"mfg_name":                 mfgName,
// 		"hamlib_version":           hamlibVersion,
// 		"backend_version":          backendVersion,
// 		"backend_copyright":        backendCopyright,
// 		"backend_status":           backendStatus,
// 		"rig_type":                 rigType,
// 		"ptt_type":                 pttType,
// 		"dcd_type":                 dcdType,
// 		"port_type":                portType,
// 		"write_delay_ms":           writeDelayMs,
// 		"timeout_ms":               timeoutMs,
// 		"retry_count":              retryCount,
// 		"post_write_delay_ms":      postWriteDelayMs,
// 		"has_targetable_vfo":       hasTargetableVfo,
// 		"targetable_features":      targetableFeatures,
// 		"has_async_data_support":   hasAsyncDataSupport,
// 		"announce":                 announce,
// 		"max_rit_hz":               maxRitHz,
// 		"max_xit_hz":               maxXitHz,
// 		"max_if_shift_hz":          maxIfShiftHz,
// 		"preamp":                   preamp,
// 		"attenuator":               attenuator,
// 		"agc_levels":               agcLevels,
// 		"ctcss_tones":              ctcssTones,
// 		"dcs_codes":                dcsCodes,
// 		"get_functions":            getFunctions,
// 		"set_functions":            setFunctions,
// 		"mode_list":                modeList,
// 		"vfo_list":                 vfoList,
// 		"vfo_ops":                  vfoOps,
// 		"scan_ops":                 scanOps,
// 		"number_of_banks":          numberOfBanks,
// 		"memory_name_desc_size":    memoryNameDescSize,
// 		"spectrum_scopes":          spectrumScopes,
// 		"spectrum_modes":           spectrumModes,
// 		"spectrum_spans":           spectrumSpans,
// 		"spectrum_averaging_modes": spectrumAveragingModes,
// 		"spectrum_attenuator":      spectrumAttenuator,
// 		"capabilities_flags":       capabilitiesFlags,
// 		"overall_backend_warnings": overallBackendWarnings,
// 		"raw_response":             output,
// 	})
// }

func HandleGetCapabilities(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "1")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	modelName := ""
	mfgName := ""
	hamlibVersion := ""
	backendVersion := ""
	backendCopyright := ""
	backendStatus := ""
	rigType := ""
	pttType := ""
	dcdType := ""
	portType := ""
	writeDelayMs := 0
	timeoutMs := 0
	retryCount := 0
	postWriteDelayMs := 0
	hasTargetableVfo := false
	targetableFeatures := []string{}
	hasAsyncDataSupport := false
	announce := 0
	maxRitHz := ""
	maxXitHz := ""
	maxIfShiftHz := ""
	preamp := []string{}
	attenuator := []string{}
	agcLevels := map[int]string{}
	ctcssTones := []float64{}
	dcsCodes := []int{}
	getFunctions := []string{}
	setFunctions := []string{}
	modeList := []string{}
	vfoList := []string{}
	vfoOps := []string{}
	scanOps := []string{}
	numberOfBanks := 0
	memoryNameDescSize := 0
	tuningSteps := map[string][]string{}
	filters := map[string][]string{}
	spectrumScopes := map[int]string{}
	spectrumModes := map[int]string{}
	spectrumSpans := []int{}
	spectrumAveragingModes := map[int]string{}
	spectrumAttenuator := []string{}
	capabilitiesFlags := map[string]bool{}
	overallBackendWarnings := 0

	for _, line := range output {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if strings.HasPrefix(trimmed, "Model name:") {
			modelName = strings.TrimSpace(strings.TrimPrefix(trimmed, "Model name:"))
		} else if strings.HasPrefix(trimmed, "Mfg name:") {
			mfgName = strings.TrimSpace(strings.TrimPrefix(trimmed, "Mfg name:"))
		} else if strings.HasPrefix(trimmed, "Hamlib version:") {
			hamlibVersion = strings.TrimSpace(strings.TrimPrefix(trimmed, "Hamlib version:"))
		} else if strings.HasPrefix(trimmed, "Backend version:") {
			backendVersion = strings.TrimSpace(strings.TrimPrefix(trimmed, "Backend version:"))
		} else if strings.HasPrefix(trimmed, "Backend copyright:") {
			backendCopyright = strings.TrimSpace(strings.TrimPrefix(trimmed, "Backend copyright:"))
		} else if strings.HasPrefix(trimmed, "Backend status:") {
			backendStatus = strings.TrimSpace(strings.TrimPrefix(trimmed, "Backend status:"))
		} else if strings.HasPrefix(trimmed, "Rig type:") {
			rigType = strings.TrimSpace(strings.TrimPrefix(trimmed, "Rig type:"))
		} else if strings.HasPrefix(trimmed, "PTT type:") {
			pttType = strings.TrimSpace(strings.TrimPrefix(trimmed, "PTT type:"))
		} else if strings.HasPrefix(trimmed, "DCD type:") {
			dcdType = strings.TrimSpace(strings.TrimPrefix(trimmed, "DCD type:"))
		} else if strings.HasPrefix(trimmed, "Port type:") {
			portType = strings.TrimSpace(strings.TrimPrefix(trimmed, "Port type:"))
		} else if strings.HasPrefix(trimmed, "Write delay:") {
			fmt.Sscanf(trimmed, "Write delay: %dms, timeout %dms, %d retry", &writeDelayMs, &timeoutMs, &retryCount)
		} else if strings.HasPrefix(trimmed, "Post write delay:") {
			fmt.Sscanf(trimmed, "Post write delay: %dms", &postWriteDelayMs)
		} else if strings.HasPrefix(trimmed, "Has targetable VFO:") {
			hasTargetableVfo = strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(trimmed, "Has targetable VFO:")), "Y")
		} else if strings.HasPrefix(trimmed, "Targetable features:") {
			feat := strings.TrimSpace(strings.TrimPrefix(trimmed, "Targetable features:"))
			if feat != "" {
				targetableFeatures = strings.Fields(feat)
			}
		} else if strings.HasPrefix(trimmed, "Has async data support:") {
			hasAsyncDataSupport = strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(trimmed, "Has async data support:")), "Y")
		} else if strings.HasPrefix(trimmed, "Announce:") {
			_, _ = fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(trimmed, "Announce:")), "%x", &announce)
		} else if strings.HasPrefix(trimmed, "Max RIT:") {
			maxRitHz = strings.TrimSpace(strings.TrimPrefix(trimmed, "Max RIT:"))
		} else if strings.HasPrefix(trimmed, "Max XIT:") {
			maxXitHz = strings.TrimSpace(strings.TrimPrefix(trimmed, "Max XIT:"))
		} else if strings.HasPrefix(trimmed, "Max IF-SHIFT:") {
			maxIfShiftHz = strings.TrimSpace(strings.TrimPrefix(trimmed, "Max IF-SHIFT:"))
		} else if strings.HasPrefix(trimmed, "Preamp:") {
			preamp = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Preamp:")))
		} else if strings.HasPrefix(trimmed, "Attenuator:") {
			attenuator = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Attenuator:")))
		} else if strings.HasPrefix(trimmed, "AGC levels:") {
			parts := strings.Fields(strings.TrimPrefix(trimmed, "AGC levels:"))
			for _, p := range parts {
				kv := strings.SplitN(p, "=", 2)
				if len(kv) == 2 {
					id, _ := strconv.Atoi(kv[0])
					agcLevels[id] = kv[1]
				}
			}
		} else if strings.HasPrefix(trimmed, "CTCSS:") {
			fields := strings.Fields(trimmed)
			for _, f := range fields {
				if f == "Hz," || strings.HasSuffix(f, "tones") {
					continue
				}
				fClean := strings.TrimSuffix(f, "Hz")
				if val, err := strconv.ParseFloat(fClean, 64); err == nil {
					ctcssTones = append(ctcssTones, val)
				}
			}
		} else if strings.HasPrefix(trimmed, "DCS:") {
			fields := strings.Fields(trimmed)
			for _, f := range fields {
				if strings.HasSuffix(f, "codes") {
					continue
				}
				if val, err := strconv.Atoi(strings.TrimSuffix(f, ",")); err == nil {
					dcsCodes = append(dcsCodes, val)
				}
			}
		} else if strings.HasPrefix(trimmed, "Get functions:") {
			getFunctions = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Get functions:")))
		} else if strings.HasPrefix(trimmed, "Set functions:") {
			setFunctions = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Set functions:")))
		} else if strings.HasPrefix(trimmed, "Mode list:") {
			modeList = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Mode list:")))
		} else if strings.HasPrefix(trimmed, "VFO list:") {
			vfoList = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "VFO list:")))
		} else if strings.HasPrefix(trimmed, "VFO Ops:") {
			vfoOps = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "VFO Ops:")))
		} else if strings.HasPrefix(trimmed, "Scan Ops:") {
			scanOps = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Scan Ops:")))
		} else if strings.HasPrefix(trimmed, "Number of banks:") {
			numberOfBanks, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(trimmed, "Number of banks:")))
		} else if strings.HasPrefix(trimmed, "Memory name desc size:") {
			memoryNameDescSize, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(trimmed, "Memory name desc size:")))
		} else if strings.HasPrefix(trimmed, "Spectrum scopes:") {
			parts := strings.Fields(strings.TrimPrefix(trimmed, "Spectrum scopes:"))
			for _, p := range parts {
				kv := strings.SplitN(p, "=", 2)
				if len(kv) == 2 {
					id, _ := strconv.Atoi(kv[0])
					spectrumScopes[id] = strings.Trim(kv[1], "\"")
				}
			}
		} else if strings.HasPrefix(trimmed, "Spectrum modes:") {
			parts := strings.Fields(strings.TrimPrefix(trimmed, "Spectrum modes:"))
			for _, p := range parts {
				kv := strings.SplitN(p, "=", 2)
				if len(kv) == 2 {
					id, _ := strconv.Atoi(kv[0])
					spectrumModes[id] = kv[1]
				}
			}
		} else if strings.HasPrefix(trimmed, "Spectrum spans:") {
			parts := strings.Fields(strings.TrimPrefix(trimmed, "Spectrum spans:"))
			for _, p := range parts {
				val, _ := strconv.Atoi(p)
				spectrumSpans = append(spectrumSpans, val)
			}
		} else if strings.HasPrefix(trimmed, "Spectrum averaging modes:") {
			parts := strings.Fields(strings.TrimPrefix(trimmed, "Spectrum averaging modes:"))
			for _, p := range parts {
				kv := strings.SplitN(p, "=", 2)
				if len(kv) == 2 {
					id, _ := strconv.Atoi(kv[0])
					spectrumAveragingModes[id] = strings.Trim(kv[1], "\"")
				}
			}
		} else if strings.HasPrefix(trimmed, "Spectrum attenuator:") {
			spectrumAttenuator = strings.Fields(strings.TrimSpace(strings.TrimPrefix(trimmed, "Spectrum attenuator:")))
		} else if strings.HasPrefix(trimmed, "Overall backend warnings:") {
			_, _ = fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(trimmed, "Overall backend warnings:")), "%d", &overallBackendWarnings)
		} else if strings.HasPrefix(trimmed, "Can ") || strings.HasPrefix(trimmed, "Has ") {
			kv := strings.SplitN(trimmed, ":", 2)
			if len(kv) == 2 {
				key := strings.TrimSpace(kv[0])
				val := strings.TrimSpace(kv[1])
				capabilitiesFlags[key] = (val == "Y")
			}
		}
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"model_name":               modelName,
		"mfg_name":                 mfgName,
		"hamlib_version":           hamlibVersion,
		"backend_version":          backendVersion,
		"backend_copyright":        backendCopyright,
		"backend_status":           backendStatus,
		"rig_type":                 rigType,
		"ptt_type":                 pttType,
		"dcd_type":                 dcdType,
		"port_type":                portType,
		"write_delay_ms":           writeDelayMs,
		"timeout_ms":               timeoutMs,
		"retry_count":              retryCount,
		"post_write_delay_ms":      postWriteDelayMs,
		"has_targetable_vfo":       hasTargetableVfo,
		"targetable_features":      targetableFeatures,
		"has_async_data_support":   hasAsyncDataSupport,
		"announce":                 announce,
		"max_rit_hz":               maxRitHz,
		"max_xit_hz":               maxXitHz,
		"max_if_shift_hz":          maxIfShiftHz,
		"preamp":                   preamp,
		"attenuator":               attenuator,
		"agc_levels":               agcLevels,
		"ctcss_tones":              ctcssTones,
		"dcs_codes":                dcsCodes,
		"get_functions":            getFunctions,
		"set_functions":            setFunctions,
		"mode_list":                modeList,
		"vfo_list":                 vfoList,
		"vfo_ops":                  vfoOps,
		"scan_ops":                 scanOps,
		"number_of_banks":          numberOfBanks,
		"memory_name_desc_size":    memoryNameDescSize,
		"tuning_steps":             tuningSteps,
		"filters":                  filters,
		"spectrum_scopes":          spectrumScopes,
		"spectrum_modes":           spectrumModes,
		"spectrum_spans":           spectrumSpans,
		"spectrum_averaging_modes": spectrumAveragingModes,
		"spectrum_attenuator":      spectrumAttenuator,
		"capabilities_flags":       capabilitiesFlags,
		"overall_backend_warnings": overallBackendWarnings,
		"raw_response":             output,
	})
}

// func HandleGetConfiguration(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "3")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"configuration": output})
// }

// func HandleGetConfiguration(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

// 	output, err := pollTrx(trxID, "3")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}

// 	config := map[string]any{}
// 	var currentKey string

// 	for _, line := range output {
// 		trimmed := strings.TrimSpace(line)
// 		if trimmed == "" {
// 			continue
// 		}

// 		if strings.HasPrefix(trimmed, "model:") {
// 			config["model"] = strings.TrimSpace(strings.TrimPrefix(trimmed, "model:"))
// 			continue
// 		}

// 		if strings.Contains(trimmed, ":") && !strings.HasPrefix(trimmed, "Default:") && !strings.HasPrefix(trimmed, "Value:") && !strings.HasPrefix(trimmed, "Range:") && !strings.HasPrefix(trimmed, "Combo:") && !strings.HasPrefix(trimmed, "String.") && !strings.HasPrefix(trimmed, "Check button.") && !strings.HasPrefix(trimmed, "Button.") {
// 			parts := strings.SplitN(trimmed, ":", 2)
// 			currentKey = strings.TrimSpace(parts[0])
// 			desc := strings.Trim(strings.TrimSpace(parts[1]), "\"")

// 			config[currentKey] = map[string]any{
// 				"description": desc,
// 			}
// 			continue
// 		}

// 		if currentKey != "" {
// 			if entry, ok := config[currentKey].(map[string]any); ok {
// 				if strings.HasPrefix(trimmed, "Default:") {
// 					parts := strings.Split(strings.TrimPrefix(trimmed, "Default:"), ",")
// 					defVal := strings.TrimSpace(parts[0])
// 					entry["default"] = parseConfigValue(defVal)

// 					if len(parts) > 1 {
// 						for _, p := range parts[1:] {
// 							p = strings.TrimSpace(p)
// 							if strings.HasPrefix(p, "Value:") {
// 								valStr := strings.TrimSpace(strings.TrimPrefix(p, "Value:"))
// 								entry["value"] = parseConfigValue(valStr)
// 							}
// 						}
// 					}
// 				} else if strings.HasPrefix(trimmed, "Value:") {
// 					valStr := strings.TrimSpace(strings.TrimPrefix(trimmed, "Value:"))
// 					entry["value"] = parseConfigValue(valStr)
// 				} else if strings.HasPrefix(trimmed, "Range:") {
// 					// e.g. Range: 0..1000, step 1.0
// 					entry["type"] = "range"
// 					rangePart := strings.TrimPrefix(trimmed, "Range:")
// 					subParts := strings.Split(rangePart, ",")
// 					if len(subParts) > 0 {
// 						bounds := strings.Split(strings.TrimSpace(subParts[0]), "..")
// 						if len(bounds) == 2 {
// 							entry["min"] = parseConfigValue(bounds[0])
// 							entry["max"] = parseConfigValue(bounds[1])
// 						}
// 					}
// 					for _, sp := range subParts[1:] {
// 						sp = strings.TrimSpace(sp)
// 						if strings.HasPrefix(sp, "step") {
// 							stepStr := strings.TrimSpace(strings.TrimPrefix(sp, "step"))
// 							entry["step"] = parseConfigValue(stepStr)
// 						}
// 					}
// 				} else if strings.HasPrefix(trimmed, "Combo:") {
// 					entry["type"] = "combo"
// 					comboVals := strings.Split(strings.TrimPrefix(trimmed, "Combo:"), ",")
// 					var vals []any
// 					for _, cv := range comboVals {
// 						vals = append(vals, strings.TrimSpace(cv))
// 					}
// 					entry["options"] = vals
// 				} else if trimmed == "String." {
// 					entry["type"] = "string"
// 				} else if trimmed == "Check button." {
// 					entry["type"] = "check_button"
// 				} else if trimmed == "Button." {
// 					entry["type"] = "button"
// 				}
// 			}
// 		}
// 	}

// 	common.WriteJSON(w, http.StatusOK, map[string]any{
// 		"configuration": config,
// 		"raw_response":  output,
// 	})
// }

func parseConfigValue(s string) any {
	s = strings.TrimSpace(s)
	if s == "" || s == "(null)" {
		return nil
	}
	if valInt, err := strconv.Atoi(s); err == nil {
		return valInt
	}
	if valFloat, err := strconv.ParseFloat(s, 64); err == nil {
		return valFloat
	}
	return s
}
func HandleGetConfiguration(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrxLarge(trxID, "3")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	config := map[string]any{}
	var currentKey string

	for _, line := range output {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "Rig command:") {
			continue
		}

		if strings.HasPrefix(trimmed, "model:") {
			config["model"] = strings.TrimSpace(strings.TrimPrefix(trimmed, "model:"))
			continue
		}

		if strings.Contains(trimmed, ":") && !strings.HasPrefix(trimmed, "Default:") && !strings.HasPrefix(trimmed, "Value:") && !strings.HasPrefix(trimmed, "Range:") && !strings.HasPrefix(trimmed, "Combo:") && !strings.HasPrefix(trimmed, "String.") && !strings.HasPrefix(trimmed, "Check button.") && !strings.HasPrefix(trimmed, "Button.") {
			parts := strings.SplitN(trimmed, ":", 2)
			currentKey = strings.TrimSpace(parts[0])
			desc := strings.Trim(strings.TrimSpace(parts[1]), "\"")

			config[currentKey] = map[string]any{
				"description": desc,
			}
			continue
		}

		if currentKey != "" {
			if entry, ok := config[currentKey].(map[string]any); ok {
				if strings.HasPrefix(trimmed, "Default:") {
					valPart := strings.TrimSpace(strings.TrimPrefix(trimmed, "Default:"))
					parts := strings.Split(valPart, ",")
					defVal := strings.TrimSpace(parts[0])
					entry["default"] = parseConfigValue(defVal)

					if len(parts) > 1 {
						for _, p := range parts[1:] {
							p = strings.TrimSpace(p)
							if strings.HasPrefix(p, "Value:") {
								valStr := strings.TrimSpace(strings.TrimPrefix(p, "Value:"))
								entry["value"] = parseConfigValue(valStr)
							}
						}
					}
				} else if strings.HasPrefix(trimmed, "Value:") {
					valStr := strings.TrimSpace(strings.TrimPrefix(trimmed, "Value:"))
					entry["value"] = parseConfigValue(valStr)
				} else if strings.HasPrefix(trimmed, "Range:") {
					entry["type"] = "range"
					rangePart := strings.TrimPrefix(trimmed, "Range:")
					subParts := strings.Split(rangePart, ",")
					if len(subParts) > 0 {
						bounds := strings.Split(strings.TrimSpace(subParts[0]), "..")
						if len(bounds) == 2 {
							entry["min"] = parseConfigValue(bounds[0])
							entry["max"] = parseConfigValue(bounds[1])
						}
					}
					for _, sp := range subParts[1:] {
						sp = strings.TrimSpace(sp)
						if strings.HasPrefix(sp, "step") {
							stepStr := strings.TrimSpace(strings.TrimPrefix(sp, "step"))
							entry["step"] = parseConfigValue(stepStr)
						}
					}
				} else if strings.HasPrefix(trimmed, "Combo:") {
					entry["type"] = "combo"
					comboVals := strings.Split(strings.TrimPrefix(trimmed, "Combo:"), ",")
					var vals []any
					for _, cv := range comboVals {
						vals = append(vals, strings.TrimSpace(cv))
					}
					entry["options"] = vals
				} else if trimmed == "String." {
					entry["type"] = "string"
				} else if trimmed == "Check button." {
					entry["type"] = "check_button"
				} else if trimmed == "Button." {
					entry["type"] = "button"
				}
			}
		}
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"configuration": config,
		"raw_response":  output,
	})
}
