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
	slog.Info("Starting Endpoint Monitor!")

	failedEndpointChan := make(chan string)
	go alarmHandler(failedEndpointChan)
	watcher := svc_watchdog.EndpointsWatcherFactory(failedEndpointChan, 5*time.Second)

	watcher.AddEndpoint("https://gobyexample.com/structs")
	watcher.AddEndpoint("https://fake-invalid-endpoint.com")
	watcher.AddEndpoint("https://www.google.com/api")
	watcher.ShowWatchedEndpoints()
	watcher.Run()

}
