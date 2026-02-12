package service

import (
	"sync"

	"github.com/DatGorzol/currency-api/internal/model"
)

var history = struct {
	sync.RWMutex
	data []model.ConversionRecord
}{
	data: make([]model.ConversionRecord, 0),
}

func AddToHistory(record model.ConversionRecord) {
	history.Lock()
	defer history.Unlock()

	history.data = append(history.data, record)
	if len(history.data) > 100 {
		history.data = history.data[len(history.data)-100:]
	}
}

func GetHistory() []model.ConversionRecord {
	history.RLock()
	defer history.RUnlock()

	records := make([]model.ConversionRecord, len(history.data))
	copy(records, history.data)
	return records
}
