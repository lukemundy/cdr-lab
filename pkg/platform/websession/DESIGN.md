# Web session library

The web session library keeps the sessions of a lab web UI with a sign-in in the memory of the process, and joins them to one session cookie. The online bank site of the data holder uses it. This specification gives the store, the session ID and the attributes of the cookie. The service gives the subject of a session, the limit, the lifetime, the name and the `SameSite` value of the cookie, and the responses.

## Context

```mermaid
flowchart LR
  browser["Browser<br>[External system]"]
  service["Lab service with a web UI<br>[External system]"]
  library["Web session library<br>[System]"]

  service -- "Starts, reads and ends sessions<br>Go calls" --> library
  browser -- "Sends the session cookie<br>HTTPS" --> service

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class library system
  class browser,service external
```

## Library specifications

None.

## Goals

- One store of sessions for each lab web UI with a sign-in.
- One set of attributes of a session cookie.

## Non-goals

- A store that more than one instance shares, or that stays after a restart. The [production gaps](../../../docs/production-gaps.md) give it.
- The operations that start or end a session, for example a sign-in. The specification of the service gives them.
- The responses, for example the refusal of a full store. The service gives them.

## Store

- <a id="sess-0001"></a>**SESS-0001** The store keeps each session on the server, with its subject and its end time. The session cookie has only the session ID. ([RFC 10017, section 7.1][rfc10017-cookie-session]; [Judgement: sessions in the memory of the process](#sess-0014))
- <a id="sess-0002"></a>**SESS-0002** The session ID is a random value from a cryptographic random source, with at least 128 bits of entropy. ([OWASP ASVS 5.0, 7.2.3][asvs-v7])
- <a id="sess-0003"></a>**SESS-0003** Each start of a session gives a new session ID. When the request has a session cookie, the session of that cookie ends when the new session starts. A reservation that starts no session keeps that session. ([OWASP ASVS 5.0, 7.2.4][asvs-v7]; [OWASP Session Management Cheat Sheet][owasp-session])
- <a id="sess-0004"></a>**SESS-0004** A subject can have more than one session at the same time, with no limit. For example, a customer signs in from two browsers. ([Judgement: sessions in the memory of the process](#sess-0014))
- <a id="sess-0005"></a>**SESS-0005** The store keeps at most the number of sessions that did not end that the service gives. A full store refuses a new session. Before it refuses, it removes the sessions that ended. ([Judgement: a full store refuses a new session](#sess-0015))
- <a id="sess-0006"></a>**SESS-0006** In a full store, the place of the valid session of the request is free for that request only. For example, a different request cannot take the place while a sign-in checks the user. ([Judgement: a full store refuses a new session](#sess-0015))
- <a id="sess-0007"></a>**SESS-0007** After a session ends, its session ID gives no access. ([OWASP ASVS 5.0, 7.4.1][asvs-v7])
- <a id="sess-0008"></a>**SESS-0008** A session ends at the lifetime that the service gives, after its start. It has no inactivity timeout. ([OWASP ASVS 5.0, 7.1.1][asvs-v7])
- <a id="sess-0012"></a>**SESS-0012** The service can end each session of one subject. For example, a change of a password ends each session of the member. ([OWASP ASVS 5.0, 7.4.3][asvs-v7])

## Session cookie

- <a id="sess-0009"></a>**SESS-0009** The name of the session cookie is `__Host-` and the name that the service gives. The cookie has these attributes, and the `SameSite` value that the service gives. ([RFC 6265bis, section 4.1.3.2][rfc6265bis-host]; [OWASP Session Management Cheat Sheet][owasp-session])
  - `Secure`
  - `HttpOnly`
  - `Path=/`
- <a id="sess-0010"></a>**SESS-0010** The session cookie has no `Domain`, no `Max-Age` and no `Expires`. Thus the browser removes the cookie when it closes. ([RFC 6265bis, section 4.1.3.2][rfc6265bis-host])
- <a id="sess-0011"></a>**SESS-0011** The response that expires the session cookie sets it with `Max-Age=0`. For example, the response to a sign-out expires it. ([OWASP ASVS 5.0, 7.4.1][asvs-v7])
- <a id="sess-0013"></a>**SESS-0013** The library checks a value for the name of the cookie. A value that is not a token of RFC 6265 fails the check. For example, a brand ID with a space fails. ([RFC 6265, section 4.1.1][rfc6265-syntax])

## Judgements

### <a id="sess-0014"></a>SESS-0014 Sessions in the memory of the process

- Kind: choice
- Basis: Step 3.2. A session on the server ends at a sign-out with no revocation list ([OWASP ASVS 5.0, 7.4.1][asvs-v7]). [RFC 10017, section 7.1][rfc10017-cookie-session] permits a cookie session for an application on one domain with no OAuth.
- Reason: The lab runs one instance of each brand, so a store in memory is the simplest. The [production gaps](../../../docs/production-gaps.md) give the shared store that production needs.

### <a id="sess-0015"></a>SESS-0015 A full store refuses a new session

- Kind: choice
- Basis: Step 3.3. A store with a limit must refuse a session or end a session of a different user.
- Reason: A refusal stops many sign-ins from ending the sessions of other users. A request that replaces its own valid session needs no new place. That session ends only when the new session starts, so a failed sign-in keeps it, as at a store that is not full.

## Withdrawn

None.

[asvs-v7]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x16-V7-Session-Management.md
[owasp-session]: https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html
[rfc10017-cookie-session]: https://www.rfc-editor.org/rfc/rfc10017#section-7.1
[rfc6265-syntax]: https://www.rfc-editor.org/rfc/rfc6265#section-4.1.1
[rfc6265bis-host]: https://datatracker.ietf.org/doc/html/draft-ietf-httpbis-rfc6265bis#section-4.1.3.2
