 package postgres
 
 import (
 	"database/sql"
 	"github.com/energy-monitor/backend/internal/model"
 )
 
 type DeviceRepo struct {
 	db *sql.DB
 }
 
 func NewDeviceRepo(db *sql.DB) *DeviceRepo {
 	return &DeviceRepo{db: db}
 }
 
 func (r *DeviceRepo) List(page, pageSize int) ([]model.Device, int, error) {
 	var total int
 	r.db.QueryRow("SELECT COUNT(*) FROM devices").Scan(&total)
 	offset := (page - 1) * pageSize
 	rows, err := r.db.Query("SELECT id, device_name, device_code, energy_type_id, line_id, protocol_type, COALESCE(protocol_config,'{}'), COALESCE(location,''), status, collect_interval, last_reading_time, created_at FROM devices ORDER BY id LIMIT $1 OFFSET $2", pageSize, offset)
 	if err != nil {
 		return nil, 0, err
 	}
 	defer rows.Close()
 	var devices []model.Device
 	for rows.Next() {
 		var d model.Device
 		if err := rows.Scan(&d.ID, &d.DeviceName, &d.DeviceCode, &d.EnergyTypeID, &d.LineID, &d.ProtocolType, &d.ProtocolConfig, &d.Location, &d.Status, &d.CollectInterval, &d.LastReadingTime, &d.CreatedAt); err != nil {
 			return nil, 0, err
 		}
 		devices = append(devices, d)
 	}
 	return devices, total, nil
 }
 
 func (r *DeviceRepo) FindByID(id int64) (*model.Device, error) {
 	d := &model.Device{}
 	err := r.db.QueryRow("SELECT id, device_name, device_code, energy_type_id, line_id, protocol_type, COALESCE(protocol_config,'{}'), COALESCE(location,''), status, collect_interval, last_reading_time, created_at FROM devices WHERE id=$1", id).
 		Scan(&d.ID, &d.DeviceName, &d.DeviceCode, &d.EnergyTypeID, &d.LineID, &d.ProtocolType, &d.ProtocolConfig, &d.Location, &d.Status, &d.CollectInterval, &d.LastReadingTime, &d.CreatedAt)
 	return d, err
 }
 
 func (r *DeviceRepo) Create(d *model.Device) (int64, error) {
 	var id int64
 	err := r.db.QueryRow("INSERT INTO devices(device_name, device_code, energy_type_id, line_id, protocol_type, protocol_config, location, collect_interval) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id",
 		d.DeviceName, d.DeviceCode, d.EnergyTypeID, d.LineID, d.ProtocolType, d.ProtocolConfig, d.Location, d.CollectInterval).Scan(&id)
 	return id, err
 }
 
 func (r *DeviceRepo) Update(d *model.Device) error {
 	_, err := r.db.Exec("UPDATE devices SET device_name=$1, device_code=$2, energy_type_id=$3, line_id=$4, protocol_type=$5, protocol_config=$6, location=$7, collect_interval=$8, status=$9 WHERE id=$10",
 		d.DeviceName, d.DeviceCode, d.EnergyTypeID, d.LineID, d.ProtocolType, d.ProtocolConfig, d.Location, d.CollectInterval, d.Status, d.ID)
 	return err
 }
 
 func (r *DeviceRepo) Delete(id int64) error {
 	_, err := r.db.Exec("DELETE FROM devices WHERE id=$1", id)
 	return err
 }
