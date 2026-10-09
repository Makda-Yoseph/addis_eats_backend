package main

import (
	"encoding/json"
	"net/http"
)
func writeJSON( w http.ResponseWriter,StatusCode int, data any){
	b,err := json.Marshal(data)
	if err != nil{
		http.Error(w, "Encoding Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(StatusCode)
	w.Write(b)
}
func ReadJson(w http.ResponseWriter, r *http.Request, data any) error {
	err := json.NewDecoder(r.Body).Decode(data)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Decoding Error"})
		return err
	}
	return nil
}
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, data any) error {
	err := json.NewDecoder(r.Body).Decode(data)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Decoding Error"})
		return err
	}
	return nil
}
 