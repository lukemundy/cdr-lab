# Mock data holder: Deployment

This area covers the data holder's listeners, the four preset brands in the lab, the lab-only features that no other area covers, and publication of the data holder image and Helm chart. An operator deploys a data holder brand to Kubernetes from the image and chart that CI publishes. The publication and chart rules apply to the artifacts and to CI, not to a deployment.

## Listeners

- <a id="dh-2622"></a>**DH-2622** The data holder has four listeners. ([Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
  - the internal listener, with plain HTTP
  - the public listener, with TLS and no client authentication
  - the mTLS listener, with TLS and a required client certificate
  - the online bank site listener, with TLS, [when the site is on](online-bank-site-sign-in.md#dh-2075)
- <a id="dh-2623"></a>**DH-2623** The internal listener serves these route groups, [each with its own security policy](../../../pkg/platform/httpserver/DESIGN.md#srv-0009). ([Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
  - the health probes
  - the operator interface
  - the operator console, when it is on
- <a id="dh-2624"></a>**DH-2624** The setting `INTERNAL_ALLOWED_HOSTS` is the `Host` allowlist for the operator interface and the console. Its values are [`Host` header values](../../../pkg/platform/hostallowlist/DESIGN.md#host-0001). For example, `127.0.0.1:8180`. ([Judgement: a Host allowlist with no default](../../../pkg/platform/operatorhttp/DESIGN.md#opi-0009); [Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="dh-2629"></a>**DH-2629** In a process that serves the operator interface, the setting `INTERNAL_ALLOWED_HOSTS` is required and has no default. ([Judgement: a Host allowlist with no default](../../../pkg/platform/operatorhttp/DESIGN.md#opi-0009))
- <a id="dh-2625"></a>**DH-2625** A process that runs only the workers serves only the health probes on the internal listener. ([a process needs only the settings that it uses](non-functional-requirements.md#dh-0010); [Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="dh-2626"></a>**DH-2626** The chart defines one container port and one Service port for each listener that the release runs. ([Judgement: listeners by TLS mode and audience (ADR 0025)][adr-0025])
- <a id="dh-2648"></a>**DH-2648** Each TLS listener reads its certificate from a certificate file and a key file, and [uses a renewed certificate without a restart](../../../pkg/cds/DESIGN.md#cdsl-0089). For example, the mTLS listener uses a CDR server certificate that a CronJob renewed. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])

## Lab-only features

A production data holder lacks these features. Real components must not depend on them ([mock component, real component][glossary-mock-real]).

- <a id="dh-1300"></a>**DH-1300** The online bank site is a lab-only feature, which the lab turns on for every running instance. A production data holder has its own web site. ([online bank site](online-bank-site.md); [mock component, real component][glossary-mock-real])

## Preset brands in the lab

- <a id="dh-1302"></a>**DH-1302** CI runs only [the default preset brand](brand.md#dh-0363). ([Judgement: one preset brand by default](#dh-1360))
- <a id="dh-1303"></a>**DH-1303** With the compose profile `all-banks`, the lab also runs `redgum-bank`, `harbour-bank` and `kestrel-bank`, from the same data holder image. ([the four preset brands at the same time](brand.md#dh-0365); [Judgement: one preset brand by default](#dh-1360); [Judgement: the name `all-banks` for the profile](#dh-1361))
- <a id="dh-1304"></a>**DH-1304** With the profile `all-banks`, every instance is healthy, and each instance's Get Products response returns the product catalogue of its own preset brand. ([the four preset brands at the same time](brand.md#dh-0365))
- <a id="dh-1305"></a>**DH-1305** Each instance has its own database and a service user that can connect only to that database. ([ADR 0002][adr-0002]; [ADR 0020][adr-0020])
- <a id="dh-1306"></a>**DH-1306** Each instance has its own TLS certificate from the mock public CA and its own CDR server certificate. ([PKI specification](../../../pki/DESIGN.md); [a public CA certificate on the public listener](api-standards.md#dh-0461); [a CDR CA certificate on the mTLS listener](api-standards.md#dh-0463))
- <a id="dh-1307"></a>**DH-1307** An instance's CDR server certificate has the brand's legal entity name as its O, and the instance's host name as its CN and as a SAN. For example, O is "Wattle Bank Limited" and CN is `wattle-bank`. ([PKI specification](../../../pki/DESIGN.md); [a CDR CA certificate on the mTLS listener](api-standards.md#dh-0463))
- <a id="dh-1308"></a>**DH-1308** Each instance has its own sender address for the OTP email, `no-reply@<name>bank.test`, for example `no-reply@wattlebank.test`. ([the sender of an email](../../../pkg/platform/email/DESIGN.md#mail-0001); [Judgement: legal entity names that end with "Limited", and `.test` domains](#dh-1365))
- <a id="dh-1309"></a>**DH-1309** Each instance's OTP email shows that instance's brand. ([the sender of an email](../../../pkg/platform/email/DESIGN.md#mail-0001); [the logo in the OTP email](consumer-authentication.md#dh-1252))
- <a id="dh-1310"></a>**DH-1310** On the host, an instance's ports form a block of six, and each listener has the same last digit in every block. ([Judgement: a block of six ports for each instance, in one pattern](#dh-1362))
  - 0: the internal listener
  - 1: the public listener
  - 3: the mTLS listener
  - 5: the online bank site listener
- <a id="dh-1311"></a>**DH-1311** The instances' port blocks are these. ([Judgement: a block of six ports for each instance, in one pattern](#dh-1362))
  - `wattle-bank`: 8180 to 8185
  - `redgum-bank`: 8280 to 8285
  - `harbour-bank`: 8380 to 8385
  - `kestrel-bank`: 8480 to 8485
- <a id="dh-1312"></a>**DH-1312** The databases, users and certificates for all four instances exist in every lab, even without the profile, so a lab that turns the profile on later needs no reset. ([PostgreSQL image][postgres-image-init]; [Judgement: the set-up of all four instances, also with no profile](#dh-1363))
- <a id="dh-2674"></a>**DH-2674** In the lab, each instance's [browser base URI](authorisation-server.md#dh-2669) is `https://localhost` plus the host port of its public listener. For example, `https://localhost:8181` for `wattle-bank` and `https://localhost:8281` for `redgum-bank`. ([Judgement: a browser base URI for the authorisation endpoint](authorisation-server.md#dh-2673))
- <a id="dh-2675"></a>**DH-2675** `mise run openid-conformance` runs the default preset brand with its issuer as the browser base URI, because the OpenID conformance suite's browser is on the lab network. ([Judgement: a browser base URI for the authorisation endpoint](authorisation-server.md#dh-2673))
- <a id="dh-2677"></a>**DH-2677** In the lab, each instance resolves the name `host.docker.internal` to the host, so a lab user can serve a software product's JWKS on the host at `https://host.docker.internal:<port>`. ([Judgement: the host as `host.docker.internal` for the lab services](#dh-2678))
- <a id="dh-1313"></a>**DH-1313** The lab's Register seed has a record for each of the four preset brands, each with its own legal entity. ([Judgement: Register records with the status `ACTIVE` for the brands that do not run](#dh-1364))
- <a id="dh-1314"></a>**DH-1314** The legal entity and brand of each record have the status `ACTIVE`, even without the profile. ([Judgement: Register records with the status `ACTIVE` for the brands that do not run](#dh-1364))
- <a id="dh-1315"></a>**DH-1315** Each record has its preset brand's brand name and its instance's base URIs. ([CDS: Register API schemas][cds-register-schemas])
- <a id="dh-1316"></a>**DH-1316** Each record's legal entity name is the brand name followed by "Limited". For example, "Wattle Bank Limited". ([CDS: Register API schemas][cds-register-schemas]; [Judgement: legal entity names that end with "Limited", and `.test` domains](#dh-1365))
- <a id="dh-1317"></a>**DH-1317** Each record's `websiteUri` is `https://<name>bank.test`. For example, `https://wattlebank.test`. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: legal entity names that end with "Limited", and `.test` domains](#dh-1365))
- <a id="dh-1318"></a>**DH-1318** The lab starts without a profile, and a service without a profile does not depend on a service in a profile. ([Compose: profiles][compose-profiles])
- <a id="dh-1319"></a>**DH-1319** CI checks that the compose file is valid with the profile `all-banks` on. CI starts no other preset brand, except `redgum-bank` in [the data recipient CI job](../../datarecipient/design/deployment.md#dr-0623). ([Judgement: no CI job for the other preset brands](#dh-1366))
- <a id="dh-1320"></a>**DH-1320** The conformance suite runs against the default preset brand only. ([Judgement: no CI job for the other preset brands](#dh-1366))
- <a id="dh-1321"></a>**DH-1321** After `mise run down` or `mise run reset`, no container remains for a lab service that the compose file no longer defines. For example, the container of a renamed service is removed. ([Compose: down][compose-down]; [Judgement: down and reset remove the orphan containers](#dh-1367))

## Publication

- <a id="dh-1325"></a>**DH-1325** CI publishes the data holder image from `main` to `ghcr.io/lukemundy/cdr-lab/dataholder`. Its tags are the full and short commit IDs. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029]; [Judgement: commit ID tags and versions, as for the other published artifacts](#dh-1370))
- <a id="dh-1326"></a>**DH-1326** CI publishes a commit's image only after these jobs for that commit pass: lint, test, conformance, web and the data holder image. ([GitHub Actions: `needs`][gha-needs]; [Judgement: the image publishes only after its gate jobs pass or are skipped](#dh-1371))
- <a id="dh-1327"></a>**DH-1327** When a gate job fails or is cancelled, CI does not publish the image. When CI skips a job because its inputs did not change, CI still publishes the image. ([GitHub Actions: status check functions][gha-status-checks]; [Judgement: the image publishes only after its gate jobs pass or are skipped](#dh-1371))
- <a id="dh-1328"></a>**DH-1328** Each commit on `main` that changes an input of the image gets an image. The inputs are these. ([Judgement: the image job runs for each input of the image](#dh-1372))
  - the data holder's Go code
  - the Go code in `pkg/`
  - `go.mod` and `go.sum`
  - the web workspace
  - the data holder's `Dockerfile`
- <a id="dh-1329"></a>**DH-1329** A pull request's image job has the same inputs as the `main` image job. ([Judgement: the image job runs for each input of the image](#dh-1372))
- <a id="dh-1330"></a>**DH-1330** The data holder in a published image identifies its commit in telemetry: [`service.version` is the build's short commit ID](../../../pkg/platform/telemetry/DESIGN.md#tele-0003). The image tag carries the same short commit ID. ([`service.version` is the short commit ID](../../../pkg/platform/telemetry/DESIGN.md#tele-0003); [Judgement: commit ID tags and versions, as for the other published artifacts](#dh-1370))
- <a id="dh-1331"></a>**DH-1331** When the chart changes or when CI publishes the data holder image, CI publishes the chart from `main` as `oci://ghcr.io/lukemundy/cdr-lab/charts/dataholder`. The version is `0.0.0-g<short commit>`. ([Register chart][register-chart]; [Judgement: commit ID tags and versions, as for the other published artifacts](#dh-1370); [Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="dh-1332"></a>**DH-1332** CI publishes a commit's chart only after that commit's chart tests pass. ([Judgement: the chart publishes after only its own tests pass](#dh-1373))
- <a id="dh-2642"></a>**DH-2642** Each data holder image that CI publishes is an OCI image index containing an image for `linux/amd64` and one for `linux/arm64`. ([OCI: image index][oci-image-index]; [Judgement: images for linux/amd64 and linux/arm64 (ADR 0030)][adr-0030])
- <a id="dh-2643"></a>**DH-2643** Integrity: the index's `linux/amd64` image has the same configuration digest as the image that the gate jobs for its commit tested. ([Judgement: images for linux/amd64 and linux/arm64 (ADR 0030)][adr-0030])
- <a id="dh-2644"></a>**DH-2644** The `appVersion` of a chart from `main` is the full commit ID of the data holder's [image commit](../../../docs/spec/glossary.md#image-commit) at that commit. ([Helm: charts][helm-charts]; [Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="dh-2645"></a>**DH-2645** CI publishes the chart from `main` only when no commit after the image commit of the data holder changes an input of the image. For example, when a commit changes an input of the image, the chart waits until CI publishes that commit's image. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="dh-2647"></a>**DH-2647** The data holder image and chart of a [release](../../../tools/release/DESIGN.md#rls-0009) carry the release's version. ([Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])

## Chart

- <a id="dh-1340"></a>**DH-1340** One image and one chart serve all brands. Brands differ only in the chart values and the brand directory. ([Judgement: one artifact for all brands](#dh-1374))
- <a id="dh-2646"></a>**DH-2646** When the values set no image tag, the chart uses its `appVersion` as the data holder image tag. An image tag value overrides the `appVersion`. ([Helm: charts][helm-charts]; [Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="dh-1341"></a>**DH-1341** No chart default is specific to one deployment. For example, the base URIs have no default. ([Judgement: no default for a value of one deployment](#dh-1375))
- <a id="dh-1342"></a>**DH-1342** When a value that every deployment must set is absent, the chart does not render, and the error names the value. ([Helm: `required`][helm-required]; [Judgement: no default for a value of one deployment](#dh-1375))
- <a id="dh-1343"></a>**DH-1343** The chart README lists every value and Secret that a brand deployment needs. ([Judgement: the chart uses existing Secrets and makes none](#dh-1376))
- <a id="dh-1344"></a>**DH-1344** The chart creates no Secrets. For example, the values name an existing Secret that holds the public listener's TLS key. ([Judgement: the chart uses existing Secrets and makes none](#dh-1376))
- <a id="dh-1345"></a>**DH-1345** The values select exactly one brand: a preset brand by name, or the name of an existing ConfigMap that holds a brand directory. ([Judgement: the brand directory of a data holder (ADR 0023)][adr-0023]; [Judgement: the brand directory as an existing ConfigMap that the operator makes](#dh-1377))
- <a id="dh-1346"></a>**DH-1346** When the values select no brand or two brands, the chart does not render. ([Judgement: the brand directory as an existing ConfigMap that the operator makes](#dh-1377))
- <a id="dh-1347"></a>**DH-1347** The data holder receives the ConfigMap's files as one directory, not file by file. ([Kubernetes: ConfigMap volume][k8s-configmap-volume]; [Judgement: the brand directory as an existing ConfigMap that the operator makes](#dh-1377))
- <a id="dh-1348"></a>**DH-1348** Before the data holder starts, the chart applies the migrations as the owner user. ([Kubernetes: init containers][k8s-init-containers]; [ADR 0020][adr-0020])
- <a id="dh-1349"></a>**DH-1349** After the migrations complete, the chart loads the brand's product catalogue as the service user when the data holder has no products, and the data holder starts after the load. ([the product load](product-reference-data.md); [Kubernetes: init containers][k8s-init-containers]; [Judgement: the chart loads the product catalogue when no products exist](#dh-1378))
- <a id="dh-1350"></a>**DH-1350** The chart runs one pod, and an upgrade stops the old pod before it starts the new one. ([Judgement: a restart keeps the data, and not the flows or the sessions](non-functional-requirements.md#dh-0022))
- <a id="dh-1351"></a>**DH-1351** The chart builds the Register JWKS URL from the Register's public APIs base URI and the CDS path `/cdr-register/v1/jwks`. For example, for the base URI `https://register.test`, the URL is `https://register.test/cdr-register/v1/jwks`. ([CDS: Register APIs][cds-register-apis]; [Judgement: a Register JWKS URL from the public base URI of the Register](#dh-1379))
- <a id="dh-2676"></a>**DH-2676** The chart sets the browser base URI to the public base URI and has no value of its own for it. ([Judgement: a browser base URI for the authorisation endpoint](authorisation-server.md#dh-2673))
- <a id="dh-1352"></a>**DH-1352** The [participant statuses interval](registration-management.md#dh-0683) is a value without a default. ([Judgement: no default for a value of one deployment](#dh-1375))
- <a id="dh-1353"></a>**DH-1353** The chart has no value for [fixed OTPs](consumer-authentication.md#dh-1264). ([Judgement: no fixed OTPs in the chart](#dh-1380))
- <a id="dh-1354"></a>**DH-1354** The operator console and the online bank site are off by default, and each has a value that turns it on. ([Judgement: the lab-only UIs are off by default in the chart](#dh-1381))
- <a id="dh-1355"></a>**DH-1355** A deployment of one brand from the published image and chart passes its readiness probe, after which Get Products and the OpenID Provider configuration respond on its public listener. ([the readiness probe](../../../pkg/platform/httpserver/DESIGN.md#srv-0002); [the readiness after the first participant statuses](registration-management.md#dh-0689))
- <a id="dh-1356"></a>**DH-1356** The repository has one set of example values for each of the four preset brands. ([Judgement: example values for each preset brand](#dh-1382))
- <a id="dh-1357"></a>**DH-1357** Each set of example values holds only its brand's values, and a deployment adds the others. ([Judgement: example values for each preset brand](#dh-1382))
  - the preset brand
  - the brand ID
  - the base URIs of the public and secure APIs
  - the sender address of the OTP email
- <a id="dh-1358"></a>**DH-1358** The brand ID and base URIs in each set match the brand's record in the Register's example seed. ([Register: the example seed of the four preset brands][register-deployment]; [Judgement: example values for each preset brand](#dh-1382))

## Judgements

### <a id="dh-1360"></a>DH-1360 One preset brand by default

- Kind: choice
- Basis: Step 3.3. No source specifies how many brands a test lab has.
- Reason: The lab and CI then need no more memory or time than they would with one brand.

### <a id="dh-1361"></a>DH-1361 The name `all-banks` for the profile

- Kind: choice
- Basis: Step 3.3. Compose allows any name for a profile ([Compose: profiles][compose-profiles]).
- Reason: The name `all-banks` says what the profile adds, as the names `openid` and `telemetry` do.

### <a id="dh-1362"></a>DH-1362 A block of six ports for each instance, in one pattern

- Kind: choice
- Basis: Step 3.3. No source specifies a lab's ports.
- Reason: Ports 8280 to 8485 are not used in the lab. An operator can find every listener of every instance from one pattern, and each listener's last digit matches [the same listener on the Register](../../register/design/deployment.md#reg-1500).

### <a id="dh-1363"></a>DH-1363 The set-up of all four instances, also with no profile

- Kind: choice
- Basis: Step 3.3. The PostgreSQL image runs its initialisation scripts only when the data directory is empty ([PostgreSQL image][postgres-image-init]).
- Reason: A database that only the profile creates is missing when a lab turns the profile on later. An empty database and three more certificates cost little, and the application role's grants then do not depend on a service in the profile ([Compose: profiles][compose-profiles]).

### <a id="dh-1364"></a>DH-1364 Register records with the status `ACTIVE` for the brands that do not run

- Kind: choice
- Basis: Step 3.3. No source specifies a test lab's Register data.
- Reason: A brand's status on the Register is a fact about its registration, not about whether its instance runs. To a client, a brand that does not run looks the same as a brand with an outage, which a data recipient must handle anyway. A seed for each profile would need a second seed file and a second load mode.

### <a id="dh-1365"></a>DH-1365 Legal entity names that end with "Limited", and `.test` domains

- Kind: choice
- Basis: Step 3.3. The `legalEntityName` is limited to 36 characters ([CDS: Register API schemas][cds-register-schemas]). The [invented domains](brand.md#dh-0362) use `.test`.
- Reason: An Australian bank is a public company, and its name ends with "Limited". Each name is within the limit.

### <a id="dh-1366"></a>DH-1366 No CI job for the other preset brands

- Kind: choice
- Basis: Step 3.3. No source requires testing more than one brand.
- Reason: The conformance suite runs against the default preset brand only. A CI job that starts the profile would prove only that three more containers start, at the cost of three more instances on a single-node runner. The lab deployment proves all four instances after the merge. A browser test of a data recipient that connects two banks needs only one more bank.

### <a id="dh-2678"></a>DH-2678 The host as `host.docker.internal` for the lab services

- Kind: choice
- Basis: Step 3.3. A data holder fetches the SSA's `jwks_uri` at each registration ([the connection to the `jwks_uri`](registration.md#dh-0623)), and the Register fetches a software product's JWKS at each token request. In the lab, these services are on the lab network, and `localhost` in a container is the container. Compose maps a name to the host's address with the `extra_hosts` value `host-gateway` ([Compose: extra_hosts][compose-extra-hosts]). Docker and Podman 5 or later support this value.
- Reason: A lab user who develops a data recipient on the host can run it outside a container, and the lab services can still fetch its JWKS. The lab user serves the JWKS with a certificate from the mock public CA for the name `host.docker.internal`, because the lab services trust only the lab's public CAs.

### <a id="dh-1367"></a>DH-1367 Down and reset remove the orphan containers

- Kind: choice
- Basis: Step 3.2. Compose removes containers for a service that the compose file does not define only with `--remove-orphans` ([Compose: down][compose-down]).
- Reason: A renamed service's container can keep holding a lab port, and the next lab start then fails.

### <a id="dh-1370"></a>DH-1370 Commit ID tags and versions, as for the other published artifacts

- Kind: choice
- Basis: Step 3.3. The repository publishes each service's image with the full and short commit IDs as tags ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029]), and the Register chart with the version `0.0.0-g<short commit>` ([Register chart][register-chart]).
- Reason: All the repository's images and charts then follow one pattern, and an operator finds each artifact's commit the same way.

### <a id="dh-1371"></a>DH-1371 The image publishes only after its gate jobs pass or are skipped

- Kind: choice
- Basis: Step 3.2. A job with `needs` is skipped when a job it needs fails, unless its condition uses a status check function ([GitHub Actions: `needs`][gha-needs], [GitHub Actions: status check functions][gha-status-checks]).
- Reason: CI skips a job only when its inputs did not change, so the previous commit's result applies. "Tested image" then has one meaning for every service's image. The conformance job and the image job test the same images, which one job builds for the commit.

### <a id="dh-1372"></a>DH-1372 The image job runs for each input of the image

- Kind: choice
- Basis: Step 3.3. No source specifies a CI job's path filter.
- Reason: With only the browser tests' inputs as the filter, a commit that changes only Go code outside the UI gets no image. One filter for pull requests and `main` is simplest.

### <a id="dh-1373"></a>DH-1373 The chart publishes after only its own tests pass

- Kind: choice
- Basis: Step 3.3. No source specifies the gate for publishing a chart.
- Reason: A failure in the service's tests does not make the chart incorrect. The chart waits only for [the image that its default refers to](#dh-2645), and that image passed its own gate.

### <a id="dh-1374"></a>DH-1374 One artifact for all brands

- Kind: choice
- Basis: Step 3.3. The brand directory selects the brand ([ADR 0023][adr-0023]).
- Reason: One artifact for each brand would be a second copy of the same code.

### <a id="dh-1375"></a>DH-1375 No default for a value of one deployment

- Kind: choice
- Basis: Step 3.3. Helm can refuse to render when a value is absent ([Helm: `required`][helm-required]).
- Reason: A default that is correct for one deployment is wrong for others, and a deployment that omits the value would then start with the wrong value.

### <a id="dh-1376"></a>DH-1376 The chart uses existing Secrets and makes none

- Kind: choice
- Basis: Step 3.3. The Register chart creates no Secrets and uses existing Secrets ([Register chart][register-chart]).
- Reason: The operator creates the keys and certificates with the deployment's own tools, and the two charts work the same way. The README is then the single list of Secrets that an operator creates.

### <a id="dh-1377"></a>DH-1377 The brand directory as an existing ConfigMap that the operator makes

- Kind: choice
- Basis: Step 3.2. Helm reads only the files in the chart, so a published chart cannot create a ConfigMap from a brand directory in the repository ([Helm: chart files][helm-files]). A ConfigMap volume mount with `subPath` receives no updates ([Kubernetes: ConfigMap volume][k8s-configmap-volume]).
- Reason: A base64 brand directory in the values is hard to review. The operator creates the ConfigMap from the directory with `kubectl create configmap --from-file`.

### <a id="dh-1378"></a>DH-1378 The chart loads the product catalogue when no products exist

- Kind: choice
- Basis: Step 3.3. No source specifies how to load product reference data into a mock data holder.
- Reason: Each preset brand and brand directory has a product catalogue, and the load changes nothing when products exist. The data holder is a mock, so its chart can run a lab-only feature, as the lab does.

### <a id="dh-1379"></a>DH-1379 A Register JWKS URL from the public base URI of the Register

- Kind: choice
- Basis: Step 1. The CDS places the Register's JWKS at `/cdr-register/v1/jwks` on its public APIs base URI ([CDS: Register APIs][cds-register-apis]).
- Reason: The chart then has one value fewer, and the path cannot differ.

### <a id="dh-1380"></a>DH-1380 No fixed OTPs in the chart

- Kind: choice
- Basis: Step 3.3. A fixed OTP is a test feature for the OpenID conformance suite in the lab ([Judgement: fixed OTPs for the OpenID conformance suite](consumer-authentication.md#dh-1288)).
- Reason: A cluster deployment does not run that suite, and an operator cannot set a value by mistake if the chart does not have it.

### <a id="dh-1381"></a>DH-1381 The lab-only UIs are off by default in the chart

- Kind: choice
- Basis: Step 3.3. The Register chart leaves its console off by default ([Register chart][register-chart]).
- Reason: The operator console and the online bank site are lab-only features. A deployment turns on only the features it uses.

### <a id="dh-1382"></a>DH-1382 Example values for each preset brand

- Kind: choice
- Basis: Step 3.3. The Register gives data recipients the endpoints in a brand's record ([CDS: Register APIs][cds-register-apis]).
- Reason: A release with different base URIs becomes ready, because an empty list of statuses counts as success, but data recipients cannot find it. The other values belong to the deployment. One set for each brand gives each release one file.

[adr-0002]: ../../../docs/adr/0002-data-store.md
[adr-0020]: ../../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md
[adr-0023]: ../../../docs/adr/0023-give-the-brand-of-a-data-holder-as-a-strict-brand-directory.md
[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[adr-0027]: ../../../docs/adr/0027-release-all-artifacts-with-one-version-from-a-manual-workflow-on-main.md
[adr-0029]: ../../../docs/adr/0029-promote-the-tested-image-of-each-service-to-a-release-with-no-rebuild.md
[adr-0032]: ../../../docs/adr/0032-issue-each-cdr-certificate-of-a-deployment-through-the-register-and-renew-it-with-no-manual-step.md
[adr-0030]: ../../../docs/adr/0030-build-each-service-image-for-linux-amd64-and-linux-arm64-with-a-cross-compile.md
[cds-register-apis]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-apis
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[compose-down]: https://docs.docker.com/reference/cli/docker/compose/down/
[compose-profiles]: https://docs.docker.com/reference/compose-file/profiles/
[gha-needs]: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#jobsjob_idneeds
[gha-status-checks]: https://docs.github.com/en/actions/reference/workflows-and-actions/expressions#status-check-functions
[helm-charts]: https://helm.sh/docs/topics/charts/
[helm-files]: https://helm.sh/docs/chart_template_guide/accessing_files/
[helm-required]: https://helm.sh/docs/howto/charts_tips_and_tricks/#using-the-required-function
[k8s-configmap-volume]: https://kubernetes.io/docs/concepts/storage/volumes/#configmap
[k8s-init-containers]: https://kubernetes.io/docs/concepts/workloads/pods/init-containers/
[oci-image-index]: https://github.com/opencontainers/image-spec/blob/main/image-index.md
[postgres-image-init]: https://hub.docker.com/_/postgres
[glossary-mock-real]: ../../../docs/spec/glossary.md#mock-component-real-component
[register-chart]: ../../../charts/register/README.md
[register-deployment]: ../../register/design/deployment.md#reg-0920
[compose-extra-hosts]: https://docs.docker.com/reference/compose-file/services/#extra_hosts
