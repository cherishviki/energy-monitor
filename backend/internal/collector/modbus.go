 package collector
 
 import "errors"
 
 type ModbusCollector struct {
 	deviceID int64
 	address  string
 }
 
 func NewModbusCollector(deviceID int64, config string) *ModbusCollector {
 	return &ModbusCollector{deviceID: deviceID, address: config}
 }
 
 func (m *ModbusCollector) Start(config string) error {
 	return nil
 }
 
 func (m *ModbusCollector) Stop() error {
 	return nil
 }
 
 func (m *ModbusCollector) Read() (*DataPoint, error) {
 	return nil, errors.New("modbus not implemented in this version")
 }
