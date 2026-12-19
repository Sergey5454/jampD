package diagnostics

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// ReportManager управляет сбором диагностических отчётов
type ReportManager struct {
	logDir string
}

// NewReportManager создает менеджер отчётов
func NewReportManager(logDir string) *ReportManager {
	return &ReportManager{
		logDir: logDir,
	}
}

// Collect собирает диагностический отчёт
func (rm *ReportManager) Collect() (*Report, error) {
	report := &Report{
		Timestamp: time.Now(),
		Hostname:  "unknown",
		Version:   "0.1.0",
		OS:        "windows",
	}

	// Получаем hostname
	hostname, err := os.Hostname()
	if err == nil {
		report.Hostname = hostname
	}

	// Собираем информацию о системе
	report.SystemInfo = rm.collectSystemInfo()

	// Собираем логи (последние 1000 строк)
	report.Logs = rm.collectLogs()

	// Собираем сетевую информацию
	report.NetworkInfo = rm.collectNetworkInfo()

	return report, nil
}

// Save сохраняет отчёт в файл
func (rm *ReportManager) Save(report *Report) (string, error) {
	if rm.logDir == "" {
		rm.logDir = "."
	}

	filename := fmt.Sprintf("jampd-diagnostic-%s.json",
		time.Now().Format("20060102-150405"))

	path := fmt.Sprintf("%s/%s", rm.logDir, filename)

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal report: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return "", fmt.Errorf("write report: %w", err)
	}

	return path, nil
}

// collectSystemInfo собирает информацию о системе
func (rm *ReportManager) collectSystemInfo() map[string]string {
	info := map[string]string{
		"os":      "windows",
		"arch":    "amd64",
		"goroutines": "unknown",
	}
	// TODO: добавить больше системной информации
	return info
}

// collectLogs собирает последние логи
func (rm *ReportManager) collectLogs() []string {
	// TODO: прочитать лог-файл
	return []string{}
}

// collectNetworkInfo собирает сетевую информацию
func (rm *ReportManager) collectNetworkInfo() map[string]interface{} {
	info := map[string]interface{}{
		"interfaces": []string{},
		"routes":     []string{},
	}
	// TODO: добавить реальную сетевую информацию
	return info
}

// Report — полный диагностический отчёт
type Report struct {
	Timestamp  time.Time            `json:"timestamp"`
	Hostname   string               `json:"hostname"`
	Version    string               `json:"version"`
	OS         string               `json:"os"`
	SystemInfo map[string]string    `json:"system_info"`
	Logs       []string             `json:"logs"`
	NetworkInfo map[string]interface{} `json:"network_info"`
}
