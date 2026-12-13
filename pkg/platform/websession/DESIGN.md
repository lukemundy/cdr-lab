# Web session library

The web session library keeps the sessions of a lab web UI that has a sign-in, in the process's memory, and ties them to one session cookie. The data holder's online bank site uses it. This specification defines the store, the session ID and the cookie's attributes. The service supplies the session's subject, the limit, the lifetime, the cookie's name and `SameSite` value, and the responses.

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

- One session store for every lab web UI with a sign-in.
- One set of session cookie attributes.

## Non-goals

- A store that more than one instance shares, or that survives a restart. The [production gaps](../../../docs/production-gaps.md) record it.
- The operations that start or end a session, for example a sign-in. The service's specification covers them.
- The responses, for example the refusal of a full store. The service defines them.

## Store

- <a id="sess-0001"></a>**SESS-0001** The store keeps each session on the server, with its subject and end time. The session cookie carries only the session ID. ([RFC 10017, section 7.1][rfc10017-cookie-session]; [Judgement: sessions in the memory of the process](#sess-0014))
- <a id="sess-0002"></a>**SESS-0002** The session ID is a random value from a cryptographic random source, with at least 128 bits of entropy. ([OWASP ASVS 5.0, 7.2.3][asvs-v7])
- <a id="sess-0003"></a>**SESS-0003** Each new session gets a new session ID. When the request has a session cookie, that cookie's session ends when the new session starts. A reservation that starts no session leaves that session in place. ([OWASP ASVS 5.0, 7.2.4][asvs-v7]; [OWASP Session Management Cheat Sheet][owasp-session])
- <a id="sess-0004"></a>**SESS-0004** A subject can have any number of simultaneous sessions. For example, a customer signs in from two browsers. ([Judgement: sessions in the memory of the process](#sess-0014))
- <a id="sess-0005"></a>**SESS-0005** The store holds at most the number of sessions that have not ended, as the service sets. A full store refuses a new session, but first removes the sessions that ended. ([Judgement: a full store refuses a new session](#sess-0015))
- <a id="sess-0006"></a>**SESS-0006** In a full store, the place held by the request's valid session stays free for that request only. For example, a different request cannot take the place while a sign-in checks the user. ([Judgement: a full store refuses a new session](#sess-0015))
- <a id="sess-0007"></a>**SESS-0007** After a session ends, its session ID no longer grants access. ([OWASP ASVS 5.0, 7.4.1][asvs-v7])
- <a id="sess-0008"></a>**SESS-0008** A session ends when the lifetime that the service sets has passed since its start. It has no inactivity timeout. ([OWASP ASVS 5.0, 7.1.1][asvs-v7])
- <a id="sess-0012"></a>**SESS-0012** The service can end every session of one subject. For example, a password change ends every session of the member. ([OWASP ASVS 5.0, 7.4.3][asvs-v7])

## Session cookie

- <a id="sess-0009"></a>**SESS-0009** The session cookie's name is `__Host-` followed by the name that the service supplies. The cookie has these attributes, and the `SameSite` value that the service supplies. ([RFC 6265bis, section 4.1.3.2][rfc6265bis-host]; [OWASP Session Management Cheat Sheet][owasp-session])
  - `Secure`
  - `HttpOnly`
  - `Path=/`
- <a id="sess-0010"></a>**SESS-0010** The session cookie has no `Domain`, `Max-Age` or `Expires`, so the browser removes the cookie when it closes. ([RFC 6265bis, section 4.1.3.2][rfc6265bis-host])
- <a id="sess-0011"></a>**SESS-0011** The response that expires the session cookie sets it with `Max-Age=0`. For example, the response to a sign-out does this. ([OWASP ASVS 5.0, 7.4.1][asvs-v7])
- <a id="sess-0013"></a>**SESS-0013** The library checks a value used as the cookie name. A value that is not an RFC 6265 token fails the check. For example, a brand ID with a space fails. ([RFC 6265, section 4.1.1][rfc6265-syntax])

## Judgements

### <a id="sess-0014"></a>SESS-0014 Sessions in the memory of the process

- Kind: choice
- Basis: Step 3.2. A server-side session ends at sign-out without a revocation list ([OWASP ASVS 5.0, 7.4.1][asvs-v7]). [RFC 10017, section 7.1][rfc10017-cookie-session] permits a cookie session for an application on one domain without OAuth.
- Reason: The lab runs one instance of each brand, so an in-memory store is the simplest. The [production gaps](../../../docs/production-gaps.md) record the shared store that production needs.

### <a id="sess-0015"></a>SESS-0015 A full store refuses a new session

- Kind: choice
- Basis: Step 3.3. A store with a limit must either refuse a session or end another user's session.
- Reason: Refusing stops a flood of sign-ins from ending other users' sessions. A request that replaces its own valid session needs no new place. That session ends only when the new session starts, so a failed sign-in keeps it, as in a store that is not full.

## Withdrawn

None.

[asvs-v7]: https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x16-V7-Session-Management.md
[owasp-session]: https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html
[rfc10017-cookie-session]: https://www.rfc-editor.org/rfc/rfc10017#section-7.1
[rfc6265-syntax]: https://www.rfc-editor.org/rfc/rfc6265#section-4.1.1
[rfc6265bis-host]: https://datatracker.ietf.org/doc/html/draft-ietf-httpbis-rfc6265bis#section-4.1.3.2
