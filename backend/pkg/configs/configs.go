package configs

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

var Conf = &Config{}

type ServerConfig struct {
	RunMode      string        `mapstructure:"RunMode"`
	HTTPPort     string        `mapstructure:"HTTPPort"`
	ReadTimeout  time.Duration `mapstructure:"ReadTimeout"`
	WriteTimeout time.Duration `mapstructure:"WriteTimeout"`
}

type AppConfig struct {
	DefaultPageSize       int           `mapstructure:"DefaultPageSize"`
	MaxPageSize           int           `mapstructure:"MaxPageSize"`
	ServerShutdownTimeout time.Duration `mapstructure:"ServerShutdownTimeout"`
}

type LogConfig struct {
	LogSavePath string `mapstructure:"LogSavePath"`
	LogFileName string `mapstructure:"LogFileName"`
	MaxSize     int    `mapstructure:"MaxSize"`
	MaxBackups  int    `mapstructure:"MaxBackups"`
	Compress    bool   `mapstructure:"Compress"`
	Level       string `mapstructure:"Level"`
}

type DatabaseConfig struct {
	DBType       string `mapstructure:"DBType"`
	UserName     string `mapstructure:"UserName"`
	Password     string `mapstructure:"Password"`
	Host         string `mapstructure:"Host"`
	DBName       string `mapstructure:"DBName"`
	Charset      string `mapstructure:"Charset"`
	ParseTime    bool   `mapstructure:"ParseTime"`
	MaxIdleConns int    `mapstructure:"MaxIdleConns"`
	MaxOpenConns int    `mapstructure:"MaxOpenConns"`
	MigrationURL string `mapstructure:"MigrationURL"`
}

type RatelimitConfig struct {
	Enable          bool    `mapstructure:"Enable"`
	ConfigFile      string  `mapstructure:"ConfigFile"`
	CPULoadThresh   float64 `mapstructure:"CPULoadThresh"`
	CPULoadStrategy int     `mapstructure:"CPULoadStrategy"`
}

type Config struct {
	Server    ServerConfig    `mapstructure:"Server"`
	App       AppConfig       `mapstructure:"App"`
	Log       LogConfig       `mapstructure:"Log"`
	Database  DatabaseConfig  `mapstructure:"Database"`
	Ratelimit RatelimitConfig `mapstructure:"Ratelimit"`
}

func Load(cfgFile string) error {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.AddConfigPath("configs/")
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(`.`, `_`))

	err := viper.ReadInConfig()
	if err != nil {
		return err
	}
	err = viper.Unmarshal(Conf)
	if err != nil {
		return err
	}

	return nil
}
