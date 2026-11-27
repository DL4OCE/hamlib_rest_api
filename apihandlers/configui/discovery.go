package configui

import (
	"bufio"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type HamlibModel struct {
	ID      int    `json:"id"`
	Mfg     string `json:"mfg"`
	Model   string `json:"model"`
	Version string `json:"version"`
	Status  string `json:"status"`
	Macro   string `json:"macro"`
}

type DeviceEntry struct {
	ID       int    `json:"id"`
	Model    int    `json:"model"`
	Device   string `json:"device"`
	Baudrate int    `json:"baudrate"`
	Port     int    `json:"port"`
}

func listSerialDevices() []string {
	patterns := []string{"/dev/ttyUSB*", "/dev/ttyACM*"}
	var found []string
	for _, p := range patterns {
		matches, err := filepath.Glob(p)
		if err == nil {
			found = append(found, matches...)
		}
	}
	sort.Strings(found)
	return append([]string{"dummy"}, found...)
}

func parseHamlibModels(binName string, args ...string) ([]HamlibModel, error) {
	out, err := exec.Command(binName, args...).Output()
	if err != nil {
		return nil, err
	}

	var models []HamlibModel
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "Rig #") || strings.HasPrefix(line, "Rot #") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		id, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}

		macro := fields[len(fields)-1]
		status := fields[len(fields)-2]
		version := fields[len(fields)-3]
		mfg := fields[1]
		modelName := strings.Join(fields[2:len(fields)-3], " ")

		models = append(models, HamlibModel{
			ID:      id,
			Mfg:     mfg,
			Model:   modelName,
			Version: version,
			Status:  status,
			Macro:   macro,
		})
	}
	return models, scanner.Err()
}
