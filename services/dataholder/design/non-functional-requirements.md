# Mock data holder: Non-functional requirements

This area lists the non-functional requirements that apply to the whole data holder, for the lab. A non-functional requirement that belongs to one area is in that area.

## Performance

- <a id="dh-0002"></a>**DH-0002** Performance: when traffic exceeds a CDS traffic threshold, the data holder does not throttle or refuse a request. For example, the data holder returns no 429 response. ([CDS: Traffic Thresholds][cds-traffic-thresholds]; [Judgement: no throttle at the traffic thresholds](#dh-0021))

## Restart

- <a id="dh-0003"></a>**DH-0003** Restart: after a restart, the data holder holds the same values for this data. ([Judgement: a restart keeps the data, and not the flows or the sessions](#dh-0022))
  - the products
  - the registrations
  - the signing keys
  - the customers, accounts and transactions
  - the arrangements and how and when each one ended
  - the records of disclosures
  - the notices, with their attempts and outcomes
  - the subject identifiers and resource identifiers
  - the refresh tokens
  - the revoked access tokens
- <a id="dh-0004"></a>**DH-0004** Restart: when the data holder restarts during an authorisation flow, the flow can fail, and the consumer then starts a new one. ([Judgement: a restart keeps the data, and not the flows or the sessions](#dh-0022))
- <a id="dh-0005"></a>**DH-0005** Restart: a restart ends every online bank site session, and the consumer then signs in again. ([Judgement: a restart keeps the data, and not the flows or the sessions](#dh-0022); [the session of the online bank site](../../../pkg/platform/websession/DESIGN.md#sess-0001))
- <a id="dh-0006"></a>**DH-0006** Restart: after a restart, the data holder fetches the software products' statuses from the Register again. ([CDS: Data Holder Responsibilities][cds-dh-responsibilities]; [fetching the participant statuses](registration-management.md#dh-0679))

## Telemetry

The data holder also follows the [Telemetry library](../../../pkg/platform/telemetry/DESIGN.md), for example [traces, metrics and logs with OpenTelemetry](../../../pkg/platform/telemetry/DESIGN.md#tele-0001) and [route patterns instead of raw URLs](../../../pkg/platform/telemetry/DESIGN.md#tele-0005).

- <a id="dh-0007"></a>**DH-0007** Telemetry: no span, metric or log of the data holder contains any of these secret values. ([OWASP: Logging Cheat Sheet, data to exclude][owasp-logging-exclude])
  - an SSA
  - a request JWT, a client assertion or a request object
  - a `request_uri` or an authorisation code
  - an access token, a refresh token or an ID token
  - a self-signed JWT or a `cdr_arrangement_jwt`
  - an online bank site session ID
  - a password
- <a id="dh-0008"></a>**DH-0008** Telemetry: no span, metric or log of the data holder contains any of these values. For example, a log can contain the `x-fapi-interaction-id`, because it is not in the list. ([no CDR data or personal information in telemetry](../../../pkg/platform/telemetry/DESIGN.md#tele-0004))
  - a customer number
  - a name or email address
  - a one-time password
  - a `sub`
  - account data or transaction data
  - an `accountId` or a `transactionId`

## Secrets

- <a id="dh-0009"></a>**DH-0009** Secrets: the repository contains no private key of the data holder, and the lab creates every key and certificate during set-up. ([Judgement: no private key in the repository](../../../pki/DESIGN.md#pki-0093))

## Least privilege

- <a id="dh-0010"></a>**DH-0010** Least privilege: a process that runs only the APIs, or only the workers, needs only the settings that it uses. For example, a process that runs only the workers needs no API TLS key, operator token or SMTP setting. ([Judgement: background jobs with River (ADR 0010)][adr-0010]; [Judgement: only the settings that a process uses](#dh-0023))
- <a id="dh-0011"></a>**DH-0011** Least privilege: when a setting that a process uses is missing, the process does not start and its error names the setting. ([Judgement: only the settings that a process uses](#dh-0023))
- <a id="dh-0012"></a>**DH-0012** Least privilege: the command's usage text, in its doc comment, lists the settings of each subcommand, including each optional setting. ([Judgement: only the settings that a process uses](#dh-0023))

## Portability

- <a id="dh-0013"></a>**DH-0013** Portability: a real client switches from the mock data holder to a production data holder by changing only these settings. ([Judgement: a real client changes the data holder with configuration only](#dh-0026))
  - the base URIs
  - the CA bundles
  - the client certificate
  - the signing keys
  - the identifiers

## Conformance

- <a id="dh-0014"></a>**DH-0014** Conformance: the conformance suite checks every data holder requirement that the CDR defines, through the APIs only. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019])
- <a id="dh-0015"></a>**DH-0015** Conformance: the conformance suite acts as a participant, as the list below shows, and does not depend on the name of a preset brand. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019]; [Judgement: a conformance suite that acts as a participant](#dh-0024))
  - It obtains the brand's base URIs and brand name from the Register
  - It obtains each SSA from the Register
  - It acts as the consumer's browser, reading each consumer page and submitting each form
  - It obtains an arrangement's tokens through the authorisation flow
  - It creates customer data with the operator interface
  - It serves a software product's CDR arrangement revocation endpoint and receives each notice there
  - It changes software product statuses with the Register's operator interface

## Local run

- <a id="dh-0016"></a>**DH-0016** Local run: the data holder runs with its dependencies in the lab deployment (Docker Compose). ([Judgement: Docker Compose for the lab deployment](#dh-0027))

## Health

- <a id="dh-0017"></a>**DH-0017** Health: the data holder serves its health probes on [the internal listener](deployment.md#dh-2623), which uses plain HTTP and is separate from the CDR API listeners. ([the liveness probe](../../../pkg/platform/httpserver/DESIGN.md#srv-0001); [the readiness probe](../../../pkg/platform/httpserver/DESIGN.md#srv-0002); [Judgement: the health probes on the internal listener](#dh-0025))

## Judgements

### <a id="dh-0021"></a>DH-0021 No throttle at the traffic thresholds

- Kind: choice
- Basis: Step 3.3. The CDS permits a data holder to throttle or refuse calls above the traffic thresholds but does not require it ([CDS: Traffic Thresholds][cds-traffic-thresholds]).
- Reason: The lab has no such load, and a 429 response would make the conformance tests slow and unreliable.

### <a id="dh-0022"></a>DH-0022 A restart keeps the data, and not the flows or the sessions

- Kind: choice
- Basis: Step 3.3. The CDS sets no rule for restarting a data holder.
- Reason: A data recipient expects its registrations, arrangements and tokens to survive a restart, as at a production data holder. An authorisation flow and an online bank site session are short, and the consumer can start them again, so keeping them in memory is simplest.

### <a id="dh-0023"></a>DH-0023 Only the settings that a process uses

- Kind: choice
- Basis: Step 3.2. The principle of least privilege applies to a process's secrets.
- Reason: Every deployment that holds a secret it does not use is one more place where the secret can be disclosed. A process that stops at a missing setting, and the usage text, tell the operator which settings each process needs.

### <a id="dh-0024"></a>DH-0024 A conformance suite that acts as a participant

- Kind: choice
- Basis: Step 3.3. [ADR 0019][adr-0019] limits the suite to CDR conformance, but does not say how the suite finds a data holder and its data.
- Reason: A participant has only the Register and the CDR APIs, so the suite proves what a participant sees. It runs against every brand unchanged, even when a catalogue changes.

### <a id="dh-0025"></a>DH-0025 The health probes on the internal listener

- Kind: choice
- Basis: Step 3.3. The CDS defines no health probes, and [ADR 0025][adr-0025] defines the internal listener.
- Reason: The internal listener keeps the probes separate from the CDR APIs, so a probe needs no TLS or client certificate.

### <a id="dh-0026"></a>DH-0026 A real client changes the data holder with configuration only

- Kind: choice
- Basis: Step 3.1. A real component connects to the real CDR by changing only its configuration ([mock component, real component](../../../docs/spec/glossary.md#mock-component-real-component)).
- Reason: A real component that the lab tests must also work with production data holders. When the mock data holder differs from production only in configuration, a lab test is also valid for production.

### <a id="dh-0027"></a>DH-0027 Docker Compose for the lab deployment

- Kind: choice
- Basis: Step 3.3. The lab deployment and CI are the lab's only environments.
- Reason: Docker Compose starts all services and their dependencies on one workstation with one command, which is the simplest deployment for the lab and for CI.

[cds-traffic-thresholds]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#traffic-thresholds
[cds-dh-responsibilities]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#data-holder-responsibilities
[owasp-logging-exclude]: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html#data-to-exclude
[adr-0010]: ../../../docs/adr/0010-background-jobs-with-river.md
[adr-0019]: ../../../docs/adr/0019-limit-the-conformance-suite-to-cdr-conformance.md
[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
