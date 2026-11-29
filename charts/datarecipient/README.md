# Data recipient chart

A Helm chart that runs one brand of the mock data recipient on Kubernetes, on the [bjw-s common library chart](https://github.com/bjw-s-labs/helm-charts/tree/main/charts/library/common). One image and one chart serve all brands: a second brand is a second release with different values. The requirements are in the [data recipient deployment specification](../../services/datarecipient/design/deployment.md). The [umbrella chart](../cdr-lab/README.md) also deploys the preset brands of the data recipient, with the rest of the lab.

CI publishes the chart from `main` when the chart changes or when CI publishes the data recipient image, as `oci://ghcr.io/lukemundy/cdr-lab/charts/datarecipient`, version `0.0.0-g<short commit>`. Pin the exact version: a version range does not include prerelease versions. The `appVersion` of the chart is the full commit ID of the [image commit](../../docs/spec/glossary.md#image-commit) of the data recipient, and it is the default of `image.tag`.

```sh
helm install sorrel oci://ghcr.io/lukemundy/cdr-lab/charts/datarecipient --version 0.0.0-g<short commit> --values my-values.yaml
```

The image is an OCI image index for `linux/amd64` and `linux/arm64`. The CI run that built the image attests its provenance and an SPDX SBOM. A release `vX.Y.Z` publishes and signs the chart and the image as the [data holder chart](../dataholder/README.md#verify-a-release) says, with the names `charts/datarecipient` and `datarecipient`.

## Values

The chart does not render when a required value is missing, and the error names the value. `values.yaml` gives each value with a comment. No value has a default of the lab.

| Value | Required | Data recipient setting |
|---|---|---|
| `image.tag` | no | The commit of the image `image.repository` (default `ghcr.io/lukemundy/cdr-lab/datarecipient`). The default is the `appVersion` of the chart. `image.digest` is optional. |
| `brand.id` | yes | `DATA_RECIPIENT_BRAND_ID`: the `dataRecipientBrandId` of the brand on the Register, which names the session cookie |
| `brand.preset` or `brand.configMap` | exactly one | `DATA_RECIPIENT_BRAND`, or `DATA_RECIPIENT_BRAND_DIR` with the ConfigMap at `/brand` |
| `webApp.baseURI` | yes | `WEB_APP_BASE_URI`: the base URI that browsers use. The links in the emails start with it. |
| `webApp.allowedHosts` | yes | `WEB_APP_ALLOWED_HOSTS`: the `Host` allowlist of the web app |
| `mail.smtpAddress`, `mail.from` | yes | `SMTP_ADDRESS`, `MAIL_FROM` |
| `contactEmail` | yes | `CDR_CONTACT_EMAIL`: the contact address of the brand for a withdrawal of a consent and for a request for copies of records |
| `softwareProduct.id` | yes | `SOFTWARE_PRODUCT_ID`: the software product of the brand on the Register |
| `register.publicBaseURI`, `register.secureBaseURI` | yes | `REGISTER_PUBLIC_BASE_URI`, `REGISTER_SECURE_BASE_URI`: the base URIs of the Register, for example `https://register:8081` and `https://register:8083` |
| `register.cacheInterval` | yes | `REGISTER_CACHE_INTERVAL`: the interval of the copy of the banks and of the accreditation number, for example `6h` |
| `telemetry.otlpEndpoint` | no (default empty: the pods send no telemetry) | `OTEL_EXPORTER_OTLP_ENDPOINT` |
| `database.host`, `database.name` | yes | `PGHOST`, `PGDATABASE`. `database.port` (5432) and `database.sslMode` (`require`) have defaults. |

For example, for the preset brand `sorrel`:

```yaml
brand:
  id: dbf04ed4-2e24-4899-80ba-b63a9b09e1c6
  preset: sorrel
webApp:
  baseURI: https://sorrel.lab.example
  allowedHosts: [sorrel.lab.example]
mail: {smtpAddress: "mail:1025", from: no-reply@sorrel.test}
contactEmail: cdr@sorrel.test
database: {host: pg-rw, name: sorrel, ownerSecret: sorrel-owner, serviceSecret: sorrel-service}
softwareProduct: {id: 721450c3-5659-4316-aa02-934606b0f20c}
register: {publicBaseURI: "https://register:8081", secureBaseURI: "https://register:8083", cacheInterval: 6h}
pki:
  publicTLSSecret: sorrel-public-tls
  clientTLSSecret: sorrel-client-tls
  caBundleSecret: cdr-ca-bundle
```

The Register record of the brand must agree with these values: the brand ID, the software product ID, and the redirect URI, the JWKS URI and the sector identifier URI of the software product ([the record of the data recipient](../../services/datarecipient/design/deployment.md#dr-0632)).

## Secrets

The chart makes no Secrets. Give the name of each existing Secret in the values.

| Value | Keys | Use |
|---|---|---|
| `database.ownerSecret` | `username`, `password` | The owner user: only the `migrate` init container |
| `database.serviceSecret` | `username`, `password` | The service user: the data recipient |
| `pki.publicTLSSecret` | `tls.crt`, `tls.key` | The web app listener (8085) and the public listener (8081), a certificate from the public CA of the deployment, with the host names of the two listeners |
| `pki.clientTLSSecret` | `tls.crt`, `tls.key` | The client certificate that the Register issued for the software product, for example from `cdrlab cert issue -kind client -secret` |
| `pki.caBundleSecret` | `ca.crt` | The CDR CA bundle, the only trust for the mTLS calls to the Register and the banks |
| `pki.publicRootSecret` (optional) | `ca.crt` | The public CA that the data recipient trusts for the TLS calls, instead of the system roots |

A brand directory in `brand.configMap` is an existing ConfigMap, as for the [data holder chart](../dataholder/README.md#secrets). `logo.png` and the photos go into `binaryData`.

## Operation

- PostgreSQL is outside the chart. Before the data recipient starts, an init container runs the migrations as the owner user ([ADR 0020](../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md)). The migrations create the role `datarecipient_app`, and the operator grants it to the service user. With CloudNativePG, also declare `datarecipient_app` (`login: false`) as a managed role, and give it in `inRoles` of the service user.
- The chart runs one pod, and an upgrade stops the old pod before it starts the new pod, because the sessions are in the memory of the process.
- The data recipient has three listeners, and the container and the Service give one port for each: `internal` (8080, plain HTTP, only the health probes), `public` (8081, TLS, the JWKS and the sector identifier document) and `web-app` (8085, TLS). The Register and the banks must reach the public listener at the JWKS URI of the Register record.
- The pod is ready only after it gets the banks and its accreditation number from the Register. The Register gets the JWKS before that, so the Service also sends requests to a pod that is not ready (`publishNotReadyAddresses`). The Service is ClusterIP only, and it keeps the full name of the release when the values add more Services. Behind a proxy that terminates TLS on port 443, give `webApp.allowedHosts` the host name with no port.

`ci/test-values.yaml` has the values that the tests and `mise run lint:chart` render, and `ci/lint-values.yaml` turns on each optional part for `lint:chart`. They are not for a deployment.
