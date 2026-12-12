# Conformance suite

The conformance suite in `conformance/` checks that the deployed components of the lab obey the Consumer Data Right (CDR). It is a set of black-box tests of the deployed Register, data holder and data recipient. When a test fails, a component does not conform. This specification states the rules every test in the suite follows.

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
  suite -- "Fetches SSAs, base URIs and the CRL, and sets up participants<br>HTTPS, mTLS" --> register
  suite -- "Registers, obtains authorisations and fetches CDR data<br>HTTPS, mTLS" --> dataholder
  dataholder -- "Fetches the JWKS and calls the software product endpoints<br>HTTPS" --> suite
  suite -- "Fetches the JWKS, connects a bank and stops sharing as a member's browser, and sends notices as a data holder brand<br>HTTPS" --> recipient
  recipient -- "Fetches the test data holder brand's JWKS<br>HTTPS" --> suite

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

- The black-box tests of the deployed Register, data holder and data recipient, in one Go package per component. The Register serves the mock CDR PKI's CRL ([ADR 0022][adr-0022]), so the Register package has the CRL tests.
- The pinned CDS OpenAPI specifications, in each package's `spec/` directory.
- Tests of the data recipient as a participant: its JWKS, one connection to the data holder's default preset brand, withdrawal of that connection, and its CDR Arrangement Revocation endpoint.
- The test code the packages share.

## Non-goals

- The OpenID conformance run (build tag `openid`, `mise run openid-conformance`). It runs the OpenID Foundation's test plan and does not run in CI ([README][readme]).
- Interfaces the CDR does not define: the operator interfaces, the health probes and the operator consoles. Each service's Go tests cover them, and the browser tests cover the UIs ([ADR 0019][adr-0019]).
- The request objects, client assertions, registration JWTs and headers that a data recipient sends to a data holder. Only a data holder sees them, and the suite has no test data holder that a data recipient can connect to.
- The data holder's [fixed OTPs](../services/dataholder/design/consumer-authentication.md#dh-1264). They are a lab-only test feature that [no chart provides](../services/dataholder/design/deployment.md#dh-1353), so a test of them cannot pass in [every environment](#conf-0059). The data holder's Go tests cover them.

## Subject of a test

- <a id="conf-0001"></a>**CONF-0001** A test checks only behaviour the CDR defines: the CDS, the CDR Rules, and the security profile and PKI the CDS specifies. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019])
- <a id="conf-0002"></a>**CONF-0002** A test can call an interface the CDR does not define to set up a state, for example to change a status on the Register or add a customer to the data holder. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019])
- <a id="conf-0003"></a>**CONF-0003** When a test calls an interface the CDR does not define, it does not check that interface. Its subject is a CDR behaviour. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019])
- <a id="conf-0004"></a>**CONF-0004** A requirement for an interface the CDR does not define gets a Go test in its service. `mise run test` runs that test with no part of the lab deployment other than PostgreSQL. ([Judgement: the conformance suite tests only CDR conformance (ADR 0019)][adr-0019])

## Black-box tests

- <a id="conf-0005"></a>**CONF-0005** A test calls the deployed components only through their network interfaces, as a CDR participant or a consumer does. It does not read a database or import a service's code. ([Judgement: tests call only the network interfaces of the deployment](#conf-0034))
- <a id="conf-0006"></a>**CONF-0006** A test acts as a participant does, in these ways. ([the conformance suite acts as a participant](../services/dataholder/design/non-functional-requirements.md#dh-0015))
  - It finds a brand's base URIs through the Register.
  - It fetches each SSA from the Register.
  - It acts as the consumer's browser in an authorisation flow.
- <a id="conf-0007"></a>**CONF-0007** In addition to its own checks, a test checks every response of a CDS API against the pinned CDS OpenAPI specification for the target CDS version. ([Judgement: tests check each CDS response against the pinned specification](#conf-0035))
- <a id="conf-0008"></a>**CONF-0008** Each pinned specification file is an unchanged copy of the CDS file. ([Judgement: pinned specifications with no change](#conf-0036))
- <a id="conf-0009"></a>**CONF-0009** A `SOURCE.md` file next to the pinned specification files records their source and checksum. ([Judgement: pinned specifications with no change](#conf-0036))

## Environment

- <a id="conf-0010"></a>**CONF-0010** The suite runs in each of these environments. ([Judgement: the suite runs on the network of the deployment](#conf-0037))
  - the `conformance` compose service on the lab network, with `mise run conformance`
  - a Job in the namespace of [the CI cluster job](../charts/cdr-lab/DESIGN.md#lab-0110)
- <a id="conf-0058"></a>**CONF-0058** In a cluster, the suite's Job has a Service named `conformance` with the suite's listen ports, so that the services reach the suite at the same URLs as in compose. ([Judgement: the suite runs on the network of the deployment](#conf-0037); [Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="conf-0059"></a>**CONF-0059** No test depends on a name, port or file that exists in only one environment. Every setting comes from the suite's environment. ([Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="conf-0060"></a>**CONF-0060** The suite reads the default preset brand's [browser base URI](../services/dataholder/design/authorisation-server.md#dh-2669) from an environment variable. A test that acts as the browser sends each authorisation flow request to the issuer, with the `authorization_endpoint` path. ([Judgement: the browser of the suite uses the issuer](#conf-0061))
- <a id="conf-0070"></a>**CONF-0070** The suite reads the data holder's default preset brand issuer, as seen on the deployment network, from an environment variable, for example `https://wattle-bank:8081`. When a data recipient supplies an authorisation URL, the test checks that the URL is the browser base URI plus the issuer's `authorization_endpoint` path, and sends the request to the issuer with the same path and query. ([Judgement: the browser of the suite uses the issuer](#conf-0061); [Judgement: a missing setting fails the test](#conf-0038))
- <a id="conf-0062"></a>**CONF-0062** The suite reads these settings for the data recipient's default preset brand from environment variables. The two base URIs are on the deployment network. ([Judgement: a missing setting fails the test](#conf-0038); [Judgement: the browser of the suite reaches the web app on the network](#conf-0066))
  - the legal entity ID
  - the software product ID
  - the public listener's base URI, for example `https://sorrel:8081`
  - the web app listener's base URI on the network, for example `https://sorrel:8085`
- <a id="conf-0063"></a>**CONF-0063** Before a data recipient test uses its settings, it checks the software product's Register record. The record holds the JWKS URI and the recipient base URI of [the public listener](../services/datarecipient/design/participation.md#dr-0703), and [its sector identifier URI](../services/datarecipient/design/participation.md#dr-0730). ([CDS: JSON Web Key Sets][cds-json-web-key-sets]; [Judgement: the operator interface of the Register gives the URIs of a software product](#conf-0069))
- <a id="conf-0064"></a>**CONF-0064** A test that acts as a member's browser sends every web app request to the web app's base URI on the network. The `Host` header is the host and port of the redirect URI in the Register record. ([Judgement: the browser of the suite reaches the web app on the network](#conf-0066))
- <a id="conf-0072"></a>**CONF-0072** The suite acts as one test data holder brand. Its Register record in the seed files is one `ACTIVE` legal entity with one `ACTIVE` brand, the industry `energy` and a `jwksEndpoint` on its own suite listen port, for example `https://conformance:8445/jwks`. No service runs the brand. ([the participants of a test package](#conf-0020); [Judgement: a test data holder brand in the seed for the checks after the signature](#conf-0077))
- <a id="conf-0073"></a>**CONF-0073** The suite reads the `REGISTER_CACHE_INTERVAL` of the data recipient's default preset brand from an environment variable. ([the data recipient's copy of the Register](../services/datarecipient/design/participation.md#dr-0716); [Judgement: a missing setting fails the test](#conf-0038))
- <a id="conf-0011"></a>**CONF-0011** The suite serves the JWKS and endpoints of the software products it acts as. ([Judgement: the suite runs on the network of the deployment](#conf-0037))
- <a id="conf-0012"></a>**CONF-0012** A test reads each setting from an environment variable, which `compose.yaml` or the cluster job's Job sets. ([Judgement: a missing setting fails the test](#conf-0038))
- <a id="conf-0013"></a>**CONF-0013** When an environment variable is not set, the test fails instead of skipping. ([Judgement: a missing setting fails the test](#conf-0038))
- <a id="conf-0014"></a>**CONF-0014** The test files have the build tag `conformance`, so `mise run test` does not run them. ([Judgement: a build tag for the conformance tests](#conf-0039))

## Runs and data

- <a id="conf-0015"></a>**CONF-0015** The suite passes in one run after a new lab: `mise run reset && mise run up && mise run conformance`. It also passes in one run after a new install of the umbrella chart in the cluster job. ([Judgement: the suite passes in one run after a new lab](#conf-0040))
- <a id="conf-0016"></a>**CONF-0016** A test can change the seed data irreversibly, so a second run without a lab reset can fail. ([Judgement: the suite passes in one run after a new lab](#conf-0040))
- <a id="conf-0017"></a>**CONF-0017** No test, requirement or acceptance criterion requires a second run of the suite. ([Judgement: no second run of the suite](#conf-0041))
- <a id="conf-0018"></a>**CONF-0018** One test proves a full sequence: for example, one test registers, deletes and registers again. ([Judgement: one test for each sequence](#conf-0042))
- <a id="conf-0019"></a>**CONF-0019** When a step in a sequence fails, the test stops, because later steps depend on it. ([Judgement: one test for each sequence](#conf-0042))
- <a id="conf-0020"></a>**CONF-0020** A test package that acts as a participant has its own participants in the seed files and its own listen ports. A package that acts as no participant has neither, and creates only its own consumer records, as [each test changes only its own data](#conf-0022) requires. ([Judgement: the test packages run at the same time](#conf-0043))
- <a id="conf-0021"></a>**CONF-0021** `go test` runs the test packages concurrently, not one after the other. ([Judgement: the test packages run at the same time](#conf-0043))
- <a id="conf-0022"></a>**CONF-0022** A test that changes state uses data no other test uses, such as its own participant, customer or account number. ([Judgement: each test changes only its own data](#conf-0044))
- <a id="conf-0056"></a>**CONF-0056** Tests can share a change that is idempotent and reaches the same end state in any order of the tests. For example, every test that needs a revoked client certificate revokes the same fixture with the same reason, and accepts that it is already revoked. ([Judgement: tests share only an idempotent change](#conf-0057))
- <a id="conf-0023"></a>**CONF-0023** All customer, account and transaction data in the tests is invented. ([Judgement: invented data only](#conf-0045))
- <a id="conf-0024"></a>**CONF-0024** Telemetry: the rule on CDR data and personal information in telemetry applies to the tests' mock data as well. ([no CDR data or personal information in telemetry](../pkg/platform/telemetry/DESIGN.md#tele-0004))

## Time

- <a id="conf-0025"></a>**CONF-0025** Performance: a fixed wait in a test lasts 2 seconds or less. ([Judgement: no long waits in the suite](#conf-0046))
- <a id="conf-0026"></a>**CONF-0026** A poll stops as soon as its condition is true. ([Judgement: no long waits in the suite](#conf-0046))
- <a id="conf-0027"></a>**CONF-0027** A poll's limit is the time the requirement or the lab configuration specifies, plus 2 seconds. For example, a status poll's limit is the data holder's status interval in `compose.yaml`, plus 2 seconds. ([Judgement: no long waits in the suite](#conf-0046); [Judgement: a margin of 2 seconds, and 15 seconds when no time is given](#conf-0053))
- <a id="conf-0052"></a>**CONF-0052** When neither a requirement nor the lab configuration specifies a time, a poll's limit is 15 seconds, for example when polling the mail sink for an email. ([Judgement: a margin of 2 seconds, and 15 seconds when no time is given](#conf-0053))
- <a id="conf-0074"></a>**CONF-0074** Before its first check, a test of the test data holder brand sends notices for an unknown arrangement, each with new JWTs, until one gets 422. The poll's limit is the data recipient's Register cache interval plus 2 seconds. ([the limit of a poll](#conf-0027); [Judgement: a test data holder brand in the seed for the checks after the signature](#conf-0077))
- <a id="conf-0028"></a>**CONF-0028** The suite does not check a time rule with a longer period. A Go test that controls the clock proves it in-process, in the service or in its library in `pkg/`. For example, the suite does not check an authorisation code's lifetime or the 10-minute limit on an authorisation flow. ([Judgement: no long waits in the suite](#conf-0046))

## Exceptions

Each row is an exception to the rule on what a test checks, or to the check of every CDS response.

| ID | Test | Exception | Source |
|---|---|---|---|
| <a id="conf-0029"></a>**CONF-0029** | The data holder tests of the end of eligibility, the removal of a software product and the notices | The test reads a customer's arrangements from the operator interface to see an arrangement's end reason and a notice's outcome. | [Judgement: the operator interface shows the end of an arrangement](#conf-0047) |
| <a id="conf-0065"></a>**CONF-0065** | The data recipient test of a connection | The test signs up a member and gives consent through the web app API as set-up. To see the outcome, it reads the customer's arrangements from the bank's operator interface, and the member's accounts from the web app API. | [Judgement: the web app API shows the outcome of a connection](#conf-0067) |
| <a id="conf-0071"></a>**CONF-0071** | The data recipient test of a withdrawal | The test connects a member, as in the connection test, and withdraws consent through the web app API. To see the outcome, it reads the arrangement's end reason from the bank's operator interface. | [Judgement: the web app API shows the outcome of a connection](#conf-0067); [Judgement: the operator interface shows the end of an arrangement](#conf-0047) |
| <a id="conf-0075"></a>**CONF-0075** | The data recipient test of a notice from a bank | The test connects a member, as in the connection test, and withdraws the authorisation through the bank's operator interface. To see the outcome, it reads the notice's outcome from the bank's operator interface and the consent from the web app's dashboard API. | [Judgement: the web app API shows the outcome of a connection](#conf-0067); [Judgement: the operator interface shows the end of an arrangement](#conf-0047) |
| <a id="conf-0076"></a>**CONF-0076** | The data recipient tests of the test data holder brand | The test connects a member to the default preset brand, as in the connection test, to obtain an arrangement with a different bank. To see that a refused notice changes no consent, it reads the consent from the web app's dashboard API. | [Judgement: the web app API shows the outcome of a connection](#conf-0067); [Judgement: a test data holder brand in the seed for the checks after the signature](#conf-0077) |
| <a id="conf-0068"></a>**CONF-0068** | The data recipient tests | The test reads the data recipient's software product from the Register's operator interface, to compare its URIs with the suite's settings. | [Judgement: the operator interface of the Register gives the URIs of a software product](#conf-0069) |
| <a id="conf-0030"></a>**CONF-0030** | The data holder test of the logo | The test checks the logo's `Content-Security-Policy` and `X-Content-Type-Options` headers, which the CDR does not define. | [Judgement: the logo test checks the headers that stop a script](#conf-0048) |
| <a id="conf-0031"></a>**CONF-0031** | The data holder test of the stylesheets and the font of the authentication page | The test checks that the page's stylesheets, and one font they refer to, load from the page's origin. The CDR does not define the page's styles. | [Judgement: the test checks that the authentication page styles load from its origin](#conf-0049) |
| <a id="conf-0032"></a>**CONF-0032** | The Register tests of Get SSA | The test does not check a 200 response against the specification. | [Judgement: no schema check of the SSA body](#conf-0050) |
| <a id="conf-0033"></a>**CONF-0033** | The Register test of an unknown path | The test does not check the response against the specification. | [Judgement: no schema check of an unknown path](#conf-0051) |
| <a id="conf-0054"></a>**CONF-0054** | The data holder tests of the banking APIs, Get Customer and the management of a registration | The test does not check a response against the specification when the operation does not define its status. For example, a 401 from Get Accounts has no check. | [Judgement: no schema check of a status that the operation does not give](#conf-0055) |

## Judgements

### <a id="conf-0034"></a>CONF-0034 Tests call only the network interfaces of the deployment

- Kind: choice
- Basis: Step 3.2. A conformance test checks the deployed component from the outside, as a participant does ([ADR 0019][adr-0019]).
- Reason: The suite then tests the deployment, and it can run against a different implementation of a component. Go's `internal` rule makes importing service code impossible.

### <a id="conf-0035"></a>CONF-0035 Tests check each CDS response against the pinned specification

- Kind: choice
- Basis: Step 3.2. The CDS OpenAPI specification defines the fields, types and enumerations of every response ([ADR 0011][adr-0011]).
- Reason: A field, type or enumeration that differs from the CDS then fails in every test that fetches it.

### <a id="conf-0036"></a>CONF-0036 Pinned specifications with no change

- Kind: choice
- Basis: Step 1. The CDS text and specifications as written are the first source.
- Reason: An edit would make the check match the component instead of the CDS. The checksum shows that the file is unedited.

### <a id="conf-0037"></a>CONF-0037 The suite runs on the network of the deployment

- Kind: choice
- Basis: Step 3.3. The data holder calls each software product's JWKS and endpoints ([the conformance suite acts as a participant](../services/dataholder/design/non-functional-requirements.md#dh-0015)). In a cluster, a pod reaches a process on the CI runner only with extra DNS and routing ([ADR 0036][adr-0036]).
- Reason: The components then call the suite as they call a participant. The suite has the same name in compose and in a cluster, so the seed and certificates do not change.

### <a id="conf-0038"></a>CONF-0038 A missing setting fails the test

- Kind: choice
- Basis: Step 3.2. A check that does not run must not pass.
- Reason: A skip hides a test that did not run, so CI could pass without the check.

### <a id="conf-0039"></a>CONF-0039 A build tag for the conformance tests

- Kind: choice
- Basis: Step 3.3. `mise run test` needs only PostgreSQL ([README: Development][readme-development]).
- Reason: The conformance tests need the full lab deployment. A build tag keeps them out of `mise run test` without other configuration.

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
- Basis: Step 3.3. `go test` does not preserve the order of tests or runs.
- Reason: The alternative is a sequence across tests or runs, which can run out of order.

### <a id="conf-0043"></a>CONF-0043 The test packages run at the same time

- Kind: choice
- Basis: Step 3.3. The test packages are independent.
- Reason: Running the packages one after the other makes the suite slower.

### <a id="conf-0044"></a>CONF-0044 Each test changes only its own data

- Kind: choice
- Basis: Step 3.3. `go test` does not fix the order of a package's tests.
- Reason: The tests of a package can then run in any order.

### <a id="conf-0045"></a>CONF-0045 Invented data only

- Kind: choice
- Basis: Step 3.1. The CDR protects real consumers' data ([README: Data][readme-data]).
- Reason: Invented data cannot disclose a real person's data, so the tests need no controls for real data.

### <a id="conf-0046"></a>CONF-0046 No long waits in the suite

- Kind: choice
- Basis: Step 3.3. A Go test that controls the clock proves a time rule without waiting.
- Reason: A long wait slows every run of the suite.

### <a id="conf-0047"></a>CONF-0047 The operator interface shows the end of an arrangement

- Kind: choice
- Basis: Step 3.1. The subject is a CDR behaviour, but no CDR API shows the test an arrangement's end reason or a notice's outcome.
- Reason: In production, the data holder's consumer dashboard shows these values. The operator interface gives the test the same values.

### <a id="conf-0048"></a>CONF-0048 The logo test checks the headers that stop a script

- Kind: choice
- Basis: Step 3.1. The CDS makes a brand's `logoUri` mandatory ([CDS: Register API schemas][cds-register-schemas]), and a data recipient opens that URL.
- Reason: Only the URL the Register supplies proves that the deployed public listener serves the logo with the headers that stop a script running in it ([data holder specification][dataholder-design]).

### <a id="conf-0049"></a>CONF-0049 The test checks that the authentication page styles load from its origin

- Kind: choice
- Basis: Step 3.3. The data holder pages work without styles ([data holder specification][dataholder-design]).
- Reason: Only a request to the deployed public listener shows that the image contains the built styles and fonts.

### <a id="conf-0050"></a>CONF-0050 No schema check of the SSA body

- Kind: choice
- Basis: Step 3.3. The response body is a JWT without JSON quotes ([the SSA response body](../services/register/design/software-statement-assertion.md#reg-0414)).
- Reason: The specification's string schema cannot validate that body.

### <a id="conf-0051"></a>CONF-0051 No schema check of an unknown path

- Kind: choice
- Basis: Step 3.3. The specification has no such path ([an unknown path returns 404](../services/register/design/register-apis.md#reg-0318)).
- Reason: The specification has no schema to validate the response against, so the test checks only the status and the error code.

### <a id="conf-0053"></a>CONF-0053 A margin of 2 seconds, and 15 seconds when no time is given

- Kind: choice
- Basis: Step 3.3. A poll ends only after the test's request and the change in the component ([a poll stops as soon as its condition is true](#conf-0026)).
- Reason: The 2-second margin covers the request and the change after the configured time. No CDR time rule is under test in a poll without a specified time, so its limit tolerates a lab stall of up to 15 seconds on a loaded CI node.

### <a id="conf-0055"></a>CONF-0055 No schema check of a status that the operation does not give

- Kind: choice
- Basis: Step 3.3. A CDS operation does not define every status the CDS permits. For example, the banking specification defines no 401 or 403 ([CDS: Banking APIs][cds-banking-apis]).
- Reason: The specification has no schema for that status, so the test checks only the status and the error code.

### <a id="conf-0057"></a>CONF-0057 Tests share only an idempotent change

- Kind: choice
- Basis: Step 3.3. `go test` does not fix the order of a package's tests, and a fixture certificate costs a change to the PKI set-up and the seed files.
- Reason: An idempotent change with one end state gives the same result in any order of the tests, so each test that needs it does not need its own fixture.

### <a id="conf-0061"></a>CONF-0061 The browser of the suite uses the issuer

- Kind: choice
- Basis: Step 3.3. The suite runs on the network of the deployment ([Judgement: the suite runs on the network of the deployment](#conf-0037)). In the lab, a bank's browser base URI is on the host's `localhost`, which the suite cannot reach. The public listener serves the same pages for every `Host` ([the pages for every Host](../services/dataholder/design/authorisation-server.md#dh-2672)).
- Reason: The suite still checks that the `authorization_endpoint` is on the browser base URI, and it reaches the same pages at the issuer. In a cluster deployment the two base URIs are equal, so the test is the same.

### <a id="conf-0066"></a>CONF-0066 The browser of the suite reaches the web app on the network

- Kind: choice
- Basis: Step 3.3. The suite runs on the network of the deployment ([Judgement: the suite runs on the network of the deployment](#conf-0037)). In the lab, the data recipient's redirect URI is on the host's `localhost`, which the suite cannot reach. The web app refuses a request whose `Host` is not in its allowlist ([the `Host` allowlist](../pkg/platform/consolehttp/DESIGN.md#cnsl-0004)).
- Reason: Using the redirect URI's `Host` lets the suite use the web app as a browser on the host does, without changing the lab's allowlist. In a cluster deployment the base URI on the network and the redirect URI have the same host, so the test is the same.

### <a id="conf-0067"></a>CONF-0067 The web app API shows the outcome of a connection

- Kind: choice
- Basis: Step 3.1. The subject is a CDR behaviour of the data recipient: registration, the authorisation flow, the token exchange and collection. No CDR API of the data recipient shows the outcome to a test.
- Reason: The arrangement at the bank shows that authorisation completed. The accounts in the web app show that the data recipient obtained the tokens and collected the data.

### <a id="conf-0069"></a>CONF-0069 The operator interface of the Register gives the URIs of a software product

- Kind: choice
- Basis: Step 3.1. A data holder obtains a software product's public keys only from the URI on the Register ([CDS: JSON Web Key Sets][cds-json-web-key-sets]). No public API of the Register exposes a software product's URIs. The SSA includes them, but only for the software product, with its client certificate.
- Reason: The check proves that the data recipient serves the URIs a data holder receives in the SSA. The operator interface returns the same record the Register puts in the SSA.

### <a id="conf-0077"></a>CONF-0077 A test data holder brand in the seed for the checks after the signature

- Kind: choice
- Basis: Step 3.3. Only a key the Register supplies passes [the data recipient's signature check](../services/datarecipient/design/arrangement-revocation.md#dr-1221). The data recipient copies the Register at start-up and at each interval ([the Register copy](../services/datarecipient/design/participation.md#dr-0716)). The web app offers only an active banking brand ([the banks the web app offers](../services/datarecipient/design/participation.md#dr-0719)).
- Reason: The checks after the signature are the endpoint's security checks, for example that a bank cannot end another bank's consent. A brand in the seed is in the copy after a new lab, and the industry `energy` keeps it out of the web app. Only a real bank has an arrangement the data recipient knows, so only the default preset brand gets a 204 for a notice.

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
