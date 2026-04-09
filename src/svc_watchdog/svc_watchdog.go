package svc_watchdog

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type EndpointsWatcher struct {
	endpoints            []string
	failedEndpointChan   chan string
	cycleIntervalSeconds time.Duration
}

func (m *EndpointsWatcher) ShowWatchedEndpoints() {
	slog.Info("Watched endpoints:\n")
	for index, endpoint := range m.endpoints {
		slog.Info(fmt.Sprintf("\t %d - %s\n", index+1, endpoint))
	}
}

func (m *EndpointsWatcher) AddEndpoint(newEndpoint string) error {
	m.endpoints = append(m.endpoints, newEndpoint)
	return nil
}

func (m *EndpointsWatcher) RemoveEndpoint(endpointToRemove string) error {
	for index, endpoint := range m.endpoints {
		if endpoint == endpointToRemove {
			m.endpoints = append(m.endpoints[:index], m.endpoints[index+1:]...)
			return nil
		}
	}
	return fmt.Errorf("endpoint %s not found", endpointToRemove)
}

func (m *EndpointsWatcher) Run() {
	for {
		m.checkEndpointsStatus()
		time.Sleep(m.cycleIntervalSeconds)
	}
}

func (m *EndpointsWatcher) checkEndpointsStatus() {
	slog.Debug("Checking endpoints:\n")
	for index, endpoint := range m.endpoints {
		resp, err := http.Get(endpoint)

		if err != nil {
			slog.Error(fmt.Sprintf("%d - %s: FAIL (status: host not reachable)", index, endpoint))
		} else {
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				slog.Error(fmt.Sprintf("%d - %s: FAIL (status: %d)", index, endpoint, resp.StatusCode))
				m.failedEndpointChan <- endpoint
			} else {
				slog.Debug(fmt.Sprintf("%d - %s: OK", index, endpoint))
			}
		}
	}
}

func EndpointsWatcherFactory(failedEndpointChan chan string, checkInterval time.Duration, endpointsList []string) EndpointsWatcher {
	return EndpointsWatcher{
		failedEndpointChan:   failedEndpointChan,
		endpoints:            endpointsList,
		cycleIntervalSeconds: checkInterval,
	}
}
