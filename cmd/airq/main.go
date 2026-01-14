package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	CO2File      string `json:"co2File"`
	FanFile      string `json:"fanFile"`
	CO2Threshold int    `json:"co2Threshold"`
	LogFile      string `json:"logFile"`
}

func loadConfig(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func readInt(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(b)))
}

func writeInt(path string, v int) error {
	return os.WriteFile(path, []byte(strconv.Itoa(v)+"\n"), 0644)
}

func appendLog(path, line string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(line + "\n")
	return err
}

func main() {
	cfg, err := loadConfig("config/config.json")
	if err != nil {
		fmt.Println("❌ Config error:", err)
		return
	}

	co2, err := readInt(cfg.CO2File)
	if err != nil {
		fmt.Println("❌ CO2 read error:", err)
		return
	}

	fan, err := readInt(cfg.FanFile)
	if err != nil {
		fmt.Println("❌ Fan read error:", err)
		return
	}

	fmt.Println("CO2:", co2, "ppm")
	fmt.Println("Fan (before):", fan)
	fmt.Println("Threshold:", cfg.CO2Threshold)

	if co2 >= cfg.CO2Threshold && fan == 0 {
		_ = writeInt(cfg.FanFile, 1)
		msg := fmt.Sprintf("%s 🚨 ALERT: CO2=%d ppm -> FAN ON",
			time.Now().Format("2006-01-02 15:04:05"), co2)
		fmt.Println(msg)
		_ = appendLog(cfg.LogFile, msg)
	} else if co2 < cfg.CO2Threshold && fan == 1 {
		_ = writeInt(cfg.FanFile, 0)
		fmt.Println("✅ CO2 ok -> FAN OFF")
	} else {
		fmt.Println("ℹ️ Nothing to change")
	}

	fanAfter, _ := readInt(cfg.FanFile)
	fmt.Println("Fan (after):", fanAfter)
}
