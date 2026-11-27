package configui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	rigConfigPath = "/etc/hamlib_rest_api/rigctld.json"
	rotConfigPath = "/etc/hamlib_rest_api/rotctld.json"
)

func readConfigFile(path string) ([]DeviceEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []DeviceEntry{}, nil
		}
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return []DeviceEntry{}, nil
	}
	var items []DeviceEntry
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})
	return items, nil
}

func writeConfigFileAtomic(path string, items []DeviceEntry) error {
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})
	payload, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	payload = append(payload, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp(dir, ".tmp-*.json")
	if err != nil {
		return err
	}
	tmpName := tmpFile.Name()

	if _, err := tmpFile.Write(payload); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

func unitName(kind string, id int) string {
	if kind == "rig" {
		return fmt.Sprintf("rigctld@%d.service", id)
	}
	return fmt.Sprintf("rotctld@%d.service", id)
}

func isUnitActive(unit string) bool {
	err := exec.Command("sudo", "systemctl", "is-active", "--quiet", unit).Run()
	return err == nil
}

func syncAndRestartIfActive(kind string, id int) error {
	_ = exec.Command("sudo", "systemctl", "daemon-reload").Run()
	unit := unitName(kind, id)
	if isUnitActive(unit) {
		out, err := exec.Command("sudo", "systemctl", "restart", unit).CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s: %s", err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func stopAndDisableUnit(kind string, id int) {
	unit := unitName(kind, id)
	_ = exec.Command("sudo", "systemctl", "stop", unit).Run()
	_ = exec.Command("sudo", "systemctl", "disable", unit).Run()
	_ = exec.Command("sudo", "systemctl", "daemon-reload").Run()
}

func HandleGetEditorMetadata(w http.ResponseWriter, r *http.Request) {
	rigModels, err := parseHamlibModels("rigctl", "-list")
	if err != nil {
		rigModels = []HamlibModel{}
	}
	rotModels, err := parseHamlibModels("rotctl", "-l")
	if err != nil {
		rotModels = []HamlibModel{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"rig_models": rigModels,
		"rot_models": rotModels,
		"devices":    listSerialDevices(),
	})
}

func HandleGetRigConfig(w http.ResponseWriter, r *http.Request) {
	handleGetConfig(w, rigConfigPath)
}

func HandleGetRotConfig(w http.ResponseWriter, r *http.Request) {
	handleGetConfig(w, rotConfigPath)
}

func handleGetConfig(w http.ResponseWriter, path string) {
	items, err := readConfigFile(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

func HandleSaveRigInstance(w http.ResponseWriter, r *http.Request) {
	handleSaveInstance(w, r, "rig", rigConfigPath, 4500)
}

func HandleSaveRotInstance(w http.ResponseWriter, r *http.Request) {
	handleSaveInstance(w, r, "rot", rotConfigPath, 4600)
}

func handleSaveInstance(w http.ResponseWriter, r *http.Request, kind, path string, basePort int) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 0 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var entry DeviceEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	entry.ID = id
	entry.Port = basePort + id
	if entry.Baudrate <= 0 {
		entry.Baudrate = 9600
	}
	if strings.TrimSpace(entry.Device) == "" {
		entry.Device = "dummy"
	}

	items, err := readConfigFile(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	updated := false
	for i := range items {
		if items[i].ID == id {
			items[i] = entry
			updated = true
			break
		}
	}
	if !updated {
		items = append(items, entry)
	}

	if err := writeConfigFileAtomic(path, items); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := syncAndRestartIfActive(kind, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(entry)
}

func HandleDeleteRigInstance(w http.ResponseWriter, r *http.Request) {
	handleDeleteInstance(w, r, "rig", rigConfigPath)
}

func HandleDeleteRotInstance(w http.ResponseWriter, r *http.Request) {
	handleDeleteInstance(w, r, "rot", rotConfigPath)
}

func handleDeleteInstance(w http.ResponseWriter, r *http.Request, kind, path string) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 0 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	stopAndDisableUnit(kind, id)

	items, err := readConfigFile(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	filtered := make([]DeviceEntry, 0, len(items))
	for _, it := range items {
		if it.ID != id {
			filtered = append(filtered, it)
		}
	}

	if err := writeConfigFileAtomic(path, filtered); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func HandleRestartRigService(w http.ResponseWriter, r *http.Request) {
	handleServiceControl(w, r, "rig", "restart")
}

func HandleRestartRotService(w http.ResponseWriter, r *http.Request) {
	handleServiceControl(w, r, "rot", "restart")
}

func handleServiceControl(w http.ResponseWriter, r *http.Request, kind, action string) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 0 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	unit := unitName(kind, id)
	out, err := exec.Command("sudo", "systemctl", action, unit).CombinedOutput()
	if err != nil {
		http.Error(w, strings.TrimSpace(string(out)), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "unit": unit, "action": action})
}
