package rigctld

import (
	"encoding/json"
	"fmt"
	"hamlib_rest_api/apihandlers/common"
	"net/http"
	"strconv"
	"strings"
)

// --- PTT, Memory, Channel, Antenna, RIT, XIT ---

// func HandleGetPTT(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "t")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"ptt": output[0]})
// }

// func HandleSetPTT(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("T %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetPTT(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "t")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	valStr := strings.TrimSpace(output[0])
	if idx := strings.Index(valStr, ":"); idx != -1 {
		valStr = strings.TrimSpace(valStr[idx+1:])
	}
	pttInt, _ := strconv.Atoi(valStr)

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"ptt": pttInt,
	})
}

func HandleSetPTT(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		PTT int `json:"ptt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("T %d", body.PTT)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetMemoryChannelNumber(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "e")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"memory": output[0]})
// }

// func HandleSetMemoryChannelNumber(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("E %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetMemoryChannelNumber(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "e")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	valStr := strings.TrimSpace(output[0])
	if idx := strings.Index(valStr, ":"); idx != -1 {
		valStr = strings.TrimSpace(valStr[idx+1:])
	}
	memInt, _ := strconv.Atoi(valStr)

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"memory_channel_number": memInt,
	})
}

func HandleSetMemoryChannelNumber(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		MemoryChannelNumber int `json:"memory_channel_number"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("E %d", body.MemoryChannelNumber)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetChannel(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

// 	channelNum := r.URL.Query().Get("channel_number")
// 	if channelNum == "" {
// 		channelNum = "0"
// 	}
// 	readOnly := r.URL.Query().Get("read_only")
// 	if readOnly == "" {
// 		readOnly = "0"
// 	}

// 	fullCmd := fmt.Sprintf("h %s %s", channelNum, readOnly)
// 	output, err := pollTrx(trxID, fullCmd)
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
// 		return
// 	}

// 	common.WriteJSON(w, http.StatusOK, map[string]any{
// 		"channel_number": channelNum,
// 		"read_only":      readOnly,
// 		"raw_response":   output,
// 	})
// }

func HandleGetChannel(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	channelNum := r.URL.Query().Get("channel_number")
	if channelNum == "" {
		channelNum = "0"
	}
	readOnly := r.URL.Query().Get("read_only")
	if readOnly == "" {
		readOnly = "0"
	}

	fullCmd := fmt.Sprintf("h %s %s", channelNum, readOnly)
	output, err := pollTrx(trxID, fullCmd)
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	var channelName string
	var vfo string
	var antenna int
	var split string
	var freq float64
	var mode string
	var width float64
	var txFreq float64
	var txMode string
	var txWidth float64
	var shift string
	var offset float64
	var step float64
	var rit float64
	var xit float64
	var ctcss float64
	var ctcssSql float64
	var dcs float64
	var dcsSql float64
	functions := []string{}
	levels := map[string]float64{}

	for _, line := range output {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Channel:") {
			parts := strings.Split(trimmed, ",")
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if strings.HasPrefix(p, "Name:") {
					nameParts := strings.SplitN(p, ":", 2)
					if len(nameParts) == 2 {
						channelName = strings.Trim(strings.TrimSpace(nameParts[1]), "'\"")
					}
				}
			}
		} else if strings.Contains(trimmed, "VFO:") && strings.Contains(trimmed, "Antenna:") {
			parts := strings.Split(trimmed, ",")
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if strings.HasPrefix(p, "VFO:") {
					vfo = strings.TrimSpace(strings.TrimPrefix(p, "VFO:"))
				} else if strings.HasPrefix(p, "Antenna:") {
					antenna, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(p, "Antenna:")))
				} else if strings.HasPrefix(p, "Split:") {
					split = strings.TrimSpace(strings.TrimPrefix(p, "Split:"))
				}
			}
		} else if strings.Contains(trimmed, "Freq:") && strings.Contains(trimmed, "Mode:") {
			parts := strings.Fields(trimmed)
			for i, part := range parts {
				if part == "Freq:" && i+1 < len(parts) {
					freq, _ = strconv.ParseFloat(parts[i+1], 64)
				}
				if part == "Mode:" && i+1 < len(parts) {
					mode = parts[i+1]
				}
				if part == "Width:" && i+1 < len(parts) {
					width, _ = strconv.ParseFloat(parts[i+1], 64)
				}
			}
		} else if strings.Contains(trimmed, "txFreq:") && strings.Contains(trimmed, "txMode:") {
			parts := strings.Fields(trimmed)
			for i, part := range parts {
				if part == "txFreq:" && i+1 < len(parts) {
					txFreq, _ = strconv.ParseFloat(parts[i+1], 64)
				}
				if part == "txMode:" && i+1 < len(parts) {
					txMode = parts[i+1]
				}
				if part == "txWidth:" && i+1 < len(parts) {
					txWidth, _ = strconv.ParseFloat(parts[i+1], 64)
				}
			}
		} else if strings.Contains(trimmed, "Shift:") && strings.Contains(trimmed, "Offset:") {
			parts := strings.Split(trimmed, ",")
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if strings.HasPrefix(p, "Shift:") {
					shift = strings.TrimSpace(strings.TrimPrefix(p, "Shift:"))
				} else if strings.HasPrefix(p, "Offset:") {
					valStr := strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(p, "Offset:")), " Hz")
					offset, _ = strconv.ParseFloat(valStr, 64)
				} else if strings.HasPrefix(p, "Step:") {
					valStr := strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(p, "Step:")), " Hz")
					step, _ = strconv.ParseFloat(valStr, 64)
				} else if strings.HasPrefix(p, "RIT:") {
					valStr := strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(p, "RIT:")), " Hz")
					rit, _ = strconv.ParseFloat(valStr, 64)
				} else if strings.HasPrefix(p, "XIT:") {
					valStr := strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(p, "XIT:")), " Hz")
					xit, _ = strconv.ParseFloat(valStr, 64)
				}
			}
		} else if strings.Contains(trimmed, "CTCSS:") && strings.Contains(trimmed, "DCS:") {
			parts := strings.Split(trimmed, ",")
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if strings.HasPrefix(p, "CTCSS:") {
					valStr := strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(p, "CTCSS:")), "Hz")
					ctcss, _ = strconv.ParseFloat(valStr, 64)
				} else if strings.HasPrefix(p, "CTCSSsql:") {
					valStr := strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(p, "CTCSSsql:")), "Hz")
					ctcssSql, _ = strconv.ParseFloat(valStr, 64)
				} else if strings.HasPrefix(p, "DCS:") {
					dcs, _ = strconv.ParseFloat(strings.TrimSpace(strings.TrimPrefix(p, "DCS:")), 64)
				} else if strings.HasPrefix(p, "DCSsql:") {
					dcsSql, _ = strconv.ParseFloat(strings.TrimSpace(strings.TrimPrefix(p, "DCSsql:")), 64)
				}
			}
		} else if strings.HasPrefix(trimmed, "Functions:") {
			fnPart := strings.TrimSpace(strings.TrimPrefix(trimmed, "Functions:"))
			if fnPart != "" {
				functions = strings.Fields(fnPart)
			}
		} else if strings.HasPrefix(trimmed, "Levels:") {
			lvlPart := strings.TrimPrefix(trimmed, "Levels:")
			pairs := strings.Split(lvlPart, ",")
			for _, pair := range pairs {
				kv := strings.SplitN(pair, ":", 2)
				if len(kv) == 2 {
					key := strings.TrimSpace(kv[0])
					valStr := strings.TrimSpace(kv[1])
					valStr = strings.TrimSuffix(valStr, "%")
					valFloat, _ := strconv.ParseFloat(valStr, 64)
					levels[key] = valFloat
				}
			}
		}
	}

	channelNumInt, _ := strconv.Atoi(channelNum)
	readOnlyInt, _ := strconv.Atoi(readOnly)

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"channel_number":     channelNumInt,
		"read_only":          readOnlyInt,
		"channel_name":       channelName,
		"vfo":                vfo,
		"antenna":            antenna,
		"split":              split,
		"frequency":          freq,
		"mode":               mode,
		"width":              width,
		"tx_frequency":       txFreq,
		"tx_mode":            txMode,
		"tx_width":           txWidth,
		"shift_direction":    shift,
		"repeater_offset_hz": offset,
		"tuning_step":        step,
		"rit_hz":             rit,
		"xit_hz":             xit,
		"ctcss_tone":         ctcss,
		"ctcss_sql":          ctcssSql,
		"dcs_code":           dcs,
		"dcs_sql":            dcsSql,
		"functions":          functions,
		"levels":             levels,
		"raw_response":       output,
	})
}

func HandleSetChannel(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		ChannelNumber    int     `json:"channel_number"`
		BankNum          int     `json:"bank_num"`
		Antenna          int     `json:"antenna"`
		Frequency        float64 `json:"frequency"`
		Mode             string  `json:"mode"`
		Width            float64 `json:"width"`
		TxFrequency      float64 `json:"tx_frequency"`
		TxMode           string  `json:"tx_mode"`
		TxWidth          float64 `json:"tx_width"`
		Split            int     `json:"split"`
		ShiftDirection   string  `json:"shift_direction"`
		RepeaterOffsetHz int     `json:"repeater_offset_hz"`
		TuningStep       int     `json:"tuning_step"`
		RitHz            int     `json:"rit_hz"`
		XitHz            int     `json:"xit_hz"`
		Funcs            int     `json:"funcs"`
		CtcssTone        float64 `json:"ctcss_tone"`
		CtcssSql         float64 `json:"ctcss_sql"`
		DcsCode          int     `json:"dcs_code"`
		DcsSql           int     `json:"dcs_sql"`
		ScanGroup        int     `json:"scan_group"`
		Flags            int     `json:"flags"`
		ChannelDesc      string  `json:"channel_desc"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("H %d %d %d %v %s %v %v %s %v %d %s %d %d %d %d %d %v %v %d %d %d %d %s",
		body.ChannelNumber,
		body.BankNum,
		body.Antenna,
		body.Frequency,
		body.Mode,
		body.Width,
		body.TxFrequency,
		body.TxMode,
		body.TxWidth,
		body.Split,
		body.ShiftDirection,
		body.RepeaterOffsetHz,
		body.TuningStep,
		body.RitHz,
		body.XitHz,
		body.Funcs,
		body.CtcssTone,
		body.CtcssSql,
		body.DcsCode,
		body.DcsSql,
		body.ScanGroup,
		body.Flags,
		body.ChannelDesc,
	)

	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetChannel(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "h")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"channel": output[0]})
// }

// func HandleSetChannel(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("H %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

// func HandleGetAntennaNumber(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "y 0")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string][]string{"antennas": output})
// }

// func HandleSetAntennaNumber(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("Y %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetAntenna(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	antennaNum := r.URL.Query().Get("antenna_number")
	if antennaNum == "" {
		antennaNum = "1"
	}

	fullCmd := fmt.Sprintf("y %s", antennaNum)
	output, err := pollTrx(trxID, fullCmd)
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	var antCurr string
	var option int
	var antTx string
	var antRx string

	for _, line := range output {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "AntCurr:") {
			antCurr = strings.TrimSpace(strings.TrimPrefix(trimmed, "AntCurr:"))
		} else if strings.HasPrefix(trimmed, "Option:") {
			optStr := strings.TrimSpace(strings.TrimPrefix(trimmed, "Option:"))
			option, _ = strconv.Atoi(optStr)
		} else if strings.HasPrefix(trimmed, "AntTx:") {
			antTx = strings.TrimSpace(strings.TrimPrefix(trimmed, "AntTx:"))
		} else if strings.HasPrefix(trimmed, "AntRx:") {
			antRx = strings.TrimSpace(strings.TrimPrefix(trimmed, "AntRx:"))
		}
	}

	antennaNumInt, _ := strconv.Atoi(antennaNum)

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"antenna_number": antennaNumInt,
		"ant_curr":       antCurr,
		"antenna_option": option,
		"ant_tx":         antTx,
		"ant_rx":         antRx,
		"raw_response":   output,
	})
}

func HandleSetAntenna(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		AntennaNumber int `json:"antenna_number"`
		AntennaOption int `json:"antenna_option"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("Y %d %d", body.AntennaNumber, body.AntennaOption)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// func HandleGetRit(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "j")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"rit": output[0]})
// }

// func HandleSetRit(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("J %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

// func HandleGetXit(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "z")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"xit": output[0]})
// }

// func HandleSetXit(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("Z %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

// --- Morse, DTMF, Voice ---

// func HandleSetMorse(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body struct {
// 		Text string `json:"text"`
// 	}
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Text == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	output, err := pollTrx(trxID, fmt.Sprintf("b %s", body.Text))
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"response": output[0]})
// }

func HandleSendMorse(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		MorseText string `json:"morse_text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.MorseText == "" {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("b %s", body.MorseText)
	output, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"morse_text":   body.MorseText,
		"raw_response": output,
	})
}

func HandleSetMorseStop(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	output, err := pollTrx(trxID, "stop_morse")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}
	common.WriteJSON(w, http.StatusOK, map[string]string{"response": output[0]})
}

func HandleGetMorseWait(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	output, err := pollTrx(trxID, "wait_morse")
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}
	common.WriteJSON(w, http.StatusOK, map[string][]string{"text": output})
}

// func HandleGetDtmf(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	output, err := pollTrx(trxID, "recv_dtmf")
// 	if err != nil || len(output) == 0 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]string{"dtmf": output[0]})
// }

// func HandleSetDtmf(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("send_dtmf %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

// func HandleSetVoiceMem(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
// 	var body ValuePayload
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
// 		return
// 	}
// 	_, err := pollTrx(trxID, fmt.Sprintf("send_voice_mem %s", body.NewValue))
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}
// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }
