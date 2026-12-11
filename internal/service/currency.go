package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ResultHTTP struct {
	Valute string             `json:"base"`
	Count  map[string]float64 `json:"rates"`
}

type Currency struct {
	APIkey string
	Client http.Client
}

func ReadyEmployee(APIkey string) *Currency {
	return &Currency{
		APIkey: APIkey,
		Client: http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *Currency) GetRates() (map[string]float64, error) {
	res, err := http.Get(s.APIkey)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	read, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var data ResultHTTP

	err = json.Unmarshal(read, &data)
	if err != nil {
		return nil, err
	}
	data.Count["RUB"] = 1.0
	return data.Count, nil
}

func (s *Currency) Convert(amount float64, fromCode, toCode string) (float64, error) {
	rates, err := s.GetRates()
	if err != nil {
		return 0, err
	}

	fromRate, ok := rates[fromCode]
	if !ok || fromRate == 0 {
		return 0, fmt.Errorf("Валюта %s не найдена", fromCode)
	}

	toRate, ok := rates[toCode]
	if !ok || toRate == 0 {
		return 0, fmt.Errorf("Валюта %s не найдена", fromCode)
	}

	resultSumma := (amount / fromRate) * toRate

	return resultSumma, nil
}
