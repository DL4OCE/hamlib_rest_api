package rigctld

import (
	"bufio"
	"encoding/json"
	"fmt"
	"hamlib_rest_api/apihandlers/common"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func pollTrx(trxID int, command string) ([]string, error) {
	targetPort := 4500 + trxID
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", targetPort))
	if err != nil {
		return nil, fmt.Errorf("Could not reach rigctld on port %d", targetPort)
	}
	defer conn.Close()

	_, err = fmt.Fprintf(conn, "%s\n", strings.TrimSpace(command))
	if err != nil {
		return nil, fmt.Errorf("failed to send command: %w", err)
	}

	var lines []string
	scanner := bufio.NewScanner(conn)

	for {
		conn.SetReadDeadline(time.Now().Add(50 * time.Millisecond))

		if !scanner.Scan() {
			break
		}

		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}

		if strings.HasPrefix(text, "RPRT") {
			break
		}

		lines = append(lines, text)
	}

	conn.SetReadDeadline(time.Time{})

	if err := scanner.Err(); err != nil && !os.IsTimeout(err) {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	return lines, nil
}

func pollTrxLarge(trxID int, cmd string) ([]string, error) {
	conn, err := net.Dial("tcp", "localhost:4532")
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))

	// Depending on how your rig backend handles multiplexing or trx selection,
	// ensure the command is transmitted correctly. For standard Hamlib TCP socket,
	// sending the command string directly or with newline works.
	_, err = fmt.Fprintf(conn, "%s\n", cmd)
	if err != nil {
		return nil, err
	}

	var lines []string
	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				if line != "" {
					lines = append(lines, line)
				}
				break
			}
			// If we hit a read timeout or other error after collecting some lines,
			// return what we have instead of failing outright.
			if len(lines) > 0 {
				break
			}
			return nil, err
		}

		// Keep original line endings/spaces for accurate parsing if needed,
		// but check trimmed version for prompt detection.
		lines = append(lines, line)
		cleanLine := strings.TrimSpace(line)

		if strings.HasPrefix(cleanLine, "Rig command:") {
			break
		}
	}

	return lines, nil
}

// func WriteJSON(w http.ResponseWriter, status int, data any) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)
// 	json.NewEncoder(w).Encode(data)
// }

// GET /trx/{trx_id}/frequency -> get_trx_frequency
func HandleGetFrequency(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "f") // Angabe des Hamlib-Befehls für Frequenz
	if err != nil || len(output) == 0 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	// output, err := pollTrx(trxID, "f")
	// if err != nil || len(output) < 1 {
	// 	errMsg := "Failed to get frequency from rigctld"
	// 	if err != nil {
	// 		errMsg = err.Error()
	// 	}

	// 	common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": errMsg})
	// 	return
	// }
	//common.WriteJSON(w, http.StatusOK, map[string]string{"freq": output[0]})
	freq, _ := strconv.Atoi(strings.TrimSpace(output[0]))
	common.WriteJSON(w, http.StatusOK, map[string]any{"frequency": freq})
}

// POST /trx/{trx_id}/frequency -> set_trx_frequency
func HandleSetFrequency(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		Frequency int64 `json:"frequency"` // <--- Als int64 statt string
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Frequency == 0 {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("F %d", body.Frequency)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
	// trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	// // var body map[string]string
	// var body struct {
	// 	NewValue string `json:"newValue"`
	// }
	// if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.NewValue == "" {
	// 	common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
	// 	return
	// }
	// _, err := pollTrx(trxID, "F "+body.NewValue)
	// if err != nil {
	// 	common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
	// 	return
	// }
	// common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// // GET /trx/{trx_id}/mode -> get_trx_mode
// func HandleGetMode(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

// 	output, err := pollTrx(trxID, "m")

// 	// //
// 	// if err != nil {
// 	// 	fmt.Printf("DEBUG: pollTrx error: %v\n", err)
// 	// } else {
// 	// 	fmt.Printf("DEBUG: Received %d lines: %v\n", len(output), output)
// 	// }
// 	// //

// 	if err != nil || len(output) < 2 {
// 		errMsg := "Failed to get mode"
// 		if err != nil {
// 			errMsg = err.Error()
// 		}
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": errMsg})
// 		return
// 	}

// 	common.WriteJSON(w, http.StatusOK, map[string]string{
// 		"mode":     output[0],
// 		"passband": output[1],
// 	})
// }

// // POST /trx/{trx_id}/mode -> set_trx_mode
// func HandleSetMode(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

// 	var body struct {
// 		Mode     string `json:"mode"`
// 		Passband int    `json:"passband"`
// 	}
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Mode == "" || body.Passband == 0 {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
// 		return
// 	}

// 	fullCmd := fmt.Sprintf("M %s %d", body.Mode, body.Passband)
// 	_, err := pollTrx(trxID, fullCmd)
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}

// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetMode(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	output, err := pollTrx(trxID, "m")
	if err != nil || len(output) < 2 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	passband, _ := strconv.Atoi(strings.TrimSpace(output[1]))

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"mode":     strings.TrimSpace(output[0]),
		"passband": passband, // <--- Als int
	})
}

func HandleSetMode(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		Mode     string `json:"mode"`
		Passband int    `json:"passband"` // <--- Als int statt string
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Mode == "" {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("M %s %d", body.Mode, body.Passband)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// GET /trx/{trx_id}/split_frequency -> get_trx_split_frequency
func HandleGetSplitFrequency(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "i")
	if err != nil || len(output) < 1 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]string{"qrg": output[0]})
}

// POST /trx/{trx_id}/split_frequency -> set_trx_split_frequency
func HandleSetSplitFrequency(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		Tx_frequency int `json:"tx_frequency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Tx_frequency == 0 {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("F_VFO VFOB %d", body.Tx_frequency)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// GET /rigs/{trx_id}/split-modes -> get_trx_split_modes
func HandleGetSplitModes(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "X ?")
	if err != nil {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
		return
	}

	var modes []string
	for _, line := range output {
		fields := strings.Fields(line)
		modes = append(modes, fields...)
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"split_modes": modes,
	})
}

// // GET /trx/{trx_id}/split_mode -> get_trx_split_mode
// func HandleGetSplitMode(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

// 	output, err := pollTrx(trxID, "x")
// 	if err != nil || len(output) < 2 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 		return
// 	}

// 	common.WriteJSON(w, http.StatusOK, map[string]string{
// 		"split_mode_name": output[0],
// 		"passband":        output[1],
// 	})
// }

// GET /api/v1/rigs/{trx_id}/split-mode
func HandleGetSplitMode(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	// Befehl 'x' ruft get_split_mode() auf
	output, err := pollTrx(trxID, "x")
	if err != nil || len(output) < 2 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
		return
	}

	parseVal := func(line string) string {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			return strings.TrimSpace(parts[1])
		}
		return strings.TrimSpace(line)
	}

	modeStr := parseVal(output[0])
	passbandInt, _ := strconv.Atoi(parseVal(output[1]))

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"tx_mode":     modeStr,
		"tx_passband": passbandInt, // Als echte Zahl (int) im JSON
	})
}

// // POST /trx/{trx_id}/split_mode -> set_trx_split_mode
// func HandleSetSplitMode(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

// 	var body struct {
// 		SplitModeName string `json:"split_mode_name"`
// 		Passband      string `json:"passband"`
// 	}
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.SplitModeName == "" || body.Passband == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
// 		return
// 	}

// 	fullCmd := fmt.Sprintf("X %s %s", body.SplitModeName, body.Passband)
// 	_, err := pollTrx(trxID, fullCmd)
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}

// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

// POST /api/v1/rigs/{trx_id}/split-mode
func HandleSetSplitMode(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		TxMode     string `json:"tx_mode"`
		TxPassband int    `json:"tx_passband"` // Als echte Zahl (int)
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.TxMode == "" {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	// Befehl 'X' setzt Split-Mode: "X FM 15000"
	fullCmd := fmt.Sprintf("X %s %d", body.TxMode, body.TxPassband)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

// // GET /trx/{trx_id}/split_frequency_mode -> get_trx_split_frequency_mode
// func HandleGetSplitFrequencyMode(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

// 	output, err := pollTrx(trxID, "k")

// 	// common.WriteJSON(w, http.StatusOK, map[string]any{
// 	// 	"raw_output": output,
// 	// 	"length":     len(output),
// 	// })

// 	// if err != nil || len(output) < 3 {
// 	// 	common.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Invalid response"})
// 	// 	return
// 	// }

// 	if err != nil || len(output) < 2 {
// 		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{
// 			"error": "Invalid response from rigctld",
// 			"raw":   output,
// 		})
// 		return
// 	}

// 	extractValue := func(line string) string {
// 		parts := strings.SplitN(line, ":", 2)
// 		if len(parts) == 2 {
// 			return strings.TrimSpace(parts[1])
// 		}
// 		return strings.TrimSpace(line)
// 	}

// 	txFreq := extractValue(output[0])
// 	txMode := ""
// 	txPassband := "0"

// 	if len(output) > 1 {
// 		txMode = extractValue(output[1])
// 	}
// 	if len(output) > 2 {
// 		txPassband = extractValue(output[2])
// 	}

// 	common.WriteJSON(w, http.StatusOK, map[string]string{
// 		"tx_frequency": txFreq,
// 		"tx_mode":      txMode,
// 		"tx_passband":  txPassband,
// 	})

// 	// parseValue := func(line string) string {
// 	// 	parts := strings.SplitN(line, ":", 2)
// 	// 	if len(parts) == 2 {
// 	// 		return strings.TrimSpace(parts[1])
// 	// 	}
// 	// 	return strings.TrimSpace(line)
// 	// }

// 	// common.WriteJSON(w, http.StatusOK, map[string]string{
// 	// 	"tx_frequency": parseValue(output[0]),
// 	// 	"tx_mode":      parseValue(output[1]),
// 	// 	"tx_passband":  parseValue(output[2]),
// 	// })

// 	// common.WriteJSON(w, http.StatusOK, map[string]string{
// 	// 	"frequency": output[0],
// 	// 	"mode":      output[1],
// 	// 	"passband":  output[2],
// 	// })
// }

// POST /trx/{trx_id}/split_frequency_mode -> set_trx_split_frequency_mode
// func HandleSetSplitFrequencyMode(w http.ResponseWriter, r *http.Request) {
// 	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

// 	var body struct {
// 		Frequency string `json:"frequency"`
// 		Mode      string `json:"mode"`
// 		Passband  string `json:"passband"`
// 	}
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Frequency == "" || body.Mode == "" || body.Passband == "" {
// 		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
// 		return
// 	}

// 	fullCmd := fmt.Sprintf("K %s %s %s", body.Frequency, body.Mode, body.Passband)
// 	_, err := pollTrx(trxID, fullCmd)
// 	if err != nil {
// 		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
// 		return
// 	}

// 	common.WriteJSON(w, http.StatusOK, map[string]any{})
// }

func HandleGetSplitFrequencyMode(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))
	output, err := pollTrx(trxID, "k")
	if err != nil || len(output) < 2 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Invalid response"})
		return
	}

	// Rohwerte sauber in Zahlen konvertieren
	txFreq, _ := strconv.Atoi(strings.TrimSpace(output[0]))
	txPassband := 0
	if len(output) > 2 {
		txPassband, _ = strconv.Atoi(strings.TrimSpace(output[2]))
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"tx_frequency": txFreq, // <--- int
		"tx_mode":      strings.TrimSpace(output[1]),
		"tx_passband":  txPassband, // <--- int
	})
}

func HandleSetSplitFrequencyMode(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		Frequency int    `json:"tx_frequency"`
		Mode      string `json:"tx_mode"`
		Passband  int    `json:"tx_passband"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Frequency == 0 || body.Mode == "" {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("K %d %s %d", body.Frequency, body.Mode, body.Passband)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}

func HandleGetSplitVFO(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	output, err := pollTrx(trxID, "s")
	if err != nil || len(output) < 2 {
		common.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Invalid response", "raw": output})
		return
	}

	parseVal := func(line string) string {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			return strings.TrimSpace(parts[1])
		}
		return strings.TrimSpace(line)
	}

	splitInt, _ := strconv.Atoi(parseVal(output[0]))
	txVfo := parseVal(output[1])

	common.WriteJSON(w, http.StatusOK, map[string]any{
		"split":  splitInt,
		"tx_vfo": txVfo,
	})
}

func HandleSetSplitVFO(w http.ResponseWriter, r *http.Request) {
	trxID, _ := strconv.Atoi(r.PathValue("trx_id"))

	var body struct {
		Split int    `json:"split"`
		TxVfo string `json:"tx_vfo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		common.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid or incomplete body JSON"})
		return
	}

	fullCmd := fmt.Sprintf("S %d %s", body.Split, body.TxVfo)
	_, err := pollTrx(trxID, fullCmd)
	if err != nil {
		common.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	common.WriteJSON(w, http.StatusOK, map[string]any{})
}
