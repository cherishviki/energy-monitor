 package analysis
 
 type BenchmarkEngine struct{}
 
 func NewBenchmarkEngine() *BenchmarkEngine {
 	return &BenchmarkEngine{}
 }
 
 type BenchmarkResult struct {
 	IndustryAvg float64 `json:"industry_avg"`
 	CompanyAvg  float64 `json:"company_avg"`
 	Deviation   float64 `json:"deviation"`
 	Potential   float64 `json:"potential"`
 }
 
 func (e *BenchmarkEngine) Compare() (*BenchmarkResult, error) {
 	return &BenchmarkResult{}, nil
 }
