 package ai
 
 import (
 	"bytes"
 	"encoding/json"
 	"net/http"
 	"time"
 
 	"github.com/energy-monitor/backend/pkg/config"
 	"github.com/energy-monitor/backend/pkg/logger"
 )
 
 type Client struct {
 	baseURL string
 	http    *http.Client
 }
 
 func NewClient(cfg *config.AIConfig) *Client {
 	return &Client{
 		baseURL: cfg.BaseURL,
 		http:    &http.Client{Timeout: 30 * time.Second},
 	}
 }
 
 func (c *Client) DetectAnomaly(deviceID int64, values []float64) (map[string]interface{}, error) {
 	body, _ := json.Marshal(map[string]interface{}{"device_id": deviceID, "values": values})
 	resp, err := c.http.Post(c.baseURL+"/api/anomaly/detect", "application/json", bytes.NewReader(body))
 	if err != nil {
 		logger.Warn.Printf("AI anomaly detection unavailable: %v", err)
 		return nil, err
 	}
 	defer resp.Body.Close()
 	var result map[string]interface{}
 	json.NewDecoder(resp.Body).Decode(&result)
 	return result, nil
 }
 
 func (c *Client) OptimizeSchedule(params map[string]interface{}) (map[string]interface{}, error) {
 	body, _ := json.Marshal(params)
 	resp, err := c.http.Post(c.baseURL+"/api/schedule/optimize", "application/json", bytes.NewReader(body))
 	if err != nil {
 		logger.Warn.Printf("AI schedule optimization unavailable: %v", err)
 		return nil, err
 	}
 	defer resp.Body.Close()
 	var result map[string]interface{}
 	json.NewDecoder(resp.Body).Decode(&result)
 	return result, nil
 }
 
 func (c *Client) RecommendPlan(context map[string]interface{}) (map[string]interface{}, error) {
 	body, _ := json.Marshal(context)
 	resp, err := c.http.Post(c.baseURL+"/api/recommend/plan", "application/json", bytes.NewReader(body))
 	if err != nil {
 		logger.Warn.Printf("AI recommendation unavailable: %v", err)
 		return nil, err
 	}
 	defer resp.Body.Close()
 	var result map[string]interface{}
 	json.NewDecoder(resp.Body).Decode(&result)
 	return result, nil
 }
