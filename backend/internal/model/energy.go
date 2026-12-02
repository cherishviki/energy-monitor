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
