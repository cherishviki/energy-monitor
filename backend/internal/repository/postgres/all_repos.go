 package postgres
 
 import (
 	"database/sql"
 )
 
 type AllRepos struct {
 	User       *UserRepo
 	Device     *DeviceRepo
 	Alert      *AlertRepo
 	Energy     *EnergyRepo
 	Production *ProductionRepo
 	Report     *ReportRepo
 }
 
 func NewAllRepos(db *sql.DB) *AllRepos {
 	return &AllRepos{
 		User:       NewUserRepo(db),
 		Device:     NewDeviceRepo(db),
 		Alert:      NewAlertRepo(db),
 		Energy:     NewEnergyRepo(db),
 		Production: NewProductionRepo(db),
 		Report:     NewReportRepo(db),
 	}
 }
