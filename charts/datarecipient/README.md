# Data recipient chart

A Helm chart that runs one brand of the mock data recipient on Kubernetes, built on the [bjw-s common library chart](https://github.com/bjw-s-labs/helm-charts/tree/main/charts/library/common). One image and one chart serve all brands: a second brand is a second release with different values. The requirements are in the [data recipient deployment specification](../../services/datarecipient/design/deployment.md). The [umbrella chart](../cdr-lab/README.md) also deploys the data recipient's preset brands, with the rest of the lab.

CI publishes the chart from `main` as `oci://ghcr.io/lukemundy/cdr-lab/charts/datarecipient`, version `0.0.0-g<short commit>`, when the chart changes or when CI publishes the data recipient image. Pin the exact version: a version range does not include prerelease versions. The chart's `appVersion` is the full commit ID of the data recipient's [image commit](../../docs/spec/glossary.md#image-commit) and is the default for `image.tag`.

```sh
helm install sorrel oci://ghcr.io/lukemundy/cdr-lab/charts/datarecipient --version 0.0.0-g<short commit> --values my-values.yaml
```

The image is an OCI image index for `linux/amd64` and `linux/arm64`. The CI run that built the image attests its provenance and an SPDX SBOM. Release `vX.Y.Z` publishes and signs the chart and the image as the [data holder chart](../dataholder/README.md#verify-a-release) describes, with the names `charts/datarecipient` and `datarecipient`.

## Values

The chart does not render when a required value is missing, and the error names the value. `values.yaml` documents each value with a comment. No value defaults to a lab-specific setting.

| Value | Required | Data recipient setting |
|---|---|---|
| `image.tag` | no | The commit of the image `image.repository` (default `ghcr.io/lukemundy/cdr-lab/datarecipient`). The default is the chart's `appVersion`. `image.digest` is optional. |
| `brand.id` | yes | `DATA_RECIPIENT_BRAND_ID`: the brand's `dataRecipientBrandId` on the Register, which names the session cookie |
| `brand.preset` or `brand.configMap` | exactly one | `DATA_RECIPIENT_BRAND`, or `DATA_RECIPIENT_BRAND_DIR` with the ConfigMap at `/brand` |
| `webApp.baseURI` | yes | `WEB_APP_BASE_URI`: the base URI that browsers use, which also starts each link in the emails |
| `webApp.allowedHosts` | yes | `WEB_APP_ALLOWED_HOSTS`: the web app's `Host` allowlist |
| `mail.smtpAddress`, `mail.from` | yes | `SMTP_ADDRESS`, `MAIL_FROM` |
| `contactEmail` | yes | `CDR_CONTACT_EMAIL`: the brand's contact address for consent withdrawals and requests for copies of records |
| `softwareProduct.id` | yes | `SOFTWARE_PRODUCT_ID`: the brand's software product on the Register |
| `register.publicBaseURI`, `register.secureBaseURI` | yes | `REGISTER_PUBLIC_BASE_URI`, `REGISTER_SECURE_BASE_URI`: the Register's base URIs, for example `https://register:8081` and `https://register:8083` |
| `register.cacheInterval` | yes | `REGISTER_CACHE_INTERVAL`: how often the cached copy of the banks and the accreditation number refreshes, for example `6h` |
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

The brand's Register record must match these values: the brand ID, the software product ID, and the software product's redirect URI, JWKS URI and sector identifier URI ([the record of the data recipient](../../services/datarecipient/design/deployment.md#dr-0632)).

## Secrets

The chart creates no Secrets. Set each existing Secret's name in the values.

| Value | Keys | Use |
|---|---|---|
| `database.ownerSecret` | `username`, `password` | The owner user, used only by the `migrate` init container |
| `database.serviceSecret` | `username`, `password` | The service user, used by the data recipient |
| `pki.publicTLSSecret` | `tls.crt`, `tls.key` | The web app listener (8085) and the public listener (8081): a certificate from the deployment's public CA, with the host names of both listeners |
| `pki.clientTLSSecret` | `tls.crt`, `tls.key` | The client certificate that the Register issued for the software product, for example from `cdrlab cert issue -kind client -secret` |
| `pki.caBundleSecret` | `ca.crt` | The CDR CA bundle, the only trust anchor for mTLS calls to the Register and the banks |
| `pki.publicRootSecret` (optional) | `ca.crt` | The public CA that the data recipient trusts for TLS calls instead of the system roots |

A brand directory in `brand.configMap` is an existing ConfigMap, as for the [data holder chart](../dataholder/README.md#secrets). `logo.png` and the photos go into `binaryData`.

## Operation

- PostgreSQL is outside the chart. Before the data recipient starts, an init container runs the migrations as the owner user ([ADR 0020](../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md)). The migrations create the role `datarecipient_app`, and the operator grants it to the service user. With CloudNativePG, also declare `datarecipient_app` (`login: false`) as a managed role and list it in the service user's `inRoles`.
- The chart runs one pod, and an upgrade stops the old pod before it starts the new one, because the sessions are in the process's memory.
- The data recipient has three listeners, and the container and the Service expose one port for each: `internal` (8080, plain HTTP, only the health probes), `public` (8081, TLS, the JWKS and the sector identifier document) and `web-app` (8085, TLS). The Register and the banks must be able to reach the public listener at the JWKS URI in the Register record.
- The pod is ready only after it receives the banks and its accreditation number from the Register. The Register fetches the JWKS before that, so the Service also sends requests to a pod that is not ready (`publishNotReadyAddresses`). The Service is ClusterIP only and keeps the release's full name when the values add more Services. Behind a proxy that terminates TLS on port 443, set `webApp.allowedHosts` to the host name without a port.

`ci/test-values.yaml` holds the values that the tests and `mise run lint:chart` render, and `ci/lint-values.yaml` turns on each optional part for `lint:chart`. Do not use either for a deployment.
