package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

var ErrAddressNotFound = errors.New("address not found")

type Address struct {
	City  string
	State string
}

type ViaCEPClient struct {
	HTTPClient *http.Client
	BaseURL    string
}

func (c ViaCEPClient) Find(ctx context.Context, zipcode string) (Address, error) {
	baseURL := c.BaseURL
	if baseURL == "" {
		baseURL = "https://viacep.com.br/ws"
	}
	requestURL := strings.TrimRight(baseURL, "/") + "/" + url.PathEscape(zipcode) + "/json/"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return Address{}, fmt.Errorf("create ViaCEP request: %w", err)
	}

	response, err := c.httpClient().Do(request)
	if err != nil {
		return Address{}, fmt.Errorf("query ViaCEP: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return Address{}, ErrAddressNotFound
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return Address{}, fmt.Errorf("ViaCEP returned status %d", response.StatusCode)
	}

	var result struct {
		City  string `json:"localidade"`
		State string `json:"uf"`
		Error bool   `json:"erro"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return Address{}, fmt.Errorf("decode ViaCEP response: %w", err)
	}
	if result.Error || result.City == "" || result.State == "" {
		return Address{}, ErrAddressNotFound
	}
	return Address{City: result.City, State: result.State}, nil
}

type OpenMeteoClient struct {
	HTTPClient   *http.Client
	GeocodingURL string
	WeatherURL   string
}

func (c OpenMeteoClient) CurrentCelsius(ctx context.Context, city, state string) (float64, error) {
	geocodingURL := c.GeocodingURL
	if geocodingURL == "" {
		geocodingURL = "https://geocoding-api.open-meteo.com/v1/search"
	}
	weatherURL := c.WeatherURL
	if weatherURL == "" {
		weatherURL = "https://api.open-meteo.com/v1/forecast"
	}

	geocodingRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, geocodingURL, nil)
	if err != nil {
		return 0, fmt.Errorf("create geocoding request: %w", err)
	}
	query := geocodingRequest.URL.Query()
	query.Set("name", city+", "+state+", Brazil")
	query.Set("count", "1")
	query.Set("language", "en")
	query.Set("format", "json")
	geocodingRequest.URL.RawQuery = query.Encode()

	geocodingResponse, err := c.httpClient().Do(geocodingRequest)
	if err != nil {
		return 0, fmt.Errorf("query Open-Meteo geocoding: %w", err)
	}
	defer geocodingResponse.Body.Close()
	if geocodingResponse.StatusCode < 200 || geocodingResponse.StatusCode >= 300 {
		return 0, fmt.Errorf("Open-Meteo geocoding returned status %d", geocodingResponse.StatusCode)
	}
	var locationResult struct {
		Results []struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"results"`
	}
	if err := json.NewDecoder(geocodingResponse.Body).Decode(&locationResult); err != nil {
		return 0, fmt.Errorf("decode Open-Meteo geocoding response: %w", err)
	}
	if len(locationResult.Results) == 0 {
		return 0, errors.New("location not found by Open-Meteo")
	}

	weatherRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, weatherURL, nil)
	if err != nil {
		return 0, fmt.Errorf("create weather request: %w", err)
	}
	weatherQuery := weatherRequest.URL.Query()
	weatherQuery.Set("latitude", fmt.Sprintf("%f", locationResult.Results[0].Latitude))
	weatherQuery.Set("longitude", fmt.Sprintf("%f", locationResult.Results[0].Longitude))
	weatherQuery.Set("current", "temperature_2m")
	weatherQuery.Set("temperature_unit", "celsius")
	weatherRequest.URL.RawQuery = weatherQuery.Encode()

	weatherResponse, err := c.httpClient().Do(weatherRequest)
	if err != nil {
		return 0, fmt.Errorf("query Open-Meteo weather: %w", err)
	}
	defer weatherResponse.Body.Close()
	if weatherResponse.StatusCode < 200 || weatherResponse.StatusCode >= 300 {
		return 0, fmt.Errorf("Open-Meteo weather returned status %d", weatherResponse.StatusCode)
	}
	var weatherResult struct {
		Current struct {
			Temperature float64 `json:"temperature_2m"`
		} `json:"current"`
	}
	if err := json.NewDecoder(weatherResponse.Body).Decode(&weatherResult); err != nil {
		return 0, fmt.Errorf("decode Open-Meteo weather response: %w", err)
	}
	return weatherResult.Current.Temperature, nil
}

func (c ViaCEPClient) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

func (c OpenMeteoClient) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}
