package main

import "math"

type Temperature struct {
	Celsius    float64 `json:"temp_C"`
	Fahrenheit float64 `json:"temp_F"`
	Kelvin     float64 `json:"temp_K"`
}

func NewTemperature(celsius float64) Temperature {
	return Temperature{
		Celsius:    celsius,
		Fahrenheit: math.Round((celsius*1.8+32)*100) / 100,
		Kelvin:     math.Round((celsius+273)*100) / 100,
	}
}
