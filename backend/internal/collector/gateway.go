 package collector
 
 import (
 	"log"
 	"sync"
 	"time"
 
 	"github.com/energy-monitor/backend/internal/model"
 )
 
 type DataPoint struct {
 	DeviceID    int64
 	EnergyType  string
 	Value       float64
 	Total       float64
 	Timestamp   time.Time
 	Quality     int
 }
 
 type Collector interface {
 	Start(config string) error
 	Stop() error
 	Read() (*DataPoint, error)
 }
 
 type Gateway struct {
 	mu         sync.RWMutex
 	collectors map[int64]Collector
 	dataChan   chan *DataPoint
 }
 
 func NewGateway() *Gateway {
 	return &Gateway{
 		collectors: make(map[int64]Collector),
 		dataChan:   make(chan *DataPoint, 1000),
 	}
 }
 
 func (g *Gateway) Register(device *model.Device) error {
 	g.mu.Lock()
 	defer g.mu.Unlock()
 	log.Printf("Registering collector for device %d (%s)", device.ID, device.DeviceName)
 	return nil
 }
 
 func (g *Gateway) Unregister(deviceID int64) {
 	g.mu.Lock()
 	defer g.mu.Unlock()
 	delete(g.collectors, deviceID)
 }
 
 func (g *Gateway) DataChannel() <-chan *DataPoint {
 	return g.dataChan
 }
