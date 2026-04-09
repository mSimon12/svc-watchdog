package main

import (
	"fmt"
	"log/slog"
	"monitor/svc_watchdog"
	"time"
)

func init() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
	slog.Info("Initializing Endpoint Monitor!")
}

func main() {
	startEndpointMonitor()
}

func alarmHandler(failedEndpointChan chan string) {
	for {
		failedEndpoint := <-failedEndpointChan
		slog.Info(fmt.Sprintf("ALARM: Endpoint %s is down!\n", failedEndpoint))
	}
}

func startEndpointMonitor() {
	appConfig := loadConfig("config.json")
	slog.Info("Starting Endpoint Monitor!")

	failedEndpointChan := make(chan string)
	go alarmHandler(failedEndpointChan)
	watcher := svc_watchdog.EndpointsWatcherFactory(failedEndpointChan, 5*time.Second, appConfig.Services)

	watcher.ShowWatchedEndpoints()
	watcher.Run()

}
