package configui

import (
	_ "embed"
	"net/http"
)

var controlServicesHTML []byte

func HandleServeEditorUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(controlServicesHTML)
}
