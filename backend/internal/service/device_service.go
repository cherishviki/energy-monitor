 package service
 
 import (
 	"github.com/energy-monitor/backend/internal/model"
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 )
 
 type DeviceService struct {
 	deviceRepo *postgres.DeviceRepo
 }
 
 func NewDeviceService(repo *postgres.DeviceRepo) *DeviceService {
 	return &DeviceService{deviceRepo: repo}
 }
 
 func (s *DeviceService) List(page, pageSize int) ([]model.Device, int, error) {
 	return s.deviceRepo.List(page, pageSize)
 }
 
 func (s *DeviceService) GetByID(id int64) (*model.Device, error) {
 	return s.deviceRepo.FindByID(id)
 }
 
 func (s *DeviceService) Create(d *model.Device) (int64, error) {
 	if d.CollectInterval <= 0 {
 		d.CollectInterval = 60
 	}
 	if d.Status == "" {
 		d.Status = "online"
 	}
 	return s.deviceRepo.Create(d)
 }
 
 func (s *DeviceService) Update(d *model.Device) error {
 	return s.deviceRepo.Update(d)
 }
 
 func (s *DeviceService) Delete(id int64) error {
 	return s.deviceRepo.Delete(id)
 }
