package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(helloHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Code de statut incorrect : attendu %v, obtenu %v", http.StatusOK, status)
	}

	expected := "Serveur Go opérationnel"
	if rr.Body.String() != expected {
		t.Errorf("Body incorrect : attendu %v, obtenu %v", expected, rr.Body.String())
	}
}
