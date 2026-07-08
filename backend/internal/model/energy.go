package model

type EnergyType struct {
 	ID           int64   `json:"id"`
 	TypeCode     string  `json:"type_code"`
 	TypeName     string  `json:"type_name"`
 	Unit         string  `json:"unit"`
 	PricePerUnit float64 `json:"price_per_unit"`
 	CarbonFactor float64 `json:"carbon_factor"`
	Description  string  `json:"description"`
}

type TrendPoint struct {
	Time   string  `json:"time"`
	Value  float64 `json:"value"`
}

type RealtimeReading struct {
	EnergyType string  `json:"energy_type"`
	TypeName   string  `json:"type_name"`
	Unit       string  `json:"unit"`
	Current    float64 `json:"current"`
	Total      float64 `json:"total"`
	Average    float64 `json:"average"`
	Min        float64 `json:"min"`
	Max        float64 `json:"max"`
	Trend      string  `json:"trend"`
	UpdatedAt  string  `json:"updated_at"`
}

// SimulatedUser holds credential info for demo users
type SimulatedUser struct {
	Username string
	Password string
	RoleID   int64
	RealName string
	Status   int
}

var DemoUsers = []SimulatedUser{
	{Username: "manager", Password: "manager123", RoleID: 2, RealName: "运营管理员", Status: 1},
	{Username: "operator", Password: "operator123", RoleID: 3, RealName: "操作员", Status: 1},
	{Username: "viewer", Password: "viewer123", RoleID: 4, RealName: "观察员", Status: 1},
}

type UserCreateRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	RoleID   int64  `json:"role_id"`
	RealName string `json:"real_name"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}
