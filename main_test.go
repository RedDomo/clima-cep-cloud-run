package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type addressFinderFunc func(context.Context, string) (Address, error)

func (f addressFinderFunc) Find(ctx context.Context, zipcode string) (Address, error) {
	return f(ctx, zipcode)
}

type weatherProviderFunc func(context.Context, string, string) (float64, error)

func (f weatherProviderFunc) CurrentCelsius(ctx context.Context, city, state string) (float64, error) {
	return f(ctx, city, state)
}

func TestNewTemperature(t *testing.T) {
	got := NewTemperature(28.5)
	if got.Celsius != 28.5 || got.Fahrenheit != 83.3 || got.Kelvin != 301.5 {
		t.Fatalf("NewTemperature(28.5) = %+v, want Celsius 28.5, Fahrenheit 83.3, Kelvin 301.5", got)
	}
}

func TestHandlerSuccess(t *testing.T) {
	handler := NewHandler(
		addressFinderFunc(func(_ context.Context, zipcode string) (Address, error) {
			if zipcode != "01001000" {
				t.Fatalf("Find zipcode = %q, want 01001000", zipcode)
			}
			return Address{City: "Sao Paulo", State: "SP"}, nil
		}),
		weatherProviderFunc(func(_ context.Context, city, state string) (float64, error) {
			if city != "Sao Paulo" || state != "SP" {
				t.Fatalf("weather location = %q, %q, want Sao Paulo, SP", city, state)
			}
			return 28.5, nil
		}),
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"cep":"01001000"}`)))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var got Temperature
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got != (Temperature{Celsius: 28.5, Fahrenheit: 83.3, Kelvin: 301.5}) {
		t.Fatalf("response = %+v, want converted temperatures", got)
	}
}

func TestHandlerRejectsInvalidZipcode(t *testing.T) {
	handler := NewHandler(
		addressFinderFunc(func(context.Context, string) (Address, error) {
			t.Fatal("address lookup must not run for invalid CEP")
			return Address{}, nil
		}),
		weatherProviderFunc(func(context.Context, string, string) (float64, error) {
			t.Fatal("weather lookup must not run for invalid CEP")
			return 0, nil
		}),
	)

	for _, zipcode := range []string{"123", "1234567a", "123456789", ""} {
		t.Run(zipcode, func(t *testing.T) {
			response := httptest.NewRecorder()
			body := `{"cep":"` + zipcode + `"}`
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
			if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), "invalid zipcode") {
				t.Fatalf("response = %d %q, want 422 invalid zipcode", response.Code, response.Body.String())
			}
		})
	}
}

func TestHandlerNotFound(t *testing.T) {
	handler := NewHandler(
		addressFinderFunc(func(context.Context, string) (Address, error) {
			return Address{}, ErrAddressNotFound
		}),
		weatherProviderFunc(func(context.Context, string, string) (float64, error) {
			t.Fatal("weather lookup must not run when CEP is not found")
			return 0, nil
		}),
	)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"cep":"99999999"}`)))
	if response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), "can not find zipcode") {
		t.Fatalf("response = %d %q, want 404 can not find zipcode", response.Code, response.Body.String())
	}
}

func TestHandlerRejectsInvalidJSONAndMethod(t *testing.T) {
	handler := NewHandler(
		addressFinderFunc(func(context.Context, string) (Address, error) { return Address{}, nil }),
		weatherProviderFunc(func(context.Context, string, string) (float64, error) { return 0, nil }),
	)
	for _, test := range []struct {
		name   string
		method string
		body   string
		status int
	}{
		{name: "invalid json", method: http.MethodPost, body: "{", status: http.StatusUnprocessableEntity},
		{name: "extra json", method: http.MethodPost, body: `{"cep":"01001000"} {}`, status: http.StatusUnprocessableEntity},
		{name: "wrong method", method: http.MethodGet, status: http.StatusMethodNotAllowed},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(test.method, "/", strings.NewReader(test.body)))
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
		})
	}
}

func TestViaCEPClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/01001000/json/" {
			t.Errorf("request path = %q, want /01001000/json/", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"localidade":"Sao Paulo","uf":"SP"}`))
	}))
	defer server.Close()

	address, err := (ViaCEPClient{HTTPClient: server.Client(), BaseURL: server.URL}).Find(context.Background(), "01001000")
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}
	if address != (Address{City: "Sao Paulo", State: "SP"}) {
		t.Fatalf("address = %+v, want Sao Paulo/SP", address)
	}
}

func TestViaCEPNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"erro":true}`))
	}))
	defer server.Close()

	_, err := (ViaCEPClient{HTTPClient: server.Client(), BaseURL: server.URL}).Find(context.Background(), "99999999")
	if !errors.Is(err, ErrAddressNotFound) {
		t.Fatalf("Find error = %v, want ErrAddressNotFound", err)
	}
}

func TestOpenMeteoClient(t *testing.T) {
	var weatherRequested bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/geocoding":
			if r.URL.Query().Get("name") != "Sao Paulo, SP, Brazil" {
				t.Errorf("geocoding name = %q", r.URL.Query().Get("name"))
			}
			_, _ = w.Write([]byte(`{"results":[{"latitude":-23.55,"longitude":-46.63}]}`))
		case "/forecast":
			weatherRequested = true
			if r.URL.Query().Get("latitude") != "-23.550000" ||
				r.URL.Query().Get("longitude") != "-46.630000" ||
				r.URL.Query().Get("current") != "temperature_2m" ||
				r.URL.Query().Get("temperature_unit") != "celsius" {
				t.Errorf("unexpected weather query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"current":{"temperature_2m":28.5}}`))
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := OpenMeteoClient{
		HTTPClient:   server.Client(),
		GeocodingURL: server.URL + "/geocoding",
		WeatherURL:   server.URL + "/forecast",
	}
	temperature, err := client.CurrentCelsius(context.Background(), "Sao Paulo", "SP")
	if err != nil {
		t.Fatalf("CurrentCelsius returned error: %v", err)
	}
	if temperature != 28.5 || !weatherRequested {
		t.Fatalf("temperature = %v, weather requested = %v; want 28.5 and true", temperature, weatherRequested)
	}
}
