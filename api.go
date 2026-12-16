package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
)

var zipcodePattern = regexp.MustCompile(`^[0-9]{8}$`)

type Handler struct {
	addressFinder   AddressFinder
	weatherProvider WeatherProvider
}

func NewHandler(addressFinder AddressFinder, weatherProvider WeatherProvider) http.Handler {
	return &Handler{
		addressFinder:   addressFinder,
		weatherProvider: weatherProvider,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeMessage(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var request struct {
		Zipcode string `json:"cep"`
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := decoder.Decode(&request); err != nil {
		writeMessage(w, http.StatusUnprocessableEntity, "invalid zipcode")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeMessage(w, http.StatusUnprocessableEntity, "invalid zipcode")
		return
	}
	if !zipcodePattern.MatchString(request.Zipcode) {
		writeMessage(w, http.StatusUnprocessableEntity, "invalid zipcode")
		return
	}

	address, err := h.addressFinder.Find(r.Context(), request.Zipcode)
	if err != nil {
		if errors.Is(err, ErrAddressNotFound) {
			writeMessage(w, http.StatusNotFound, "can not find zipcode")
			return
		}
		writeMessage(w, http.StatusInternalServerError, "internal server error")
		return
	}

	celsius, err := h.weatherProvider.CurrentCelsius(r.Context(), address.City, address.State)
	if err != nil {
		writeMessage(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, NewTemperature(celsius))
}

func writeMessage(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, struct {
		Message string `json:"message"`
	}{Message: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}
