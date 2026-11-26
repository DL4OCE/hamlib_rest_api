package apihandlers

import (
	"encoding/json"
	"hamlib_rest_api/apihandlers/common"
	"hamlib_rest_api/apihandlers/rigctld"
	"hamlib_rest_api/apihandlers/rotctld"
	"net/http"
	"os"
)

type DevicesResponse struct {
	RigctldVersion string                      `json:"rigctld_version"`
	RotctldVersion string                      `json:"rotctld_version"`
	Rigs           []rigctld.TransceiverConfig `json:"rigs"`
	Rotators       []rotctld.RotatorConfig     `json:"rotators"`
}

func HandleGetDevices(w http.ResponseWriter, r *http.Request) {
	// 1. Rigs laden & prüfen
	rigsFile, err1 := os.ReadFile("/etc/hamlib_rest_api/rigctld.json")
	var rigs []rigctld.TransceiverConfig
	if err1 == nil {
		_ = json.Unmarshal(rigsFile, &rigs)
	}
	for i := range rigs {
		if rigctld.IsRigctldInstanceRunning(rigs[i].ID) {
			rigs[i].ServiceStatus = "running"
		} else {
			rigs[i].ServiceStatus = "stopped"
		}
	}
	if rigs == nil {
		rigs = []rigctld.TransceiverConfig{}
	}

	rotsFile, err2 := os.ReadFile("/etc/hamlib_rest_api/rotctld.json")
	var rotators []rotctld.RotatorConfig
	if err2 == nil {
		_ = json.Unmarshal(rotsFile, &rotators)
	}
	for i := range rotators {
		if rotctld.IsRotctldInstanceRunning(rotators[i].ID) {
			rotators[i].ServiceStatus = "running"
		} else {
			rotators[i].ServiceStatus = "stopped"
		}
	}
	if rotators == nil {
		rotators = []rotctld.RotatorConfig{}
	}

	response := DevicesResponse{
		RigctldVersion: rigctld.GetRigctldVersion(),
		RotctldVersion: rotctld.GetRotctldVersion(),
		Rigs:           rigs,
		Rotators:       rotators,
	}

	common.WriteJSON(w, http.StatusOK, response)
}
