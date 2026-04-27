package lib

/**
*** FILE: config.go
***   handle config.json <===> Config
**/

import (
	"encoding/json"
	"log"
	"os"
)

type Config struct {
	Server struct {
		Host              interface{}       `json:"host"`
		Port              int               `json:"port"`
		Prefix            string            `json:"prefix"`
		History           int               `json:"history"`
		HistoryFile       string            `json:"historyFile"`
		StorageDir        string            `json:"storageDir"`
		Auth              interface{}       `json:"auth"`
		RoomAuth          map[string]string `json:"roomAuth"`
		Cert              string            `json:"cert"`
		Key               string            `json:"key"`
		RoomList          bool              `json:"roomList"`
		RoomCleanup       int               `json:"roomCleanup"`
		CORSAllowedOrigins []string         `json:"corsAllowedOrigins"`
		RateLimit         int               `json:"rateLimit"`
		RateLimitBurst    int               `json:"rateLimitBurst"`
	} `json:"server"`
	Text struct {
		Limit int `json:"limit"` //done
	} `json:"text"`
	File struct {
		Expire         int `json:"expire"` //done
		Chunk          int `json:"chunk"`  //done, but no limit
		Limit          int `json:"limit"`  //done
		CleanupInterval int `json:"cleanupInterval"` //done
	} `json:"file"`
}

// var config_path = "config.json"

func load_config(configPath string) (*Config, error) {
	if configPath == "" {
		configPath = "config.json" // 默认配置文件名
	}
	log.Printf("尝试从以下路径加载配置文件: %s\n", configPath)

	defaultConf := defaultConfig()
	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Printf("无法读取配置文件 '%s': %v. 将使用默认配置.\n", configPath, err)
		// 将默认配置写入文件，如果它不存在或无法读取
		defaultData, marshalErr := json.MarshalIndent(defaultConf, "", "  ")
		if marshalErr == nil {
			if writeErr := os.WriteFile(configPath, defaultData, 0644); writeErr == nil {
				log.Printf("已将默认配置写入: %s\n", configPath)
			} else {
				log.Printf("无法写入默认配置文件 '%s': %v\n", configPath, writeErr)
			}
		}
		return defaultConf, nil // 返回默认配置，不视为致命错误
	}

	// 使用默认配置作为基础，然后用文件中的值覆盖它
	conf := defaultConfig()
	if err := json.Unmarshal(data, conf); err != nil {
		log.Printf("无法解析配置文件 '%s': %v. 将使用默认配置.\n", configPath, err)
		return defaultConf, nil // 返回默认配置，不视为致命错误
	}

	log.Printf("配置文件 %s 加载成功。\n", configPath)
	return conf, nil
}

func defaultConfig() *Config {
	// 检测是否在 OpenWrt 环境中运行
	historyFile := "history.json"
	storageDir := "./uploads"

	// 如果配置文件路径包含 /etc/cloud-clipboard，则认为是 OpenWrt 环境
	if isOpenWrtEnv() {
		historyFile = "/etc/cloud-clipboard/data/history.json"
		storageDir = "/etc/cloud-clipboard/data/upload"
	}

	return &Config{
		Server: struct {
			Host              interface{}       `json:"host"`
			Port              int               `json:"port"`
			Prefix            string            `json:"prefix"`
			History           int               `json:"history"`
			HistoryFile       string            `json:"historyFile"`
			StorageDir        string            `json:"storageDir"`
			Auth              interface{}       `json:"auth"`
			RoomAuth          map[string]string `json:"roomAuth"`
			Cert              string            `json:"cert"`
			Key               string            `json:"key"`
			RoomList          bool              `json:"roomList"`
			RoomCleanup       int               `json:"roomCleanup"`
			CORSAllowedOrigins []string         `json:"corsAllowedOrigins"`
			RateLimit         int               `json:"rateLimit"`
			RateLimitBurst    int               `json:"rateLimitBurst"`
		}{
			Host:              []string{"0.0.0.0"},
			Port:              9501,
			Prefix:            "",
			History:           100,
			HistoryFile:       historyFile,
			StorageDir:        storageDir,
			Auth:              false,
			RoomAuth:          map[string]string{},
			Cert:              "",
			Key:               "",
			RoomList:          false, // 默认关闭房间列表功能
			RoomCleanup:       3600,  // 默认1小时清理一次空房间
			CORSAllowedOrigins: []string{"*"}, // 默认允许所有来源
			RateLimit:         0,     // 默认禁用速率限制
			RateLimitBurst:    0,     // 当 RateLimit 为 0 时无效
		},
		Text: struct {
			Limit int `json:"limit"`
		}{
			Limit: 4096,
		},
		File: struct {
			Expire          int `json:"expire"`
			Chunk           int `json:"chunk"`
			Limit           int `json:"limit"`
			CleanupInterval int `json:"cleanupInterval"`
		}{
			Expire:          3600,
			Chunk:           1 * _MB,
			Limit:           256 * _MB,
			CleanupInterval: 86400, // 默认1天清理一次过期文件
		},
	}
}

// 检测是否在 OpenWrt 环境
func isOpenWrtEnv() bool {
	// 方法1: 检查特定文件是否存在
	if _, err := os.Stat("/etc/openwrt_release"); err == nil {
		return true
	}

	// 方法2: 检查环境变量
	if os.Getenv("OPENWRT_ENV") == "1" {
		return true
	}

	// 方法3: 检查是否从标准路径启动
	if _, err := os.Stat("/etc/config/cloud-clipboard"); err == nil {
		return true
	}

	return false
}
