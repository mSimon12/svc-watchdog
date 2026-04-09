package main

import (
	"fmt"
	"log/slog"
	"monitor/endpoints_monitor"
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
	slog.Info("Starting Endpoint Monitor!")

	failedEndpointChan := make(chan string)
	go alarmHandler(failedEndpointChan)
	monitor := endpoints_monitor.MonitorFactory(failedEndpointChan, 5*time.Second)

	monitor.AddEndpoint("https://gobyexample.com/structs")
	monitor.AddEndpoint("https://fake-invalid-endpoint.com")
	monitor.AddEndpoint("https://www.google.com/api")
	monitor.ShowMonitoredEndpoints()
	monitor.Run()

}
