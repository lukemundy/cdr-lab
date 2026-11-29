# Conformance suite

The conformance suite in `conformance/` checks that the deployed components of the lab obey the Consumer Data Right (CDR). It is a set of black-box tests of the deployed Register, data holder and data recipient. When a test of the suite fails, a component does not conform. This specification gives the rules that each test of the suite obeys.

## Context

```mermaid
flowchart LR
  engineer["Engineer<br>[Person]"]
  ci["CI<br>[External system]"]
  suite["Conformance suite<br>[System]"]
  register["Mock CDR Register<br>[External system]"]
  dataholder["Mock data holder<br>[External system]"]
  recipient["Mock data recipient<br>[External system]"]

  engineer -- "Runs the suite<br>mise run conformance" --> suite
  ci -- "Runs the suite<br>mise run conformance, or a Job in a kind cluster" --> suite
  suite -- "Gets SSAs, base URIs and the CRL, and sets up participants<br>HTTPS, mTLS" --> register
  suite -- "Registers, gets authorisations and gets CDR data<br>HTTPS, mTLS" --> dataholder
  dataholder -- "Gets the JWKS and calls the software product endpoints<br>HTTPS" --> suite
  suite -- "Gets the JWKS, connects a bank and stops the sharing as the browser of a member, and sends notices as a data holder brand<br>HTTPS" --> recipient
  recipient -- "Gets the JWKS of the test data holder brand<br>HTTPS" --> suite

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class engineer person
  class suite system
  class ci,register,dataholder,recipient external
```

## Library specifications

| Library | Specification |
|---|---|
| `pkg/openapi` | None. |

## Goals

- The black-box tests of the deployed Register, data holder and data recipient, in one Go package for each component. The Register serves the CRL of the mock CDR PKI ([ADR 0022][adr-0022]), so the Register package has the CRL tests.
- The pinned CDS OpenAPI specifications, in the `spec/` directory of each package.
- The tests of the data recipient as a participant: its JWKS, one connection to the default preset brand of the data holder, the withdrawal of that connection, and its CDR Arrangement Revocation endpoint.
- The test code that the packages share.

## Non-goals

- The OpenID conformance run (build tag `openid`, `mise run openid-conformance`). It runs the test plan of the OpenID Foundation, and it does not run in CI ([README][readme]).
- The interfaces that the CDR does not define: the operator interfaces, the health probes and the operator consoles. The Go tests of each service test them, and the browser tests test the UIs ([ADR 0019][adr-0019]).
- The request objects, the client assertions, the registration JWTs and the headers that a data recipient sends to a data holder. Only a data holder sees them, and the suite has no test data holder that a data recipient can connect.
- The [fixed OTPs of the data holder](../services/dataholder/design/consumer-authentication.md#dh-1264). They are a lab-only test feature that [no chart gives](../services/dataholder/design/deployment.md#dh-1353), so a test of them cannot pass in [each environment](#conf-0059). The Go tests of the data holder test them.

## Subject of a test

- <a id="conf-0001"></a>**CONF-0001** A test checks only behaviour that the CDR defines: the CDS, the CDR Rules, and the security profile and PKI that the CDS gives. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019])
- <a id="conf-0002"></a>**CONF-0002** A test can call an interface that the CDR does not define to set up a state. For example, a test changes a status on the Register or adds a customer to the data holder. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019])
- <a id="conf-0003"></a>**CONF-0003** When a test calls an interface that the CDR does not define, the test does not check that interface. Its subject is a CDR behaviour. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019])
- <a id="conf-0004"></a>**CONF-0004** A requirement of an interface that the CDR does not define gets a Go test in its service. `mise run test` runs that test with no part of the lab deployment other than PostgreSQL. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019])

## Black-box tests

- <a id="conf-0005"></a>**CONF-0005** A test calls the deployed components only through their network interfaces, as a CDR participant or a consumer does. For example, a test does not read a database, and it does not import the code of a service. ([Judgement: tests call only the network interfaces of the deployment](#conf-0034))
- <a id="conf-0006"></a>**CONF-0006** A test acts as the participant does, in these ways. ([the conformance suite acts as a participant](../services/dataholder/design/non-functional-requirements.md#dh-0015))
  - It finds the base URIs of a brand through the Register.
  - It gets each SSA from the Register.
  - It acts as the browser of the consumer in an authorisation flow.
- <a id="conf-0007"></a>**CONF-0007** A test checks each response of a CDS API against the pinned CDS OpenAPI specification of the target CDS version, in addition to the checks of the test. ([Judgement: tests check each CDS response against the pinned specification](#conf-0035))
- <a id="conf-0008"></a>**CONF-0008** Each pinned specification file is a copy of the CDS file, with no change. ([Judgement: pinned specifications with no change](#conf-0036))
- <a id="conf-0009"></a>**CONF-0009** A `SOURCE.md` file next to the pinned specification files gives their source and checksum. ([Judgement: pinned specifications with no change](#conf-0036))

## Environment

- <a id="conf-0010"></a>**CONF-0010** The suite runs in each of these environments. ([Judgement: the suite runs on the network of the deployment](#conf-0037))
  - the `conformance` compose service on the lab network, with `mise run conformance`
  - a Job in the namespace of [the cluster job of CI](../charts/cdr-lab/DESIGN.md#lab-0110)
- <a id="conf-0058"></a>**CONF-0058** In a cluster, the Job of the suite has a Service with the name `conformance` and the listen ports of the suite, so that the services reach the suite at the same URLs as in compose. ([Judgement: the suite runs on the network of the deployment](#conf-0037); [Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="conf-0059"></a>**CONF-0059** No test depends on a name, a port or a file that only one environment has. Each setting comes from the environment of the suite. ([Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="conf-0060"></a>**CONF-0060** The suite gets the [browser base URI](../services/dataholder/design/authorisation-server.md#dh-2669) of the default preset brand from an environment variable. A test that acts as the browser sends each request of the authorisation flow to the issuer, with the path of the `authorization_endpoint`. ([Judgement: the browser of the suite uses the issuer](#conf-0061))
- <a id="conf-0070"></a>**CONF-0070** The suite gets the issuer of the default preset brand of the data holder on the network of the deployment from an environment variable, for example `https://wattle-bank:8081`. When a data recipient gives an authorisation URL, the test checks that the URL is the browser base URI with the path of the `authorization_endpoint` of the issuer, and sends the request to the issuer with the same path and query. ([Judgement: the browser of the suite uses the issuer](#conf-0061); [Judgement: a missing setting fails the test](#conf-0038))
- <a id="conf-0062"></a>**CONF-0062** The suite gets these settings of the default preset brand of the data recipient from environment variables. The two base URIs are on the network of the deployment. ([Judgement: a missing setting fails the test](#conf-0038); [Judgement: the browser of the suite reaches the web app on the network](#conf-0066))
  - the legal entity ID
  - the software product ID
  - the base URI of the public listener, for example `https://sorrel:8081`
  - the base URI of the web app listener on the network, for example `https://sorrel:8085`
- <a id="conf-0063"></a>**CONF-0063** Before a test of the data recipient uses its settings, it checks the Register record of the software product. The record has the JWKS URI and the recipient base URI of [the public listener](../services/datarecipient/design/participation.md#dr-0703), and [its sector identifier URI](../services/datarecipient/design/participation.md#dr-0730). ([CDS: JSON Web Key Sets][cds-json-web-key-sets]; [Judgement: the operator interface of the Register gives the URIs of a software product](#conf-0069))
- <a id="conf-0064"></a>**CONF-0064** A test that acts as the browser of a member sends each request for the web app to the base URI of the web app on the network. The `Host` header is the host and the port of the redirect URI of the Register record. ([Judgement: the browser of the suite reaches the web app on the network](#conf-0066))
- <a id="conf-0072"></a>**CONF-0072** The suite acts as one test data holder brand. Its Register record in the seed files is one `ACTIVE` legal entity with one `ACTIVE` brand, the industry `energy` and a `jwksEndpoint` on its own listen port of the suite. For example, `https://conformance:8445/jwks`. No service runs the brand. ([the participants of a test package](#conf-0020); [Judgement: a test data holder brand in the seed for the checks after the signature](#conf-0077))
- <a id="conf-0073"></a>**CONF-0073** The suite gets the `REGISTER_CACHE_INTERVAL` of the default preset brand of the data recipient from an environment variable. ([the copy of the Register of the data recipient](../services/datarecipient/design/participation.md#dr-0716); [Judgement: a missing setting fails the test](#conf-0038))
- <a id="conf-0011"></a>**CONF-0011** The suite serves the JWKS and the endpoints of the software products that it acts as. ([Judgement: the suite runs on the network of the deployment](#conf-0037))
- <a id="conf-0012"></a>**CONF-0012** A test gets each setting from an environment variable, which `compose.yaml` or the Job of the cluster job gives. ([Judgement: a missing setting fails the test](#conf-0038))
- <a id="conf-0013"></a>**CONF-0013** When an environment variable is not set, the test fails. It does not skip. ([Judgement: a missing setting fails the test](#conf-0038))
- <a id="conf-0014"></a>**CONF-0014** The test files have the build tag `conformance`, so `mise run test` does not run them. ([Judgement: a build tag for the conformance tests](#conf-0039))

## Runs and data

- <a id="conf-0015"></a>**CONF-0015** The suite passes in one run after a new lab: `mise run reset && mise run up && mise run conformance`. It also passes in one run after a new install of the umbrella chart in the cluster job. ([Judgement: the suite passes in one run after a new lab](#conf-0040))
- <a id="conf-0016"></a>**CONF-0016** A test can change the seed data in a way that cannot be reversed. Thus, a second run with no lab reset can fail. ([Judgement: the suite passes in one run after a new lab](#conf-0040))
- <a id="conf-0017"></a>**CONF-0017** No test, requirement or acceptance criterion needs a second run of the suite. ([Judgement: no second run of the suite](#conf-0041))
- <a id="conf-0018"></a>**CONF-0018** One test proves a full sequence. For example, one test registers, deletes and registers again. ([Judgement: one test for each sequence](#conf-0042))
- <a id="conf-0019"></a>**CONF-0019** When a step of a sequence fails, the test stops, because the next steps depend on it. ([Judgement: one test for each sequence](#conf-0042))
- <a id="conf-0020"></a>**CONF-0020** A test package that acts as a participant has its own participants in the seed files and its own listen ports. A test package that acts as no participant has no participants and no listen ports, and it makes only its own consumer records, as [each test changes only its own data](#conf-0022). ([Judgement: the test packages run at the same time](#conf-0043))
- <a id="conf-0021"></a>**CONF-0021** `go test` runs the test packages at the same time, not one after the other. ([Judgement: the test packages run at the same time](#conf-0043))
- <a id="conf-0022"></a>**CONF-0022** A test that changes a state uses data that no other test uses. For example, the test has its own participant, customer or account number. ([Judgement: each test changes only its own data](#conf-0044))
- <a id="conf-0056"></a>**CONF-0056** Tests can share a change that is idempotent and that gives the same end state in each sequence of the tests. For example, each test that needs a revoked client certificate revokes the same fixture with the same reason, and accepts that it is already revoked. ([Judgement: tests share only an idempotent change](#conf-0057))
- <a id="conf-0023"></a>**CONF-0023** All customer, account and transaction data in the tests is invented. ([Judgement: invented data only](#conf-0045))
- <a id="conf-0024"></a>**CONF-0024** Telemetry: the rule for CDR data and personal information in telemetry applies also to the mock data of the tests. ([no CDR data or personal information in telemetry](../pkg/platform/telemetry/DESIGN.md#tele-0004))

## Time

- <a id="conf-0025"></a>**CONF-0025** Performance: a fixed wait in a test is 2 seconds or less. ([Judgement: no long waits in the suite](#conf-0046))
- <a id="conf-0026"></a>**CONF-0026** A poll stops as soon as its condition is true. ([Judgement: no long waits in the suite](#conf-0046))
- <a id="conf-0027"></a>**CONF-0027** The limit of a poll is the time that the requirement or the lab configuration gives, plus 2 seconds. For example, the limit of a status poll is the status interval of the data holder in `compose.yaml`, plus 2 seconds. ([Judgement: no long waits in the suite](#conf-0046); [Judgement: a margin of 2 seconds, and 15 seconds when no time is given](#conf-0053))
- <a id="conf-0052"></a>**CONF-0052** When no requirement and no lab configuration gives a time, the limit of a poll is 15 seconds. For example, the limit of a poll for an email in the mail sink is 15 seconds. ([Judgement: a margin of 2 seconds, and 15 seconds when no time is given](#conf-0053))
- <a id="conf-0074"></a>**CONF-0074** Before its first check, a test of the test data holder brand sends notices for an unknown arrangement until one gets 422. Each notice has new JWTs. The limit of the poll is the cache interval of the Register of the data recipient, plus 2 seconds. ([the limit of a poll](#conf-0027); [Judgement: a test data holder brand in the seed for the checks after the signature](#conf-0077))
- <a id="conf-0028"></a>**CONF-0028** The suite does not check a time rule with a longer period. A Go test that controls the time proves it in-process, in the service or in its library in `pkg/`. For example, the suite does not check the life of an authorisation code or the 10 minutes of an authorisation flow. ([Judgement: no long waits in the suite](#conf-0046))

## Exceptions

Each row is an exception to the subject of a test or to the check of each CDS response.

| ID | Test | Exception | Source |
|---|---|---|---|
| <a id="conf-0029"></a>**CONF-0029** | The data holder tests of the end of eligibility, the removal of a software product and the notices | The test reads the arrangements of a customer from the operator interface. It uses them to see the end reason of an arrangement and the outcome of a notice. | [Judgement: the operator interface shows the end of an arrangement](#conf-0047) |
| <a id="conf-0065"></a>**CONF-0065** | The data recipient test of a connection | The test signs up a member and gives the consent through the web app API, as a set-up. To see the outcome, it reads the arrangements of the customer from the operator interface of the bank. It also reads the accounts of the member from the web app API. | [Judgement: the web app API shows the outcome of a connection](#conf-0067) |
| <a id="conf-0071"></a>**CONF-0071** | The data recipient test of a withdrawal | The test connects a member, as in the test of a connection, and withdraws the consent through the web app API. To see the outcome, it reads the end reason of the arrangement from the operator interface of the bank. | [Judgement: the web app API shows the outcome of a connection](#conf-0067); [Judgement: the operator interface shows the end of an arrangement](#conf-0047) |
| <a id="conf-0075"></a>**CONF-0075** | The data recipient test of a notice from a bank | The test connects a member, as in the test of a connection, and withdraws the authorisation through the operator interface of the bank. To see the outcome, it reads the outcome of the notice from the operator interface of the bank, and the consent from the dashboard API of the web app. | [Judgement: the web app API shows the outcome of a connection](#conf-0067); [Judgement: the operator interface shows the end of an arrangement](#conf-0047) |
| <a id="conf-0076"></a>**CONF-0076** | The data recipient tests of the test data holder brand | The test connects a member to the default preset brand, as in the test of a connection, to get an arrangement of a different bank. To see that a refused notice changes no consent, it reads the consent from the dashboard API of the web app. | [Judgement: the web app API shows the outcome of a connection](#conf-0067); [Judgement: a test data holder brand in the seed for the checks after the signature](#conf-0077) |
| <a id="conf-0068"></a>**CONF-0068** | The data recipient tests | The test reads the software product of the data recipient from the operator interface of the Register, to compare its URIs with the settings of the suite. | [Judgement: the operator interface of the Register gives the URIs of a software product](#conf-0069) |
| <a id="conf-0030"></a>**CONF-0030** | The data holder test of the logo | The test checks the `Content-Security-Policy` and `X-Content-Type-Options` headers of the logo, which the CDR does not define. | [Judgement: the logo test checks the headers that stop a script](#conf-0048) |
| <a id="conf-0031"></a>**CONF-0031** | The data holder test of the stylesheets and the font of the authentication page | The test checks that the stylesheets of the page, and one font that they refer to, load from the origin of the page. The CDR does not define the styles of the page. | [Judgement: the test checks that the authentication page styles load from its origin](#conf-0049) |
| <a id="conf-0032"></a>**CONF-0032** | The Register tests of Get SSA | The test does not check a response with the status 200 against the specification. | [Judgement: no schema check of the SSA body](#conf-0050) |
| <a id="conf-0033"></a>**CONF-0033** | The Register test of an unknown path | The test does not check the response against the specification. | [Judgement: no schema check of an unknown path](#conf-0051) |
| <a id="conf-0054"></a>**CONF-0054** | The data holder tests of the banking APIs, Get Customer and the management of a registration | The test does not check a response against the specification when the operation does not give its status. For example, a 401 from Get Accounts has no check. | [Judgement: no schema check of a status that the operation does not give](#conf-0055) |

## Judgements

### <a id="conf-0034"></a>CONF-0034 Tests call only the network interfaces of the deployment

- Kind: choice
- Basis: Step 3.2. A conformance test checks the deployed component from the outside, as a participant does ([ADR 0019][adr-0019]).
- Reason: The suite then tests the deployment, and it can run against a different implementation of a component. The Go `internal` rule makes an import of service code impossible.

### <a id="conf-0035"></a>CONF-0035 Tests check each CDS response against the pinned specification

- Kind: choice
- Basis: Step 3.2. The CDS OpenAPI specification gives the fields, types and enumerations of each response ([ADR 0011][adr-0011]).
- Reason: A field, a type or an enumeration that does not agree with the CDS then fails in each test that gets it.

### <a id="conf-0036"></a>CONF-0036 Pinned specifications with no change

- Kind: choice
- Basis: Step 1. The CDS text and specifications as written are the first source.
- Reason: An edit makes the check agree with the component, not with the CDS. The checksum shows that the file has no edit.

### <a id="conf-0037"></a>CONF-0037 The suite runs on the network of the deployment

- Kind: choice
- Basis: Step 3.3. The data holder calls the JWKS and the endpoints of each software product ([the conformance suite acts as a participant](../services/dataholder/design/non-functional-requirements.md#dh-0015)). In a cluster, a pod reaches a process on the CI runner only with more DNS and routing ([ADR 0036][adr-0036]).
- Reason: The components then call the suite as they call a participant. The suite has the same name in compose and in a cluster, so the seed and the certificates do not change.

### <a id="conf-0038"></a>CONF-0038 A missing setting fails the test

- Kind: choice
- Basis: Step 3.2. A check that does not run must not pass.
- Reason: A skip hides a test that did not run, so CI can pass with no check.

### <a id="conf-0039"></a>CONF-0039 A build tag for the conformance tests

- Kind: choice
- Basis: Step 3.3. `mise run test` needs only PostgreSQL ([README: Development][readme-development]).
- Reason: The conformance tests need the full lab deployment. A build tag keeps them out of `mise run test` with no other configuration.

### <a id="conf-0040"></a>CONF-0040 The suite passes in one run after a new lab

- Kind: choice
- Basis: Step 3.3. A new lab is quick to make, and its data has no value ([AGENTS.md][agents]).
- Reason: A test that cannot reverse its change then needs no clean-up code.

### <a id="conf-0041"></a>CONF-0041 No second run of the suite

- Kind: choice
- Basis: Step 3.3. The suite is the slowest check in CI ([ADR 0019][adr-0019]).
- Reason: A second run doubles that time.

### <a id="conf-0042"></a>CONF-0042 One test for each sequence

- Kind: choice
- Basis: Step 3.3. `go test` does not keep tests or runs in a sequence.
- Reason: The alternative is a sequence across tests or across runs, which can run out of order.

### <a id="conf-0043"></a>CONF-0043 The test packages run at the same time

- Kind: choice
- Basis: Step 3.3. The test packages are independent.
- Reason: A run of the packages one after the other makes the suite slower.

### <a id="conf-0044"></a>CONF-0044 Each test changes only its own data

- Kind: choice
- Basis: Step 3.3. `go test` gives no fixed sequence for the tests of a package.
- Reason: The tests of a package can then run in any sequence.

### <a id="conf-0045"></a>CONF-0045 Invented data only

- Kind: choice
- Basis: Step 3.1. The CDR protects the data of real consumers ([README: Data][readme-data]).
- Reason: Invented data cannot disclose the data of a real person. The tests then need no controls for real data.

### <a id="conf-0046"></a>CONF-0046 No long waits in the suite

- Kind: choice
- Basis: Step 3.3. A Go test that controls the time proves a time rule with no wait.
- Reason: A long wait makes each run of the suite slower.

### <a id="conf-0047"></a>CONF-0047 The operator interface shows the end of an arrangement

- Kind: choice
- Basis: Step 3.1. The subject is a CDR behaviour, but no CDR API shows the end reason of an arrangement or the outcome of a notice to the test.
- Reason: In production, the consumer dashboard of the data holder shows these values. The operator interface gives the same values to the test.

### <a id="conf-0048"></a>CONF-0048 The logo test checks the headers that stop a script

- Kind: choice
- Basis: Step 3.1. The CDS makes the `logoUri` of a brand mandatory ([CDS: Register API schemas][cds-register-schemas]), and a data recipient opens that URL.
- Reason: Only the URL that the Register gives proves that the deployed public listener serves the logo with the headers that stop a script in it ([data holder specification][dataholder-design]).

### <a id="conf-0049"></a>CONF-0049 The test checks that the authentication page styles load from its origin

- Kind: choice
- Basis: Step 3.3. The data holder pages work with no styles ([data holder specification][dataholder-design]).
- Reason: Only a request to the deployed public listener shows that the image has the build of the styles and the fonts.

### <a id="conf-0050"></a>CONF-0050 No schema check of the SSA body

- Kind: choice
- Basis: Step 3.3. The response body is a JWT with no JSON quotes ([the body of the SSA response](../services/register/design/software-statement-assertion.md#reg-0414)).
- Reason: The string schema of the specification cannot validate that body.

### <a id="conf-0051"></a>CONF-0051 No schema check of an unknown path

- Kind: choice
- Basis: Step 3.3. The specification has no such path ([an unknown path gets 404](../services/register/design/register-apis.md#reg-0318)).
- Reason: The specification has no schema to validate the response against. The test checks the status and the error code only.

### <a id="conf-0053"></a>CONF-0053 A margin of 2 seconds, and 15 seconds when no time is given

- Kind: choice
- Basis: Step 3.3. A poll ends only after the request of the test and the change in the component ([a poll stops as soon as its condition is true](#conf-0026)).
- Reason: The margin of 2 seconds covers the request and the change after the configured time. No CDR time rule is under test in a poll with no given time, so its limit permits a stop of the lab of up to 15 seconds on a loaded CI node.

### <a id="conf-0055"></a>CONF-0055 No schema check of a status that the operation does not give

- Kind: choice
- Basis: Step 3.3. A CDS operation does not give each status that the CDS permits. For example, the banking specification gives no 401 or 403 ([CDS: Banking APIs][cds-banking-apis]).
- Reason: The specification has no schema for that status. The test checks the status and the error code only.

### <a id="conf-0057"></a>CONF-0057 Tests share only an idempotent change

- Kind: choice
- Basis: Step 3.3. `go test` gives no fixed sequence for the tests of a package, and a fixture certificate costs a change to the PKI set-up and the seed files.
- Reason: An idempotent change with one end state gives the same result in each sequence of the tests. One fixture for each test that needs it is then not necessary.

### <a id="conf-0061"></a>CONF-0061 The browser of the suite uses the issuer

- Kind: choice
- Basis: Step 3.3. The suite runs on the network of the deployment ([Judgement: the suite runs on the network of the deployment](#conf-0037)). In the lab, the browser base URI of a bank is on `localhost` of the host, which the suite cannot reach. The public listener serves the same pages for each `Host` ([the pages for each Host](../services/dataholder/design/authorisation-server.md#dh-2672)).
- Reason: The suite still checks that the `authorization_endpoint` is on the browser base URI, and it reaches the same pages at the issuer. In a cluster deployment, the two base URIs are equal, so the test is the same.

### <a id="conf-0066"></a>CONF-0066 The browser of the suite reaches the web app on the network

- Kind: choice
- Basis: Step 3.3. The suite runs on the network of the deployment ([Judgement: the suite runs on the network of the deployment](#conf-0037)). In the lab, the redirect URI of the data recipient is on `localhost` of the host, which the suite cannot reach. The web app refuses a request whose `Host` is not in its allowlist ([the `Host` allowlist](../pkg/platform/consolehttp/DESIGN.md#cnsl-0004)).
- Reason: The `Host` of the redirect URI lets the suite use the web app as a browser on the host does, with no change to the allowlist of the lab. In a cluster deployment, the base URI on the network and the redirect URI have the same host, so the test is the same.

### <a id="conf-0067"></a>CONF-0067 The web app API shows the outcome of a connection

- Kind: choice
- Basis: Step 3.1. The subject is a CDR behaviour of the data recipient: the registration, the authorisation flow, the token exchange and the collection. No CDR API of the data recipient shows the outcome to a test.
- Reason: The arrangement at the bank shows that the authorisation completed. The accounts in the web app show that the data recipient got the tokens and collected the data.

### <a id="conf-0069"></a>CONF-0069 The operator interface of the Register gives the URIs of a software product

- Kind: choice
- Basis: Step 3.1. A data holder gets the public keys of a software product only from the URI on the Register ([CDS: JSON Web Key Sets][cds-json-web-key-sets]). No public API of the Register gives the URIs of a software product. The SSA gives them, but only to the software product, with its client certificate.
- Reason: The check proves that the data recipient serves the URIs that a data holder gets from the SSA. The operator interface gives the same record that the Register puts in the SSA.

### <a id="conf-0077"></a>CONF-0077 A test data holder brand in the seed for the checks after the signature

- Kind: choice
- Basis: Step 3.3. Only a key that the Register gives passes [the signature check of the data recipient](../services/datarecipient/design/arrangement-revocation.md#dr-1221). The data recipient copies the Register at start-up and at each interval ([the copy of the Register](../services/datarecipient/design/participation.md#dr-0716)). The web app offers only an active banking brand ([the banks that the web app offers](../services/datarecipient/design/participation.md#dr-0719)).
- Reason: The checks after the signature are the security checks of the endpoint, for example that a bank cannot end the consent of a different bank. A brand in the seed is in the copy after a new lab, and the industry `energy` keeps it out of the web app. Only a real bank has an arrangement that the data recipient knows, so only the default preset brand gives a notice with 204.

## Withdrawn

None.

[adr-0011]: ../docs/adr/0011-domain-data-as-typed-go.md
[adr-0019]: ../docs/adr/0019-limit-the-conformance-suite-to-cdr-conformance.md
[adr-0022]: ../docs/adr/0022-run-the-mock-cdr-intermediate-ca-in-the-register.md
[adr-0036]: ../docs/adr/0036-test-the-umbrella-chart-in-a-kind-cluster-in-ci-with-the-conformance-suite-as-a-job-in-the-cluster.md
[agents]: ../AGENTS.md
[cds-banking-apis]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#banking-apis
[cds-json-web-key-sets]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#json-web-key-sets
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[dataholder-design]: ../services/dataholder/design/README.md
[readme]: ../README.md
[readme-data]: ../README.md#data
[readme-development]: ../README.md#development
