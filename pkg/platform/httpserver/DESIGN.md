# HTTP server library

The HTTP server library runs a lab service's HTTP listeners and serves the health probes. A listener can serve more than one group of routes, each with its own security policy. The service supplies the readiness check and puts the probes on a listener of its choice. Each service's specification defines its readiness conditions, listeners and groups of routes.

## Context

```mermaid
flowchart LR
  service["Lab service<br>[External system]"]
  library["HTTP server library<br>[System]"]
  orchestrator["Container orchestrator<br>[External system]"]

  service -- "Runs its listeners and supplies its readiness check<br>Go calls" --> library
  orchestrator -- "Checks liveness and readiness<br>HTTP" --> library

  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class service,orchestrator external
```

## Library specifications

None.

## Goals

- The same health probes on every lab service.
- The same limits on slow and idle connections on every lab service.
- A shutdown of every lab service that completes before the container runtime stops the process.
- One security policy for each group of routes, even when groups share a listener.

## Non-goals

- A service's readiness conditions, for example a current CRL. Each service's specification covers them.
- The health probes' listener and port. Each service's specification covers them.
- The security policy of each group of routes other than the health probes. The library or service that supplies the group defines its policy.

## Health probes

- <a id="srv-0001"></a>**SRV-0001** `GET /livez` responds with 200 while the process runs. The response does not depend on the readiness check. ([Kubernetes: API health endpoints][k8s-health]; [Judgement: the probe paths of the Kubernetes API server](#srv-0003))
- <a id="srv-0002"></a>**SRV-0002** `GET /readyz` responds with 200 when the readiness check of the service passes, and with 503 when it fails. For example, a service that cannot connect to its database responds with 503. ([Kubernetes: API health endpoints][k8s-health]; [Judgement: the probe paths of the Kubernetes API server](#srv-0003))
- <a id="srv-0015"></a>**SRV-0015** A 503 response from `GET /readyz` does not reveal the cause of the failure. For example, the body does not contain the error of the database. ([Judgement: a readiness response with no cause](#srv-0016))

- <a id="srv-0011"></a>**SRV-0011** The health probes do not check the `Host` header. For example, a probe with the pod's IP address as its `Host` receives the probe response. ([Kubernetes: HTTP probes][k8s-http-probes]; [Judgement: health probes with no `Host` check and no authentication](#srv-0013))
- <a id="srv-0012"></a>**SRV-0012** The health probes need no authentication. ([Kubernetes: HTTP probes][k8s-http-probes]; [Judgement: health probes with no `Host` check and no authentication](#srv-0013))

## Groups of routes

- <a id="srv-0009"></a>**SRV-0009** A group of routes' security policy applies only to requests for that group's paths. For example, the operator interface's `Host` allowlist does not apply to `GET /readyz` on the same listener. ([Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="srv-0010"></a>**SRV-0010** A request for a path that no group of routes on the listener serves receives 404. ([RFC 9110, section 15.5.5][rfc9110-404]; [Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])

## Connections

- <a id="srv-0004"></a>**SRV-0004** A server stops a request when the client does not send all the headers within 5 seconds. ([Judgement: limits that stop slow and idle connections](#srv-0008))
- <a id="srv-0005"></a>**SRV-0005** A server stops a request when the client does not send the whole request, including its body, within 30 seconds. ([Judgement: limits that stop slow and idle connections](#srv-0008))
- <a id="srv-0006"></a>**SRV-0006** A server stops a response that it has not finished writing within 60 seconds of the end of the request headers. ([Judgement: limits that stop slow and idle connections](#srv-0008))
- <a id="srv-0007"></a>**SRV-0007** A server closes a keep-alive connection that receives no request for 120 seconds. ([Judgement: limits that stop slow and idle connections](#srv-0008))
- <a id="srv-0014"></a>**SRV-0014** When the service stops, its servers accept no new connection and give open requests at most 5 seconds to complete. ([Judgement: a graceful stop of 5 seconds at most](#srv-0017))

## Judgements

### <a id="srv-0003"></a>SRV-0003 The probe paths of the Kubernetes API server

- Kind: choice
- Basis: Step 3.2. The CDS and the ACCC say nothing about health probes. The Kubernetes API server uses `/livez` and `/readyz`, and deprecates `/healthz` ([Kubernetes: API health endpoints][k8s-health]).
- Reason: The paths are an industry norm, so all lab services have the same probes.

### <a id="srv-0008"></a>SRV-0008 Limits that stop slow and idle connections

- Kind: choice
- Basis: Step 3.2. Neither the CDS nor the ACCC sets connection limits. Go `net/http` sets no read, write or idle limit by default, so a slow client can keep a connection open indefinitely ([Go: net/http Server][go-http-server]).
- Reason: The limits stop a slow request body or an idle connection from holding resources, even in a real component that copies the library. They are much longer than any lab request, and no lab response is a stream.

### <a id="srv-0013"></a>SRV-0013 Health probes with no `Host` check and no authentication

- Kind: choice
- Basis: Step 3.2. The kubelet sends an HTTP probe to the IP address of the pod, unless the probe specifies a host ([Kubernetes: HTTP probes][k8s-http-probes]). The kubelet sends no credential that the service can check.
- Reason: A `Host` check would refuse the probes of a usual Kubernetes deployment. The probes reveal only the state of the process, so a DNS rebinding attack gains no data of value.

### <a id="srv-0016"></a>SRV-0016 A readiness response with no cause

- Kind: choice
- Basis: Step 3.2. The kubelet uses only an HTTP probe's status code ([Kubernetes: HTTP probes][k8s-http-probes]). An error message must not expose internal data to a client ([OWASP: Error Handling][owasp-error-handling]).
- Reason: The probes need no authentication, so any client can read the response. The cause can contain internal data, for example the database's host name.

### <a id="srv-0017"></a>SRV-0017 A graceful stop of 5 seconds at most

- Kind: choice
- Basis: Step 3.2. By default, Docker sends SIGKILL to a Linux container 10 seconds after the stop signal ([Docker: docker container stop][docker-stop]).
- Reason: An open request then usually completes, and the service has time for its other shutdown steps, for example exporting its telemetry, before SIGKILL.

## Withdrawn

None.

[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[docker-stop]: https://docs.docker.com/reference/cli/docker/container/stop/
[k8s-health]: https://kubernetes.io/docs/reference/using-api/health-checks/
[go-http-server]: https://pkg.go.dev/net/http#Server
[k8s-http-probes]: https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#http-probes
[owasp-error-handling]: https://cheatsheetseries.owasp.org/cheatsheets/Error_Handling_Cheat_Sheet.html
[rfc9110-404]: https://www.rfc-editor.org/rfc/rfc9110#section-15.5.5
