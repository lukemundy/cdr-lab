# Mock data recipient: Deployment

This area gives the preset brands in the lab, their ports, their databases and their mail, their Register records, the image and the chart, the deployment from the umbrella chart, and CI.

## Lab deployment

- <a id="dr-0600"></a>**DR-0600** The lab runs the default preset brand `sorrel` with no profile. ([the default preset brand](brand.md#dr-0121))
- <a id="dr-0609"></a>**DR-0609** With the compose profile `all-recipients`, the lab also runs the preset brand `basalt`, from the same data recipient image. ([the preset brand `basalt`](brand.md#dr-0128); [Judgement: the name `all-recipients` for the profile](#dr-0653))
- <a id="dr-0619"></a>**DR-0619** `mise run up --all-recipients` and `cdrlab up --all-recipients` turn on the profile `all-recipients`. A lab user can also give `--all-banks`. ([the input for the data recipient profile](../../../cli/cdrlab/design/compose-lab.md#cli-0195); [Judgement: the name `all-recipients` for the profile](#dr-0653))
- <a id="dr-0601"></a>**DR-0601** In the lab, the compose service, the host name, the database and the certificate directory of the instance have the name of its preset brand. For example, the compose service of `sorrel` is `sorrel`. ([the names of the instances of the data holder](../../dataholder/design/brand.md#dh-0360))
- <a id="dr-0602"></a>**DR-0602** On the host, the ports of an instance are in a block, and each listener has the same last digit as in each other service. ([Judgement: a web app listener on a data recipient (ADR 0025)][adr-0025])

  | Instance | Internal listener | Public listener | Web app listener |
  |---|---|---|---|
  | `sorrel` | 8580 | 8581 | 8585 |
  | `basalt` | 8680 | 8681 | 8685 |

- <a id="dr-0637"></a>**DR-0637** In the container, each listener has the port that the Register gives to the listener with the same last digit: 8080 for the internal listener, 8081 for the public listener and 8085 for the web app listener. For example, the JWKS URI on the lab network is `https://sorrel:8081/jwks`, and the host reaches the JWKS at `https://localhost:8581/jwks`. ([the ports of the Register](../../register/design/deployment.md#reg-1500); [Judgement: a web app listener on a data recipient (ADR 0025)][adr-0025])
- <a id="dr-0603"></a>**DR-0603** Each port binds to `127.0.0.1` only. ([the lab ports](../../dataholder/design/deployment.md#dh-1310))
- <a id="dr-0604"></a>**DR-0604** Each instance has its own database, an owner user that runs the migrations, and a service user that can connect only to that database. The migrations create the application role. The lab makes the database and the users of each preset brand, also when its profile is off. ([ADR 0002][adr-0002]; [ADR 0020][adr-0020])
- <a id="dr-0605"></a>**DR-0605** Each instance has its own TLS certificate from the mock public CA for the web app listener and the public listener. Its SAN has `localhost` and the host name of the instance. ([PKI specification](../../../pki/DESIGN.md); [the certificate of the public listener](participation.md#dr-0706))
- <a id="dr-0606"></a>**DR-0606** Each instance sends its emails to the mail sink of the lab, from the address `no-reply@` and the name of its preset brand, on the domain `.test`. For example, `no-reply@sorrel.test` and `no-reply@basalt.test`. ([the mail settings](email.md#dr-0500); [`.test` for an invented domain](brand.md#dr-0125))
- <a id="dr-1209"></a>**DR-1209** The contact address of each instance in the lab is `cdr@` and the name of its preset brand, on the domain `.test`. For example, `cdr@sorrel.test` and `cdr@basalt.test`. ([the contact address](web-app.md#dr-1206); [`.test` for an invented domain](brand.md#dr-0125))
- <a id="dr-0607"></a>**DR-0607** The `WEB_APP_BASE_URI` of each instance in the lab is `https://localhost` and the host port of its web app listener. For example, `https://localhost:8585` for `sorrel`. Thus the links of an email open in a browser on the host. ([the base URI of the web app](web-app.md#dr-0207))
- <a id="dr-0608"></a>**DR-0608** `mise run up` builds and starts each instance that it runs, and waits until it is healthy. `mise run reset` deletes the data of each instance. ([the health probes](non-functional-requirements.md#dr-0014))

## Participant in the lab

- <a id="dr-0630"></a>**DR-0630** The Register seed of the lab has a record of each preset brand, also when its profile is off. A record has a legal entity, one brand with the brand ID of the instance, and one software product. Each has the status `ACTIVE`. ([CDS: Register API schemas][cds-register-schemas]; [the Register records of the data holder](../../dataholder/design/deployment.md#dh-1313); [Judgement: a legal entity for each preset brand](#dr-0654))
- <a id="dr-0631"></a>**DR-0631** The legal entity of `sorrel` has the name "Sorrel Pty Ltd", and the legal entity of `basalt` has the name "Basalt Pty Ltd". Each has its own invented accreditation number and the accreditation level `UNRESTRICTED`. ([the accreditation of a data recipient](../../register/design/participants.md#reg-0211); [names with no "Mock"](brand.md#dr-0124))
- <a id="dr-0632"></a>**DR-0632** The software product of each preset brand in the lab has these URIs. ([CDS: SSA Definition][cds-ssa-definition]; [Judgement: the redirect URI on the web app, and the JWKS on the public listener](participation.md#dr-0750); [Judgement: a sector identifier URI for each brand on its public listener](participation.md#dr-0756); [Judgement: the CDR policy as the policy and the terms of the software product](#dr-0652))

  | Field | `sorrel` | `basalt` |
  |---|---|---|
  | `redirectUris` | `https://localhost:8585/connect/callback` | `https://localhost:8685/connect/callback` |
  | `jwksUri` | `https://sorrel:8081/jwks` | `https://basalt:8081/jwks` |
  | `sectorIdentifierUri` | `https://sorrel:8081/sector-identifier.json` | `https://basalt:8081/sector-identifier.json` |
  | `recipientBaseUri` | `https://sorrel:8081` | `https://basalt:8081` |
  | `revocationUri` | `https://sorrel:8081/arrangements/revoke` | `https://basalt:8081/arrangements/revoke` |
  | `clientUri` | `https://localhost:8585` | `https://localhost:8685` |
  | `policyUri` and `tosUri` | the URI of the CDR policy page of the web app | the URI of the CDR policy page of the web app |
  | `logoUri` of the legal entity, the brand and the software product | the URI of the logo that the web app serves | the URI of the logo that the web app serves |

- <a id="dr-0633"></a>**DR-0633** The scopes of the software product of each preset brand are `openid`, `profile`, `bank:accounts.basic:read`, `bank:transactions:read` and `cdr:registration`. ([the scopes that the Register requires](../../register/design/participants.md#reg-1496); [Judgement: the account cluster is required and the transaction cluster is optional](consent.md#dr-0851))
- <a id="dr-0634"></a>**DR-0634** `cdrlab up` gets a client certificate for the software product of each preset brand from the Register before the instances start. The certificate list of the lab has an entry for each preset brand. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032]; [Judgement: CDR certificates issued from the host (ADR 0038)][adr-0038])
- <a id="dr-0635"></a>**DR-0635** In the lab, `REGISTER_CACHE_INTERVAL` is 1 minute, so that a bank that a lab user adds shows in the web app within 1 minute. ([Judgement: a cache interval of the Register in the configuration](participation.md#dr-0753))
- <a id="dr-0636"></a>**DR-0636** The instance calls the Register and each bank at their compose service names, on the lab network. ([the names of the instances of the data holder](../../dataholder/design/brand.md#dh-0360))

## Image and chart

- <a id="dr-0610"></a>**DR-0610** CI publishes the data recipient image from `main` to `ghcr.io/lukemundy/cdr-lab/datarecipient`, with the gate, the tags and the inputs of the data holder image. ([the publication of the data holder image](../../dataholder/design/deployment.md#dh-1325); [the gate](../../dataholder/design/deployment.md#dh-1326); [the inputs](../../dataholder/design/deployment.md#dh-1328))
- <a id="dr-0611"></a>**DR-0611** The image is built for `linux/amd64` and `linux/arm64`. ([ADR 0030][adr-0030])
- <a id="dr-0612"></a>**DR-0612** CI publishes the chart of the data recipient from `main` as `oci://ghcr.io/lukemundy/cdr-lab/charts/datarecipient`, with the rules of the chart of the data holder. ([the publication of the data holder chart](../../dataholder/design/deployment.md#dh-1331); [the gate of the chart](../../dataholder/design/deployment.md#dh-1332))
- <a id="dr-0613"></a>**DR-0613** One image and one chart serve all brands. Brands differ only in the values of the chart and in the brand directory. ([one artifact for all brands of the data holder](../../dataholder/design/deployment.md#dh-1340))
- <a id="dr-0614"></a>**DR-0614** The chart runs one pod, and it stops the pod before it starts a new pod. ([Judgement: sessions in the memory of the process](sign-in.md#dr-0453))
- <a id="dr-0625"></a>**DR-0625** The Service of each data recipient brand in a cluster deployment also sends requests to a pod that is not ready. ([Kubernetes: Service][k8s-service]; [Judgement: a Service that reaches a pod that is not ready](#dr-0656))
- <a id="dr-0615"></a>**DR-0615** The umbrella chart deploys each preset brand of the data recipient that its values give. Its example values give `sorrel` and `basalt`. ([Judgement: one umbrella chart for the lab (ADR 0033)][adr-0033])
- <a id="dr-0616"></a>**DR-0616** In a cluster deployment, the values of the chart give the mail server, the public TLS certificates, the client certificate, the CDR CA bundle, the base URI of the web app, the contact address, the software product ID, the base URIs of the Register and the cache interval of the Register. The chart has no default for them. ([Judgement: settings with no lab default](#dr-0650))
- <a id="dr-0617"></a>**DR-0617** The umbrella chart has the Register record of each preset brand of the data recipient that it deploys. It makes the URIs from the host names of the web app listener and of the public listener. ([the Register record of the data recipient in the umbrella chart](../../../charts/cdr-lab/DESIGN.md#lab-0136))
- <a id="dr-0618"></a>**DR-0618** In a cluster deployment, each TLS listener of the data recipient has one external host name, which the browser and the pods both reach. ([the pods reach each external host name](../../../charts/cdr-lab/DESIGN.md#lab-0037); [Judgement: separate host names on port 443 (ADR 0034)][adr-0034])

## CI

- <a id="dr-0620"></a>**DR-0620** CI runs the browser tests of the web app against the image of the commit in the lab deployment. The tests read the emails from the mail sink. ([Judgement: browser tests that read the mail sink](#dr-0651))
- <a id="dr-0622"></a>**DR-0622** The CI job of the data recipient image also starts `basalt`. It runs a browser test of the brand on `basalt`: the brand name, the logo, the colours, and the [automated accessibility checks](../../../web/packages/ui/design/accessibility.md#ui-0114) of each page that the test opens. The other browser tests run on `sorrel` only. ([Judgement: a short brand test on the second brand](#dr-0655))
- <a id="dr-0623"></a>**DR-0623** The CI job of the data recipient image also starts `redgum-bank`. A browser test connects `wattle-bank` and `redgum-bank`. ([Judgement: a short brand test on the second brand](#dr-0655); [the other preset banks in CI](../../dataholder/design/deployment.md#dh-1319))
- <a id="dr-1210"></a>**DR-1210** A browser test connects `wattle-bank` and stops the sharing on the consumer dashboard. It then checks the withdrawn consent on the dashboard, the home page with no connection, and the ended arrangement on the dashboard of the online bank site. ([the withdrawal on the dashboard](consumer-dashboard.md#dr-1182); [the revocation at the bank](consent.md#dr-1198); [the dashboard of the data holder](../../dataholder/design/consumer-dashboard.md#dh-1904))
- <a id="dr-1260"></a>**DR-1260** A browser test connects `wattle-bank` and withdraws the authorisation on the dashboard of the online bank site. It then checks the consent "Ended by the bank" on the dashboard, and the accounts on the home page. It deletes the data, and checks the withdrawn consent and the home page with no connection. ([the end of the collection by the bank](consent.md#dr-1243); [the withdrawal on the dashboard of the data holder](../../dataholder/design/end-of-an-arrangement.md#dh-0912); [a withdrawal after the end of the collection](consent.md#dr-1247))
- <a id="dr-1302"></a>**DR-1302** A browser test connects `wattle-bank` and checks the CDR receipt of the consent in the mail sink. It then stops the sharing on the consumer dashboard, and checks the CDR receipt of the withdrawal. ([the receipt of a consent](notifications.md#dr-1261); [the receipt of a withdrawal](notifications.md#dr-1263); [Judgement: browser tests that read the mail sink](#dr-0651))
- <a id="dr-1340"></a>**DR-1340** A browser test connects `wattle-bank`, withdraws the authorisation on the online bank site, and deletes the data on the consumer dashboard. It then downloads the copy of the records. It checks each record of the consent with its two times, the records with no content, and no collected data. It also checks the same records on the printable page. ([the records of a consent](copy-of-the-records.md#dr-1316); [the times of a record](copy-of-the-records.md#dr-1317); [the copy after the deletion](copy-of-the-records.md#dr-1338); [the printable page](copy-of-the-records.md#dr-1311))
- <a id="dr-1211"></a>**DR-1211** The browser test of the brand on `basalt` also opens the consumer dashboard with one current consent, and the withdrawal dialog. ([Judgement: a short brand test on the second brand](#dr-0655); [the automated checks](../../../web/packages/ui/design/accessibility.md#ui-0114))
- <a id="dr-0624"></a>**DR-0624** The cluster job of CI runs the default preset brand of the data recipient only. ([the release of the cluster job](../../../charts/cdr-lab/DESIGN.md#lab-0114))
- <a id="dr-0621"></a>**DR-0621** The browser tests make their own members, with an email address that is unique to the test run. ([Judgement: browser tests that read the mail sink](#dr-0651))

## Judgements

### <a id="dr-0650"></a>DR-0650 Settings with no lab default

- Kind: choice
- Basis: Step 3.3. A setting with a lab value as its default works in the lab and fails in a different deployment with no error.
- Reason: A required setting with no default fails at start-up with an error that names it. The compose file and the example values give the lab values.

### <a id="dr-0652"></a>DR-0652 The CDR policy as the policy and the terms of the software product

- Kind: choice
- Basis: Step 3.3. The SSA has a `policy_uri` and a `tos_uri` ([CDS: SSA Definition][cds-ssa-definition]). The web app has a CDR policy and a privacy policy, and no terms of service ([the pages of the web app](web-app.md#dr-0212)).
- Reason: The CDR policy is the document that tells a consumer how the brand treats CDR data. A terms page for a demonstration adds text with no use.

### <a id="dr-0651"></a>DR-0651 Browser tests that read the mail sink

- Kind: choice
- Basis: Step 3.3. A sign-up and a password reset need a link that the data recipient sends by email ([the verification email](email.md#dr-0510)).
- Reason: A test that reads the link from the mail sink tests the full journey, with no test-only path in the data recipient. A unique address for each run lets the test find its own email.

### <a id="dr-0653"></a>DR-0653 The name `all-recipients` for the profile

- Kind: choice
- Basis: Step 3.3. The other preset banks have the profile `all-banks` and the input `--all-banks` ([Judgement: the name `all-banks` for the profile](../../dataholder/design/deployment.md#dh-1361)).
- Reason: The same pattern tells a lab user what the profile adds. The default lab then needs no more memory or time than with one brand.

### <a id="dr-0654"></a>DR-0654 A legal entity for each preset brand

- Kind: choice
- Basis: Step 3.3. Each preset bank has its own legal entity in the seed ([the Register records of the data holder](../../dataholder/design/deployment.md#dh-1313)). The consent page shows the accreditation number of the legal entity ([the accreditation number](consent.md#dr-0804)).
- Reason: Two legal entities give each consent page its own accreditation number, so the lab shows two different organisations. They also show the pairwise `sub` of two organisations at one bank.

### <a id="dr-0655"></a>DR-0655 A short brand test on the second brand

- Kind: choice
- Basis: Step 3.3. The journeys of the web app are the same in each brand. The automated accessibility checks find the contrast of the rendered text, so they find a component that ignores the colours of a dark brand ([the automated checks](../../../web/packages/ui/design/accessibility.md#ui-0114)).
- Reason: A short test on `basalt` finds a part of the web app that ignores the brand, at less cost than each journey on two brands. A connection to two banks needs a second bank that runs, and one more bank is the least cost.

### <a id="dr-0656"></a>DR-0656 A Service that reaches a pod that is not ready

- Kind: conflict
- Basis: Step 3.2. The data recipient is ready only after it gets a Register access token ([the readiness of the data recipient](participation.md#dr-0720)). The Register gets the JWKS of the software product at each token request ([the JWKS of the software product at the Register](../../register/design/authorisation-server.md#reg-0454)). A Service sends a request only to a ready pod, unless it publishes the addresses of the pods that are not ready ([Kubernetes: Service][k8s-service]).
- Reason: With only ready pods, the Register cannot get the JWKS, and the pod never becomes ready. A Service that reaches each pod lets the Register get the JWKS. Before the pod is ready, the web app can get a request, and it works with no copy of the Register.

[k8s-service]: https://kubernetes.io/docs/reference/kubernetes-api/service-resources/service-v1/#ServiceSpec
[adr-0002]: ../../../docs/adr/0002-data-store.md
[adr-0020]: ../../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md
[adr-0025]: ../../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md
[adr-0030]: ../../../docs/adr/0030-build-each-service-image-for-linux-amd64-and-linux-arm64-with-a-cross-compile.md
[adr-0032]: ../../../docs/adr/0032-issue-each-cdr-certificate-of-a-deployment-through-the-register-and-renew-it-with-no-manual-step.md
[adr-0033]: ../../../docs/adr/0033-deploy-the-lab-to-a-cluster-with-one-umbrella-chart-that-derives-each-brand-from-its-register-record.md
[adr-0034]: ../../../docs/adr/0034-expose-the-tls-listeners-of-a-cluster-deployment-with-optional-gateway-api-tlsroutes-in-passthrough-mode.md
[adr-0038]: ../../../docs/adr/0038-run-the-compose-lab-with-cdrlab-from-a-compose-project-in-the-binary-and-issue-its-cdr-certificates-from-the-host.md
[cds-register-schemas]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#cdr-register-api-schemas
[cds-ssa-definition]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#ssa-definition
