# Mock data recipient: Non-functional requirements

This area sets the telemetry, secrets, least privilege, restart and health requirements that apply to the whole data recipient.

## Requirements

- <a id="dr-0001"></a>**DR-0001** Telemetry: no span, metric or log of the data recipient contains any of these secret values. ([OWASP: Logging Cheat Sheet, data to exclude][owasp-logging-exclude])
  - a password, or a password hash
  - the token of a verification link or reset link, or its hash
  - a session ID
  - an access token, a refresh token, an ID token or an authorisation code
  - a client assertion, a request object, an SSA, or a data recipient private key
- <a id="dr-0002"></a>**DR-0002** Telemetry: no span, metric or log of the data recipient contains personal information, such as an email address, member details or a member ID. The client IP address is the only exception. ([no personal information in telemetry (ADR 0006)][adr-0006]; [Judgement: no member ID in telemetry](#dr-0050))
- <a id="dr-0003"></a>**DR-0003** Telemetry: the span of each API operation that signs a member up, signs a member in, confirms a link or resets a password records its outcome, for example `refused` or `succeeded`. It does not say whether a member has the email address. ([OWASP ASVS 5.0, 16.3.1][asvs-v16]; [the same response for every address](sign-up.md#dr-0307); [Judgement: the status of a span with a failed email](#dr-0053))
- <a id="dr-0004"></a>**DR-0004** Telemetry: the data recipient sends its telemetry through the telemetry library, with the service name `datarecipient`. ([the telemetry library](../../../pkg/platform/telemetry/DESIGN.md#tele-0001))
- <a id="dr-0005"></a>**DR-0005** Restart: after a restart, the data recipient retains its members, member details and pending sign-ups. A restart ends every session. ([Judgement: sessions in the memory of the process](sign-in.md#dr-0453))
- <a id="dr-0017"></a>**DR-0017** Restart: after a restart, the data recipient retains its signing keys, registrations, consents, connections, tokens, collected data and scheduled runs. A restart ends every authorisation flow in progress. ([Judgement: sessions in the memory of the process](sign-in.md#dr-0453); [Judgement: a restart keeps the data, and not the flows or the sessions](../../dataholder/design/non-functional-requirements.md#dh-0022))
- <a id="dr-0006"></a>**DR-0006** Secrets: the repository contains no data recipient private key. The lab creates every key and certificate when it is set up. ([Judgement: no private key in the repository](../../../pki/DESIGN.md#pki-0093))
- <a id="dr-0010"></a>**DR-0010** Least privilege: a process needs only the settings that it uses. For example, the subcommand `migrate` needs no brand setting, TLS key or SMTP setting. ([a data holder process's settings](../../dataholder/design/non-functional-requirements.md#dh-0010))
- <a id="dr-0011"></a>**DR-0011** Least privilege: when a setting that a process uses is missing, the process does not start, and its error names the setting. ([a data holder process's missing settings](../../dataholder/design/non-functional-requirements.md#dh-0011))
- <a id="dr-0012"></a>**DR-0012** Least privilege: the command's usage text lists each subcommand's settings and every optional setting. ([the data holder's usage text](../../dataholder/design/non-functional-requirements.md#dh-0012))
- <a id="dr-0013"></a>**DR-0013** Local run: the data recipient runs with its dependencies in the lab deployment (Docker Compose). ([the lab deployment](deployment.md#dr-0600))
- <a id="dr-0014"></a>**DR-0014** Health: the data recipient serves its health probes on the internal listener, which uses plain HTTP and is separate from the web app listener. ([Judgement: a web app listener on a data recipient (ADR 0025)][adr-0025])
- <a id="dr-0018"></a>**DR-0018** Telemetry: no span, metric or log of the data recipient contains CDR data or an identifier of a consent, arrangement, registration or account. For example, it contains no `cdr_arrangement_id`, registration client ID, account ID or amount. ([no CDR data in telemetry](../../../pkg/platform/telemetry/DESIGN.md#tele-0004); [Judgement: no member ID in telemetry](#dr-0050))
- <a id="dr-0019"></a>**DR-0019** Telemetry: each call that the data recipient makes to the Register or a bank has [a client span](../../../pkg/cdrclient/DESIGN.md#cdrc-0100), in the trace of the request or collection run that makes the call. The span of each call to a bank resource API carries [its `x-fapi-interaction-id`](../../../pkg/cdrclient/DESIGN.md#cdrc-0101). ([OpenTelemetry: HTTP client spans][otel-http-client])
- <a id="dr-0020"></a>**DR-0020** Telemetry: each collection run has a span with its trigger and outcome, for example `scheduled` and `succeeded`. A failed run's reason is an attribute of the span. ([the reasons for a failed run](data-collection.md#dr-1016))

## Judgements

### <a id="dr-0050"></a>DR-0050 No member ID in telemetry

- Kind: choice
- Basis: Step 3.3. ADR 0006 permits a keyed HMAC of an identifier ([ADR 0006][adr-0006]). A member ID identifies a person when combined with the database.
- Reason: Sending no ID is the least complex and needs no key. A trace ID finds the spans of one request, and each operation's outcome provides the counts.

### <a id="dr-0053"></a>DR-0053 The status of a span with a failed email

- Kind: conflict
- Basis: Step 3.2. A request's span records an email failure that does not change the response ([a failure of any other email](email.md#dr-0514)). A reset request sends an email only when a member has the address ([the reset email](sign-in.md#dr-0442)).
- Reason: The span of a reset request with a failed email has the error status, while its outcome stays the same for every address, so the telemetry reveals that a member has the address. The telemetry backend is for the lab operator, who can already read the members in the database. The span contains no email address.

[adr-0006]: ../../../docs/adr/0006-telemetry.md
[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[asvs-v16]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x25-V16-Security-Logging-and-Error-Handling.md
[owasp-logging-exclude]: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html#data-to-exclude
[otel-http-client]: https://opentelemetry.io/docs/specs/semconv/http/http-spans/#http-client-span
