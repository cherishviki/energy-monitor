 package config
 
 import (
 	"os"
 
 	"gopkg.in/yaml.v3"
 )
 
 type Config struct {
 	Server   ServerConfig   `yaml:"server"`
 	Database DatabaseConfig `yaml:"database"`
 	TDengine TDengineConfig `yaml:"tdengine"`
 	Redis    RedisConfig    `yaml:"redis"`
 	JWT      JWTConfig      `yaml:"jwt"`
 	AI       AIConfig       `yaml:"ai"`
 }
 
 type ServerConfig struct {
 	Port string `yaml:"port"`
 }
 
 type DatabaseConfig struct {
 	Host     string `yaml:"host"`
 	Port     string `yaml:"port"`
 	User     string `yaml:"user"`
 	Password string `yaml:"password"`
 	DBName   string `yaml:"dbname"`
 }
 
 type TDengineConfig struct {
 	Host string `yaml:"host"`
 	Port string `yaml:"port"`
 }
 
 type RedisConfig struct {
 	Host string `yaml:"host"`
 	Port string `yaml:"port"`
 }
 
 type JWTConfig struct {
 	Secret string `yaml:"secret"`
 }
 
 type AIConfig struct {
 	BaseURL string `yaml:"base_url"`
 }
 
 func Load(path string) (*Config, error) {
 	data, err := os.ReadFile(path)
 	if err != nil {
 		return nil, err
 	}
 	var cfg Config
 	if err := yaml.Unmarshal(data, &cfg); err != nil {
 		return nil, err
 	}
 	return &cfg, nil
 }
