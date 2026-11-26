package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestV48RemoteModeContract(t *testing.T) {
	confirmed := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Params struct {
				Arguments map[string]string `json:"arguments"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if request.Params.Arguments["mode"] != "loose" {
			t.Error("mode not forwarded")
		}
		response := map[string]any{"valid": true}
		if confirmed {
			response["mode"] = "loose"
			response["warnings"] = []any{}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"structuredContent": response}})
	}))
	defer server.Close()
	if _, err := checkProd(server.URL, "validate", "argument", "loose"); err == nil {
		t.Fatal("legacy response accepted as loose")
	}
	confirmed = true
	v, err := checkProd(server.URL, "validate", "argument", "loose")
	if err != nil || v.Mode != "loose" || v.Warnings == nil {
		t.Fatal(v, err)
	}
}
