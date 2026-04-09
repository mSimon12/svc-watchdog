# svc-watchdog

A lightweight service monitoring tool written in Go. It periodically polls HTTP endpoints and raises alarms when a service is unreachable or returns a non-`200 OK` response.

## Getting started

### Prerequisites

- Go 1.22+

### Configure endpoints

Edit `src/config.json` to define the services to monitor:

```json
{
  "services": [
    "https://example.com/health",
    "https://another-service.com/api"
  ]
}
```

### Run

```bash
cd src
go run .
```

### Example output

```
INFO  Initializing Endpoint Monitor!
INFO  Successfully loaded configuration file!
INFO  Starting Endpoint Monitor!
INFO  Watched endpoints:
INFO   1 - https://gobyexample.com/structs
INFO   2 - https://fake-invalid-endpoint.com
INFO   3 - https://www.google.com/api
ERROR 1 - https://fake-invalid-endpoint.com: FAIL (status: host not reachable)
ERROR 2 - https://www.google.com/api: FAIL (status: 404)
INFO  ALARM: Endpoint https://www.google.com/api is down!
```


## How it works

`svc-watchdog` runs a continuous monitoring loop that:

1. Sends a `GET` request to each registered endpoint on a configurable interval
2. Flags the endpoint as **down** if the host is unreachable or the response status is not `200 OK`
3. Publishes the failed endpoint to an alarm channel, which logs an alert to stdout

## Project structure

```
src/
├── main.go                      # Entry point — wires the monitor and alarm handler
├── utils.go                     # Config loading
├── config.json                  # List of endpoints to monitor
└── svc_watchdog/
    └── svc_watchdog.go          # EndpointsWatcher struct and core polling logic
```

