# Umbrella chart

The umbrella chart `cdr-lab` deploys the lab to one namespace of a Kubernetes cluster as one Helm release: the mock CDR Register, a set of the four preset brands of the mock data holder, and a set of the preset brands of the mock data recipient. Its values supply the seed data: each brand's participants and customers. The chart creates the mock CDR CA when it is absent, obtains and renews the CDR certificates from the Register, and obtains the public TLS certificates from cert-manager or from existing Secrets. A [cluster deployment](../../docs/spec/glossary.md#cluster-deployment) is a lab, not a production service ([ADR 0033][adr-0033]).

## Context

```mermaid
flowchart LR
  labuser["Lab user<br>[Person]"]
  ci["CI<br>[External system]"]
  chart["Umbrella chart<br>[System]"]
  k8s["Kubernetes API<br>[External system]"]
  certmanager["cert-manager<br>[External system]"]
  gateway["Cluster Gateway<br>[External system]"]
  postgres["PostgreSQL<br>[External system]"]
  client["CDR client outside the cluster<br>[External system]"]

  labuser -- "Installs and upgrades a release<br>Helm" --> chart
  ci -- "Installs a release in a kind cluster<br>Helm" --> chart
  chart -- "Creates the workloads, Jobs and Secrets<br>HTTPS" --> k8s
  chart -- "Requests the public TLS certificates<br>Certificate resources" --> certmanager
  chart -- "Attaches the routes<br>Gateway API" --> gateway
  chart -- "Stores each service's data<br>PostgreSQL protocol" --> postgres
  client -- "Calls the public and secure APIs<br>HTTPS, mTLS" --> gateway

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class labuser person
  class chart system
  class ci,k8s,certmanager,gateway,postgres,client external
```

## Library specifications

None.

## Goals

- One release that deploys the Register, a set of preset brands and a set of preset data recipient brands, with no step on a host other than creating the deployment's databases and Secrets.
- No way to supply a brand with values that disagree with its Register record.
- The same participants and customers after a new install with the same values, and the values' new seed records after an upgrade.
- CDR certificates that the Register issues and that are replaced before they expire, with no manual step.
- A CI job that installs the chart and runs the conformance suite against it.

## Non-goals

- PostgreSQL, the mail server, cert-manager and the Gateway. The cluster or the lab user provides them ([ADR 0033][adr-0033]).
- A brand from a mounted brand directory. The [data holder chart](../dataholder/README.md) deploys it.
- More than one instance of a service, and data that survives an upgrade before version 1.0.0 ([ADR 0027][adr-0027]).
- Operator identity and a login for the consoles ([production gaps][production-gaps]).

## Release and namespace

- <a id="lab-0001"></a>**LAB-0001** One release of the chart deploys the Register and each brand and data recipient brand that the values define. ([Judgement: one umbrella chart (ADR 0033)][adr-0033])
- <a id="lab-0002"></a>**LAB-0002** The chart puts each resource in the release's namespace. ([Judgement: one umbrella chart (ADR 0033)][adr-0033])
- <a id="lab-0003"></a>**LAB-0003** The Register's Service is named `register`. Each brand's and each data recipient brand's Service is named after its preset brand, for example `wattle-bank` and `sorrel`. ([Judgement: the compose service names as Service names](#lab-0100))
- <a id="lab-0004"></a>**LAB-0004** The chart README says that a namespace holds one release of the chart. ([Judgement: the compose service names as Service names](#lab-0100))
- <a id="lab-0005"></a>**LAB-0005** No default value in the chart is specific to one deployment. When a value that each deployment must supply is absent, the chart does not render and the error names the value. ([Judgement: no default for a value of one deployment](../../services/dataholder/design/deployment.md#dh-1375))
- <a id="lab-0006"></a>**LAB-0006** Each service's operator console and each brand's online bank site are off by default, and each has a value that turns it on. ([Judgement: the lab-only UIs are off by default in the chart](../../services/dataholder/design/deployment.md#dh-1381))
- <a id="lab-0007"></a>**LAB-0007** The chart creates no PostgreSQL. For the Register, each brand and each data recipient brand, the values supply the database host and name and the Secrets of the owner user and the service user. ([Judgement: one umbrella chart (ADR 0033)][adr-0033]; [ADR 0020][adr-0020])
- <a id="lab-0008"></a>**LAB-0008** The values name an existing Secret that holds the operator token. The Register, each brand and each Job of the chart use that token. ([Judgement: one umbrella chart (ADR 0033)][adr-0033])

## Brands and participants

- <a id="lab-0010"></a>**LAB-0010** The values define the release's brands as a map. Each key is the name of a preset brand, for example `wattle-bank`. ([the four preset brands](../../services/dataholder/design/brand.md#dh-0365); [Judgement: the brands as a map keyed by preset name](#lab-0101))
- <a id="lab-0011"></a>**LAB-0011** When a key of the brands is not the name of a preset brand, the chart does not render. The error lists the four names. ([Judgement: the brands as a map keyed by preset name](#lab-0101))
- <a id="lab-0012"></a>**LAB-0012** The chart contains the Register record of each preset brand: the legal entity, the brand, their identifiers, names and statuses, and the `websiteUri`. ([Judgement: the chart has the Register record of each preset brand](#lab-0102))
- <a id="lab-0013"></a>**LAB-0013** Each preset brand's Register record in the chart has the identifiers, names, statuses and `websiteUri` of its record in the example seed of the four preset brands. ([the example seed of the four preset brands](../../services/register/design/deployment.md#reg-0920); [Judgement: the chart has the Register record of each preset brand](#lab-0102))
- <a id="lab-0014"></a>**LAB-0014** A brand's values contain no field of its Register record and hold only its deployment settings. ([Judgement: the chart has the Register record of each preset brand](#lab-0102))
  - the host names and ports of its listeners
  - its database
  - its mail settings
  - the lab-only UIs that are on
- <a id="lab-0015"></a>**LAB-0015** The chart generates the Register's participant seed file. The file contains the Register record of each brand in the release, plus the additional participants from the values. ([Register: the participant seed in the chart](../../services/register/design/deployment.md#reg-0911); [Judgement: the chart makes the seed from its values](#lab-0103))
- <a id="lab-0016"></a>**LAB-0016** The seed file has no record for a preset brand that the release does not run. ([Judgement: the chart makes the seed from its values](#lab-0103))
- <a id="lab-0017"></a>**LAB-0017** The chart passes each brand the brand ID of its Register record. ([Judgement: the chart has the Register record of each preset brand](#lab-0102))
- <a id="lab-0018"></a>**LAB-0018** The chart derives the base URIs, logo URIs and JWKS endpoint in a brand's Register record from the same host names and ports that it passes to that brand's data holder. ([CDS: Register API schemas][cds-register-schemas]; [Judgement: the chart has the Register record of each preset brand](#lab-0102))
  - the public listener: the public, product and infosec base URIs, the logo URIs and the JWKS endpoint
  - the mTLS listener: the resource base URI
- <a id="lab-0019"></a>**LAB-0019** The values can add participant records, in the Register's load file format, for example the conformance suite's data recipients. ([Register: the load file uses the CDS field names](../../services/register/design/deployment.md#reg-0905); [Judgement: the chart makes the seed from its values](#lab-0103))
- <a id="lab-0136"></a>**LAB-0136** The chart contains the Register record of each preset data recipient brand: its legal entity, brand and software product, with the identifiers, names, scopes and statuses of the lab seed. It derives each software product's URIs from the host names of that brand's web app listener and public listener. ([the record of the data recipient in the lab](../../services/datarecipient/design/deployment.md#dr-0630); [Judgement: the chart has the Register record of each preset brand](#lab-0102))
- <a id="lab-0020"></a>**LAB-0020** When an additional participant record has the identifier of a preset brand or its legal entity, the chart does not render and the error names the identifier. ([Judgement: the chart has the Register record of each preset brand](#lab-0102))
- <a id="lab-0139"></a>**LAB-0139** The values define the release's data recipient brands as a map, `recipientBrands`, next to the data holders' `brands`. Each key is the name of a preset data recipient brand: `sorrel` or `basalt`. A data recipient brand's values contain only its deployment settings, for example the host name of its web app listener, its database and its mail settings. ([the preset brands of the data recipient](../../services/datarecipient/design/brand.md#dr-0121); [the deployment of the preset brands](../../services/datarecipient/design/deployment.md#dr-0615); [Judgement: the brands as a map keyed by preset name](#lab-0101))
- <a id="lab-0140"></a>**LAB-0140** When a key of `recipientBrands` is not the name of a preset brand of the data recipient, the chart does not render and the error lists the names. ([Judgement: the brands as a map keyed by preset name](#lab-0101))
- <a id="lab-0021"></a>**LAB-0021** The values can set a maximum CRL age for the data holders, which the chart passes to each brand. Without a value, each brand uses the [default maximum CRL age](../../pkg/cds/DESIGN.md#cdsl-0053). ([data holder: the maximum CRL age](../../services/dataholder/design/api-standards.md#dh-0467); [Judgement: the maximum CRL age in the cluster job](#lab-0108))

## Seed data

- <a id="lab-0128"></a>**LAB-0128** A brand's values can list that brand's customers. Each item uses the format of [a customer of the customer load file](../../services/dataholder/design/operator-interface.md#dh-2651). ([Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="lab-0129"></a>**LAB-0129** After each install and each upgrade, a Job of the chart runs [the `cdrlab` participant add](../../cli/cdrlab/design/onboarding.md#cli-0179) with the release's participant seed file. ([Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040])
- <a id="lab-0130"></a>**LAB-0130** After each install and each upgrade, a Job of the chart runs [the `cdrlab` customer add](../../cli/cdrlab/design/onboarding.md#cli-0180) for each brand that has customers in the values, with a file of that brand's customers. ([Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040]; [Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="lab-0131"></a>**LAB-0131** Each seed Job retries until its service is ready and fails after 10 minutes. ([Kubernetes: Jobs][k8s-job]; [Judgement: each brand is ready within 10 minutes of an install](#lab-0106))
- <a id="lab-0132"></a>**LAB-0132** The chart README says that an upgrade adds only the values' new participants and customers. Changing or removing a seed record needs a fresh deployment. ([Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040])
- <a id="lab-0133"></a>**LAB-0133** Security: a seed Job's ServiceAccount has no permission, and its pod mounts no ServiceAccount token. ([Kubernetes: RBAC][k8s-rbac]; [Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040])

## Host names and base URIs

- <a id="lab-0030"></a>**LAB-0030** Each TLS listener in the release has an external host name and a port. ([Judgement: separate host names on port 443 (ADR 0034)][adr-0034])
  - the Register's public listener and mTLS listener
  - each brand's public listener and mTLS listener
  - a brand's online bank site listener, when the site is on
  - each data recipient brand's web app listener
- <a id="lab-0031"></a>**LAB-0031** When the values set no host name for a listener, the host name is its Service name and the port is the listener's port. For example, `https://wattle-bank:8083` for the `wattle-bank` mTLS listener. ([Judgement: the Service name as the default host name](#lab-0104))
- <a id="lab-0032"></a>**LAB-0032** When the values set a host name for a listener but no port, the port is 443 and the base URI has no port. For example, `https://mtls.wattle.lab.example`. ([RFC 9110, section 4.2.2][rfc9110-https]; [Judgement: separate host names on port 443 (ADR 0034)][adr-0034])
- <a id="lab-0033"></a>**LAB-0033** Each service's public base URI and secure base URI are `https://`, the listener's host name and, when it is not 443, the port. ([Judgement: separate host names on port 443 (ADR 0034)][adr-0034])
- <a id="lab-0034"></a>**LAB-0034** Each brand calls the Register at the Service name and port of the Register's public listener. For example, `https://register:8081`. ([Judgement: in-cluster callers use the Service names (ADR 0034)][adr-0034])
- <a id="lab-0035"></a>**LAB-0035** Each internal listener's Host allowlist contains the listener's Service name and port, plus the hosts that the values set. For example, `register:8080`. ([Judgement: a Host allowlist with no default](../../pkg/platform/operatorhttp/DESIGN.md#opi-0009); [Judgement: in-cluster callers use the Service names (ADR 0034)][adr-0034])
- <a id="lab-0036"></a>**LAB-0036** The CRL URL in each CDR certificate is `http://`, the external host name of the Register's public listener, and the path `/crl/cdr-intermediate.crl`. Without an external host name, the URL is `http://register:8080/crl/cdr-intermediate.crl`. ([CA library: the CRL distribution point](../../pkg/ca/DESIGN.md#ca-0034); [Judgement: one CRL URL for the cluster and the clients outside it](#lab-0105))
- <a id="lab-0037"></a>**LAB-0037** The chart README says that each pod must be able to reach the CRL URL and each base URI that has an external host name. ([Judgement: one CRL URL for the cluster and the clients outside it](#lab-0105))

## Public TLS certificates

- <a id="lab-0040"></a>**LAB-0040** When the values give a cert-manager issuer, the chart creates one cert-manager Certificate for each public listener in the release. ([cert-manager: Certificate][cert-manager-certificate]; [Judgement: one umbrella chart (ADR 0033)][adr-0033])
- <a id="lab-0137"></a>**LAB-0137** When the values give a cert-manager issuer, the chart also creates one cert-manager Certificate for each data recipient brand's web app listener and public listener. Its DNS names are the two listeners' external host names and Service name. ([the certificate of the data recipient](../../services/datarecipient/design/deployment.md#dr-0605); [Judgement: one umbrella chart (ADR 0033)][adr-0033])
- <a id="lab-0041"></a>**LAB-0041** A public listener's certificate has the listener's external host name and Service name as DNS names. A brand's certificate also has the host name of its online bank site, when the site is on. ([Judgement: in-cluster callers use the Service names (ADR 0034)][adr-0034])
- <a id="lab-0042"></a>**LAB-0042** When the values give no cert-manager issuer, the chart uses an existing `kubernetes.io/tls` Secret for each public listener, named as the chart README specifies. ([Judgement: one umbrella chart (ADR 0033)][adr-0033])
- <a id="lab-0043"></a>**LAB-0043** The values can name an existing Secret with a public root in the key `ca.crt`. The Register, each brand and each data recipient brand then trust that root instead of the system roots. ([data holder chart][dataholder-chart]; [Judgement: one umbrella chart (ADR 0033)][adr-0033])
- <a id="lab-0044"></a>**LAB-0044** cert-manager issues no CDR certificate. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])

## Mock CDR CA

- <a id="lab-0050"></a>**LAB-0050** After each install and each upgrade, a Job of the chart runs [the `cdrlab` CA set-up](../../cli/cdrlab/design/certificates.md#cli-0010). ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0051"></a>**LAB-0051** The CA Secrets have the names that the chart README specifies. A deployment that creates them before the install supplies its own mock CDR CA. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0052"></a>**LAB-0052** The Register starts only after the CA Secrets exist. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0053"></a>**LAB-0053** The CA Secrets and certificate Secrets survive an uninstall. After an install with the same values and databases, the Register has the same CA. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0054"></a>**LAB-0054** The chart README lists the steps of a fresh deployment: uninstall, delete the Secrets that the Jobs created, create new databases and install. ([production gaps][production-gaps]; [Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])

## CDR certificates

- <a id="lab-0060"></a>**LAB-0060** The Register issues the CDR server certificate for its own mTLS listener, with that listener's external host name and Service name as DNS names. ([Register: the certificate of its own mTLS listener](../../services/register/design/certificate-management.md#reg-1515); [Judgement: in-cluster callers use the Service names (ADR 0034)][adr-0034])
- <a id="lab-0061"></a>**LAB-0061** After each install and each upgrade, a Job of the chart runs [the `cdrlab` certificate command](../../cli/cdrlab/design/certificates.md#cli-0030) for each brand's mTLS listener. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0062"></a>**LAB-0062** A CronJob of the chart runs the same command for each brand once a day. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0138"></a>**LAB-0138** After each install and each upgrade, a Job of the chart obtains each data recipient brand's software product client certificate from the Register issue path, and a CronJob renews them daily. Each data recipient brand starts only after its Secret exists. ([the client certificate of the data recipient](../../services/datarecipient/design/participation.md#dr-0712); [Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0063"></a>**LAB-0063** A brand's CDR server certificate has the legal entity name from its Register record as O, the external host name of its mTLS listener as CN, and that host name and the brand's Service name as DNS names. ([data holder: the subject of the CDR server certificate](../../services/dataholder/design/deployment.md#dh-1307); [Register: the O of a server CSR](../../services/register/design/certificate-management.md#reg-0623))
- <a id="lab-0064"></a>**LAB-0064** A brand's certificate Job retries until the Register is ready and fails after 10 minutes. ([Kubernetes: Jobs][k8s-job]; [Judgement: each brand is ready within 10 minutes of an install](#lab-0106))
- <a id="lab-0065"></a>**LAB-0065** A brand starts only after its CDR server certificate Secret exists. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0066"></a>**LAB-0066** Each service in the release mounts each certificate Secret as a directory, without a `subPath`, so that it receives a renewed Secret. ([Kubernetes: Secrets as files][k8s-secret-files]; [the reload of a certificate file](../../pkg/cds/DESIGN.md#cdsl-0089))

## Exposure

- <a id="lab-0070"></a>**LAB-0070** The routes are off by default. Without routes, the chart creates only ClusterIP Services. ([Judgement: optional TLSRoutes in passthrough mode (ADR 0034)][adr-0034])
- <a id="lab-0071"></a>**LAB-0071** When the routes are on, the chart creates one TLSRoute for each TLS listener in the release, with the listener's external host name, for a Gateway listener in `Passthrough` mode. ([Gateway API: TLSRoute][gateway-tlsroute]; [Judgement: optional TLSRoutes in passthrough mode (ADR 0034)][adr-0034])
- <a id="lab-0072"></a>**LAB-0072** When the routes are on, each listener in [the host name group](#lab-0030) must have an external host name. Otherwise the chart does not render and the error names the listener. ([Judgement: separate host names on port 443 (ADR 0034)][adr-0034])
- <a id="lab-0073"></a>**LAB-0073** When the routes are on, the chart creates one HTTPRoute for the exact path `/crl/cdr-intermediate.crl` on the external host name of the Register's public listener, and routes it to the Register's internal listener. ([Gateway API: HTTPRoute][gateway-httproute]; [Judgement: the CRL on the internal listener, with no authentication](../../services/register/design/certificate-revocation.md#reg-0751))
- <a id="lab-0074"></a>**LAB-0074** Each route refers to the parent Gateways that the values name. The chart creates no Gateway and no Ingress. ([Judgement: optional TLSRoutes in passthrough mode (ADR 0034)][adr-0034])
- <a id="lab-0075"></a>**LAB-0075** Security: for an internal listener, the chart creates no route and no Service of a type other than ClusterIP, except the HTTPRoute for the CRL path. ([Judgement: operator access through port-forward (ADR 0034)][adr-0034])
- <a id="lab-0076"></a>**LAB-0076** The chart README gives an example of a Gateway listener on port 443 that routes the TLSRoutes by SNI, and an example with one port for each listener. ([Judgement: separate host names on port 443 (ADR 0034)][adr-0034])

## Operator access

- <a id="lab-0080"></a>**LAB-0080** The chart README describes `kubectl port-forward` as the way to reach each service's operator interface and console. It includes the RBAC rule that permits a port-forward in the namespace and the Host allowlist value that a port-forward needs. ([Kubernetes: RBAC][k8s-rbac]; [Judgement: operator access through port-forward (ADR 0034)][adr-0034])
- <a id="lab-0081"></a>**LAB-0081** The chart README describes oauth2-proxy as an option for a browser URL to the console only, and says that the operator interface stays on port-forward. ([oauth2-proxy: configuration][oauth2-proxy-config]; [Judgement: operator access through port-forward (ADR 0034)][adr-0034])

## Images

- <a id="lab-0085"></a>**LAB-0085** When the values set no image tag, a release's chart deploys each image with the release's tag `vX.Y.Z`. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
  - the Register image
  - the data holder image
  - the data recipient image
  - the `cdrlab` image
- <a id="lab-0086"></a>**LAB-0086** When the values set no image tag, a chart from `main` deploys each image at its [image commit](../../docs/spec/glossary.md#image-commit) for the chart's commit. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="lab-0087"></a>**LAB-0087** An image tag value for an image overrides the default. ([Helm: charts][helm-charts])

## Publication

- <a id="lab-0090"></a>**LAB-0090** When the umbrella chart or a service's chart changes, CI publishes the umbrella chart from `main` as `oci://ghcr.io/lukemundy/cdr-lab/charts/cdr-lab`. The version is `0.0.0-g<short commit>`. ([Judgement: commit ID tags and versions, as for the other published artifacts](../../services/dataholder/design/deployment.md#dh-1370))
- <a id="lab-0091"></a>**LAB-0091** CI publishes the umbrella chart from `main` only when, for each image of [the default image tags](#lab-0085), no commit after the image commit changes an input of the image. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="lab-0092"></a>**LAB-0092** CI publishes a commit's umbrella chart only after that commit's cluster job passes. ([Judgement: the umbrella chart publishes after the cluster job passes](#lab-0107))
- <a id="lab-0093"></a>**LAB-0093** A [release](../../tools/release/DESIGN.md#rls-0009)'s umbrella chart has the release's version. ([Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])

## CI

- <a id="lab-0110"></a>**LAB-0110** A CI job installs the chart in a kind cluster on a standard hosted runner and runs the conformance suite against it. ([Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="lab-0111"></a>**LAB-0111** The cluster job runs when an image input changes, when a chart changes or when the conformance suite changes. ([Judgement: the image job runs when any image input changes](../../services/dataholder/design/deployment.md#dh-1372); [Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="lab-0112"></a>**LAB-0112** The cluster job uses the images that its commit's lab jobs tested and builds no service image. ([Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="lab-0113"></a>**LAB-0113** Before the install, the cluster job installs cert-manager with a CA issuer, a PostgreSQL with the lab's set-up SQL files, and the mail sink. ([Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="lab-0114"></a>**LAB-0114** The cluster job's release runs only the default preset brand of the data holder and of the data recipient, with no route and no external host name. ([Judgement: one preset brand by default](../../services/dataholder/design/deployment.md#dh-1360))
- <a id="lab-0115"></a>**LAB-0115** Before the suite starts, the cluster job obtains each of the suite's CDR client certificate fixtures from the Register issue path. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0116"></a>**LAB-0116** The cluster job fails when the suite fails. ([Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="lab-0118"></a>**LAB-0118** `mise run lint:chart` renders the chart with each optional part on, including the routes, and checks the result against the Kubernetes and Gateway API schemas. ([Judgement: a kind cluster in CI (ADR 0036)][adr-0036])
- <a id="lab-0119"></a>**LAB-0119** The cluster job's release has one seed customer for the default brand. Before the suite, the cluster job makes a fresh deployment with the same values and new databases, and fails when the participants or customers differ from those of the first install. It then upgrades the release with one more customer, and fails when the upgrade adds a participant or any customer other than that one. ([the same participants and customers after a new install](#lab-0134); [only the new records after an upgrade](#lab-0135); [Judgement: a kind cluster in CI (ADR 0036)][adr-0036])

## Non-functional requirements

- <a id="lab-0120"></a>**LAB-0120** Availability: each CDR certificate in the release is replaced at least 30 days before it expires, with no manual step. ([CA library: the validity of a CDR certificate](../../pkg/ca/DESIGN.md#ca-0026); [Judgement: a renewal window of 30 days](../../cli/cdrlab/design/certificates.md#cli-0101))
- <a id="lab-0121"></a>**LAB-0121** Availability: each service uses a renewed certificate within 5 minutes after its Secret changes, without a restart. ([Kubernetes: Secrets as files][k8s-secret-files]; [the reload of a certificate file](../../pkg/cds/DESIGN.md#cdsl-0089))
- <a id="lab-0122"></a>**LAB-0122** Availability: after an install, each brand and each data recipient brand passes its readiness probe within 10 minutes with no manual step, when the databases, users and Secrets named in the values exist. ([Judgement: each brand is ready within 10 minutes of an install](#lab-0106))
- <a id="lab-0123"></a>**LAB-0123** Security: no pod other than the Register pod mounts a Secret with the intermediate key. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032]; [Judgement: the Register is the CDR intermediate CA (ADR 0022)][adr-0022])
- <a id="lab-0124"></a>**LAB-0124** Security: no Secret in the release holds the mock CDR root key. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0125"></a>**LAB-0125** Security: the ServiceAccount of each Job and CronJob that writes a Secret can get, update, patch and delete only the Secrets that it writes, by name, and can create Secrets in the namespace. It has no other permission. ([Kubernetes: RBAC][k8s-rbac]; [Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0126"></a>**LAB-0126** Integrity: an upgrade to a new chart version completes with no manual step, even when a Job's image changes. ([Kubernetes: Jobs][k8s-job]; [Judgement: one umbrella chart (ADR 0033)][adr-0033])
- <a id="lab-0127"></a>**LAB-0127** Integrity: each Job and CronJob in the chart produces the same result when it runs again with the same inputs. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="lab-0134"></a>**LAB-0134** Integrity: a new install with the same values and new databases produces the same participants, with the same identifiers, fields and statuses, and [the same customers](../../services/dataholder/design/operator-interface.md#dh-2668) for each brand. ([Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040]; [Judgement: seed customers under their brand (ADR 0041)][adr-0041])
- <a id="lab-0135"></a>**LAB-0135** Integrity: after an upgrade that adds a participant or a customer to the values, the release contains it within 10 minutes. The upgrade changes no existing participant or customer. ([Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040]; [Judgement: each brand is ready within 10 minutes of an install](#lab-0106))

## Judgements

### <a id="lab-0100"></a>LAB-0100 The compose service names as Service names

- Kind: choice
- Basis: Step 3.3. The lab's compose services, seed files and certificates use the names `register` and `wattle-bank` ([conformance: the suite runs on the network of the deployment](../../conformance/DESIGN.md#conf-0037)).
- Reason: The conformance suite and the seed then work in a cluster without renaming. A fixed name permits one release in a namespace, and [all parts are in one namespace (ADR 0033)][adr-0033].

### <a id="lab-0101"></a>LAB-0101 The brands as a map keyed by preset name

- Kind: choice
- Basis: Step 3.2. Helm merges maps from two values files, but a list in a later values file replaces the whole list ([Helm: values files][helm-values]).
- Reason: A lab user can then add a brand or change one brand setting in a second values file. A key is also the brand's Service name.

### <a id="lab-0102"></a>LAB-0102 The chart has the Register record of each preset brand

- Kind: choice
- Basis: Step 3.3. A data holder release whose brand ID or base URIs disagree with its Register record becomes ready, but data recipients cannot find it ([Judgement: example values for each preset brand](../../services/dataholder/design/deployment.md#dh-1382)).
- Reason: When the values have no field of the record, no value can disagree with it. The base URIs come from the host names, which the chart passes to both the record and the data holder.

### <a id="lab-0103"></a>LAB-0103 The chart makes the seed from its values

- Kind: choice
- Basis: Step 3.3. The Register chart loads a seed only from a ConfigMap that it does not create ([Register: the chart does not make the ConfigMap](../../services/register/design/deployment.md#reg-0912)).
- Reason: The umbrella chart has the Register records and the values, so it can generate the file. A seed file from outside the chart can disagree with the release's brands. The conformance suite needs data recipients and data holders that no brand runs, so the values can add them.

### <a id="lab-0104"></a>LAB-0104 The Service name as the default host name

- Kind: choice
- Basis: Step 3.3. A release without routes has no external host names. The [lab seed](../../services/register/seed/example.json) uses `https://wattle-bank:8081` and `https://wattle-bank:8083`.
- Reason: A release in CI, or one for in-cluster callers only, then needs no host name values, and the base URIs match the lab seed.

### <a id="lab-0105"></a>LAB-0105 One CRL URL for the cluster and the clients outside it

- Kind: choice
- Basis: Step 3.2. A certificate carries the CRL URL that each relying party uses ([RFC 5280, section 4.2.1.13][rfc5280-crldp]). The pods and the clients outside the cluster are both relying parties.
- Reason: The external host name works for both when the pods can reach the Gateway. The Register's public host name needs no new host name, because the CRL route is on a different Gateway listener.

### <a id="lab-0106"></a>LAB-0106 Each brand is ready within 10 minutes of an install

- Kind: choice
- Basis: Step 3.3. No source defines how long a lab install takes. A brand waits for the CA Job, the Register, its migrations and its certificate Job.
- Reason: 10 minutes covers an image pull and the Jobs' retries on a CI runner. A longer wait is a defect that a lab user must see as a failed Job.

### <a id="lab-0107"></a>LAB-0107 The umbrella chart publishes after the cluster job passes

- Kind: choice
- Basis: Step 3.3. A service's chart publishes after only its own tests pass ([Judgement: the chart publishes after only its own tests pass](../../services/dataholder/design/deployment.md#dh-1373)).
- Reason: The cluster job is the only test that installs the umbrella chart, and a chart that its own test did not install must not publish.

### <a id="lab-0108"></a>LAB-0108 The maximum CRL age in the cluster job

- Kind: choice
- Basis: Step 3.3. The conformance suite revokes a client certificate and then expects each data holder to refuse it without waiting ([conformance: no long waits](../../conformance/DESIGN.md#conf-0025)). With the default maximum age, a data holder can keep using a CRL from before the revocation for 1 minute.
- Reason: The cluster job therefore sets `0s`, as compose does. The value is optional, as in the [data holder chart](../dataholder/README.md), so a lab user gets the data holder's default.

## Withdrawn

None.

[adr-0020]: ../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md
[adr-0022]: ../../docs/adr/0022-run-the-mock-cdr-intermediate-ca-in-the-register.md
[adr-0027]: ../../docs/adr/0027-release-all-artifacts-with-one-version-from-a-manual-workflow-on-main.md
[adr-0029]: ../../docs/adr/0029-promote-the-tested-image-of-each-service-to-a-release-with-no-rebuild.md
[adr-0032]: ../../docs/adr/0032-issue-each-cdr-certificate-of-a-deployment-through-the-register-and-renew-it-with-no-manual-step.md
[adr-0033]: ../../docs/adr/0033-deploy-the-lab-to-a-cluster-with-one-umbrella-chart-that-derives-each-brand-from-its-register-record.md
[adr-0034]: ../../docs/adr/0034-expose-the-tls-listeners-of-a-cluster-deployment-with-optional-gateway-api-tlsroutes-in-passthrough-mode.md
[adr-0036]: ../../docs/adr/0036-test-the-umbrella-chart-in-a-kind-cluster-in-ci-with-the-conformance-suite-as-a-job-in-the-cluster.md
[adr-0040]: ../../docs/adr/0040-add-participants-and-customers-with-add-only-loads-of-the-operator-interfaces-from-cdrlab-and-from-the-umbrella-values.md
[adr-0041]: ../../docs/adr/0041-give-the-seed-customers-of-a-brand-under-that-brand-with-accounts-that-name-a-product-of-the-brand-and-transaction-times-relative-to-the-load.md
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[cert-manager-certificate]: https://cert-manager.io/docs/usage/certificate/
[dataholder-chart]: ../dataholder/README.md
[gateway-httproute]: https://gateway-api.sigs.k8s.io/api-types/httproute/
[gateway-tlsroute]: https://gateway-api.sigs.k8s.io/reference/api-types/tlsroute/
[helm-charts]: https://helm.sh/docs/topics/charts/
[helm-values]: https://helm.sh/docs/chart_template_guide/values_files/
[k8s-job]: https://kubernetes.io/docs/concepts/workloads/controllers/job/
[k8s-rbac]: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
[k8s-secret-files]: https://kubernetes.io/docs/concepts/configuration/secret/#using-secrets-as-files-from-a-pod
[oauth2-proxy-config]: https://oauth2-proxy.github.io/oauth2-proxy/configuration/overview
[production-gaps]: ../../docs/production-gaps.md
[rfc5280-crldp]: https://www.rfc-editor.org/rfc/rfc5280#section-4.2.1.13
[rfc9110-https]: https://www.rfc-editor.org/rfc/rfc9110#section-4.2.2
