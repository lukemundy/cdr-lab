# Telemetry library

The telemetry library sets up OpenTelemetry traces, metrics and logs for every lab service. It instruments a service's HTTP servers and one-shot subcommands, and removes URL paths and query strings from spans because they can contain CDR data and personal information. Each service's specification lists the data that its telemetry must not contain.

## Context

```mermaid
flowchart LR
  service["Lab service<br>[External system]"]
  library["Telemetry library<br>[System]"]
  backend["Telemetry backend<br>[External system]"]

  service -- "Sets up telemetry and instruments its servers<br>Go calls" --> library
  library -- "Sends traces, metrics and logs<br>OTLP" --> backend

  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class service,backend external
```

## Library specifications

| Library | Specification |
|---|---|
| `pkg/platform/buildinfo` | None. |

## Goals

- The same signals from every lab service, with one set-up.
- No CDR data or personal information in a span's URL.
- Telemetry that identifies the service's build.
- A small, fixed number of metric series that traffic, routes and new features do not change.

## Non-goals

- The data that a service's telemetry must not contain, for example the data holder's tokens. Each service's specification covers it.
- The database spans. The [database library](../database/DESIGN.md) covers them.
- The lab's telemetry backend. `compose.yaml` defines it.

## Signals

- <a id="tele-0001"></a>**TELE-0001** A service sends traces, metrics and logs with OpenTelemetry. ([Judgement: OpenTelemetry for traces, metrics and logs (ADR 0006)](../../../docs/adr/0006-telemetry.md))
- <a id="tele-0002"></a>**TELE-0002** When neither an exporter nor an OTLP endpoint is set for a signal, the service drops that signal without an error. At start-up it writes one log line that names the dropped signals. For example, with no `OTEL_*` variables, the service logs that traces, metrics and logs are off. ([Judgement: OpenTelemetry for traces, metrics and logs (ADR 0006)](../../../docs/adr/0006-telemetry.md))
- <a id="tele-0003"></a>**TELE-0003** The resource attribute `service.version` is the short commit ID of the build. For example, a build of commit `73f4c82` has the `service.version` `73f4c82`. ([Judgement: OpenTelemetry for traces, metrics and logs (ADR 0006)](../../../docs/adr/0006-telemetry.md))

## Sensitive data

- <a id="tele-0004"></a>**TELE-0004** A service must not put CDR data or personal information in a span, a metric or a log, even when the data is mocked. The client's IP address is the only exception. For example, an HTTP server span contains `client.address`, but no email address. ([Judgement: OpenTelemetry for traces, metrics and logs (ADR 0006)](../../../docs/adr/0006-telemetry.md))
- <a id="tele-0005"></a>**TELE-0005** The URL path of each HTTP server span is the request's route pattern. For example, a request to `/api/customers/1234` has the path `/api/customers/{customerNumber}`. ([Judgement: OpenTelemetry for traces, metrics and logs (ADR 0006)](../../../docs/adr/0006-telemetry.md))
- <a id="tele-0006"></a>**TELE-0006** When no route matches the request, the span's URL path is `REDACTED`. ([Judgement: OpenTelemetry for traces, metrics and logs (ADR 0006)](../../../docs/adr/0006-telemetry.md))
- <a id="tele-0007"></a>**TELE-0007** An HTTP server span contains no query string, or `REDACTED` when an instrumentation records the query string. For example, a search with `?q=jane@example.com` leaves no `jane@example.com` in the span. ([Judgement: OpenTelemetry for traces, metrics and logs (ADR 0006)](../../../docs/adr/0006-telemetry.md))

## Metrics

- <a id="tele-0010"></a>**TELE-0010** A long-running process sends only metrics of its state, with no attributes other than the ones listed here: the Go runtime metrics `go.config.gogc`, `go.goroutine.count`, `go.memory.allocated`, `go.memory.allocations`, `go.memory.gc.goal`, `go.processor.limit` and `go.memory.used` (with `go.memory.type` `stack` or `other`), `http.server.active_requests` (the HTTP server requests that the process has not completed, with no attributes), and the [connection pool statistics](../database/DESIGN.md#dbase-0006). Each long-running process therefore has 23 series. A request's, query's or job's duration and status are in its span, not in a metric. ([Judgement: metrics only for the state of the process](#tele-0013))
- <a id="tele-0011"></a>**TELE-0011** A one-shot subcommand, for example `migrate`, sends no metrics. ([Judgement: metrics only for the state of the process](#tele-0013))
- <a id="tele-0012"></a>**TELE-0012** The resource attribute `service.instance.id` is the process's host name, or a random UUID when the host name is unavailable. For example, in Kubernetes it is the pod name. ([Judgement: the host name as the instance ID](#tele-0014))

## Judgements

### <a id="tele-0013"></a>TELE-0013 Metrics only for the state of the process

- Kind: choice
- Basis: Step 3.2. "Every unique combination of key-value label pairs represents a new time series" ([Prometheus: labels][prometheus-labels]). The traces record each request's route, status and duration, and a backend can calculate rates and percentiles from them. The OpenTelemetry convention for `http.server.active_requests` requires `http.request.method` and `url.scheme` ([OpenTelemetry: HTTP metrics][otel-http-active-requests]). This library omits them so that the metric has one series.
- Reason: The lab can share a metrics backend that limits the number of series, and the number of series must not change with traffic, routes or features ([ADR 0026](../../../docs/adr/0026-send-metrics-only-for-the-state-of-a-process.md)). The runtime, the pool and the active requests are state that a trace cannot show. A one-shot subcommand stops after a few seconds, so its series reveal nothing about capacity.

### <a id="tele-0014"></a>TELE-0014 The host name as the instance ID

- Kind: choice
- Basis: Step 3.2. `service.instance.id` "MUST be unique for each instance of the same `service.namespace,service.name` pair" ([OpenTelemetry: service attributes][otel-service-instance]). A pod name in Kubernetes and a container ID in Docker are unique to each running container.
- Reason: A random UUID at each start creates a new set of series at each container restart, and the old set stays active in the backend until it goes stale. The host name stays the same when the container restarts.

## Withdrawn

- <a id="tele-0008"></a>**TELE-0008** Removed.
- <a id="tele-0009"></a>**TELE-0009** Removed.

[otel-http-active-requests]: https://opentelemetry.io/docs/specs/semconv/http/http-metrics/#metric-httpserveractive_requests
[otel-service-instance]: https://opentelemetry.io/docs/specs/semconv/registry/attributes/service/
[prometheus-labels]: https://prometheus.io/docs/practices/naming/#labels
