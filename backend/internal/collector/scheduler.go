 package collector
 
 import (
 	"log"
 	"time"
 
 	"github.com/energy-monitor/backend/internal/model"
 )
 
 type Scheduler struct {
 	gateway *Gateway
 	tickers map[int64]*time.Ticker
 }
 
 func NewScheduler(gateway *Gateway) *Scheduler {
 	return &Scheduler{
 		gateway: gateway,
 		tickers: make(map[int64]*time.Ticker),
 	}
 }
 
 func (s *Scheduler) AddTask(device *model.Device) {
 	interval := time.Duration(device.CollectInterval) * time.Second
 	ticker := time.NewTicker(interval)
 	s.tickers[device.ID] = ticker
 	go func() {
 		for range ticker.C {
 			log.Printf("Collecting data from device %d", device.ID)
 		}
 	}()
 	log.Printf("Scheduled collection for device %d every %ds", device.ID, device.CollectInterval)
 }
 
 func (s *Scheduler) RemoveTask(deviceID int64) {
 	if ticker, ok := s.tickers[deviceID]; ok {
 		ticker.Stop()
 		delete(s.tickers, deviceID)
 	}
 }
