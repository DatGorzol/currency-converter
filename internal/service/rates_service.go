package service

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/DatGorzol/currency-api/internal/model"
)

const apiKey = "3b23829f436f7b07eca2a308"

var ratesCache = struct {
	sync.RWMutex
	data map[string]cachedRate
}{
	data: make(map[string]cachedRate),
}

type cachedRate struct {
	rates   *model.RatesResponse
	expires time.Time
}

const cacheTTL = 10 * time.Minute

type ExchangeAPIResponse struct {
	Result          string             `json:"result"`
	BaseCode        string             `json:"base_code"`
	ConversionRates map[string]float64 `json:"conversion_rates"`
}

var SupportedCurrencies = map[string]bool{
	"USD": true, "EUR": true, "GBP": true, "JPY": true, "AUD": true,
	"CAD": true, "CHF": true, "CNY": true, "SEK": true, "NZD": true,
	"RUB": true,
}

func IsValidCurrencyCode(code string) bool {
	_, ok := SupportedCurrencies[code]
	return ok
}

func GetLatestRates(base string) (*model.RatesResponse, error) {

	// Сначала проверяем кэш
	ratesCache.RLock()
	cached, found := ratesCache.data[base]
	ratesCache.RUnlock()

	if found && time.Now().Before(cached.expires) {
		// fmt.Println("Using cached rates")
		return cached.rates, nil
	}

	// Запрос к API
	url := fmt.Sprintf("https://v6.exchangerate-api.com/v6/%s/latest/%s", apiKey, base)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var apiResp ExchangeAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, err
	}

	rates := &model.RatesResponse{
		Base:  apiResp.BaseCode,
		Rates: apiResp.ConversionRates,
	}

	// Сохраняем в кэш
	ratesCache.Lock()
	ratesCache.data[base] = cachedRate{
		rates:   rates,
		expires: time.Now().Add(cacheTTL),
	}
	ratesCache.Unlock()

	return rates, nil
}

// Конвертация валют с валидацией и округлением
func ConvertCurrency(from, to string, amount float64) (float64, error) {

	if !IsValidCurrencyCode(from) {
		return 0, fmt.Errorf("currency '%s' not supported", from)
	}
	if !IsValidCurrencyCode(to) {
		return 0, fmt.Errorf("currency '%s' not supported", to)
	}

	rates, err := GetLatestRates(from)
	if err != nil {
		return 0, err
	}

	rate, ok := rates.Rates[to]
	if !ok {
		return 0, fmt.Errorf("currency '%s' not found in API response", to)
	}

	// Конвертация с округлением до 2 знаков
	result := math.Round(amount*rate*100) / 100

	return result, nil
}
