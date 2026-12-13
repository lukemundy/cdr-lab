# Data holder chart

A Helm chart that runs one brand of the mock data holder on Kubernetes, built on the [bjw-s common library chart](https://github.com/bjw-s-labs/helm-charts/tree/main/charts/library/common). One image and one chart serve all brands: a second brand is a second release with different values. The requirements are in the [data holder deployment specification](../../services/dataholder/design/deployment.md).

CI publishes the chart from `main` as `oci://ghcr.io/lukemundy/cdr-lab/charts/dataholder`, version `0.0.0-g<short commit>`, when the chart changes or when CI publishes the data holder image. Pin the exact version: a version range does not include prerelease versions. The chart's `appVersion` is the full commit ID of the data holder's [image commit](../../docs/spec/glossary.md#image-commit) and is the default for `image.tag`, so the chart deploys a published image without an `image.tag` in the values.

```sh
helm install wattle-bank oci://ghcr.io/lukemundy/cdr-lab/charts/dataholder --version 0.0.0-g<short commit> --values my-values.yaml
```

The image is an OCI image index for `linux/amd64` and `linux/arm64`. The CI run that built the image attests its provenance and an SPDX SBOM, in GitHub and in the registry next to the image. To verify them, use the chart's `appVersion` as the image commit:

```sh
gh attestation verify oci://ghcr.io/lukemundy/cdr-lab/dataholder:<image commit> --repo lukemundy/cdr-lab
gh attestation verify oci://ghcr.io/lukemundy/cdr-lab/dataholder:<image commit> --repo lukemundy/cdr-lab \
  --predicate-type https://spdx.dev/Document/v2.3
```

Add `--bundle-from-oci` to read the attestations from the registry. The SBOM lists the binary's Go modules but not the npm packages of the web UIs, even though they are in the binary.

## Verify a release

Release `vX.Y.Z` publishes the chart as version `X.Y.Z`, with the `appVersion` `vX.Y.Z`, and tags the data holder image `vX.Y.Z` on the digest of its image commit. The release workflow on `main` signs the chart and the image with keyless cosign and attests the chart's provenance. The CI run that built the image attests its provenance and its SBOM. The release notes list each digest ([release specification](../../tools/release/DESIGN.md)).

A tag can move after you verify it, but a digest cannot. Verify the chart and the image by their digests from the release notes, and then install the chart by its digest:

```sh
chart=ghcr.io/lukemundy/cdr-lab/charts/dataholder@<chart digest>
image=ghcr.io/lukemundy/cdr-lab/dataholder@<image digest>

for ref in "$chart" "$image"; do
  cosign verify "$ref" \
    --certificate-identity https://github.com/lukemundy/cdr-lab/.github/workflows/release.yml@refs/heads/main \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com
done

gh attestation verify "oci://$chart" --repo lukemundy/cdr-lab \
  --signer-workflow lukemundy/cdr-lab/.github/workflows/release.yml --source-ref refs/heads/main
ci='^https://github\.com/lukemundy/cdr-lab/\.github/workflows/(ci|service-image)\.yml@refs/heads/main$'
gh attestation verify "oci://$image" --repo lukemundy/cdr-lab --cert-identity-regex "$ci" --source-ref refs/heads/main
gh attestation verify "oci://$image" --repo lukemundy/cdr-lab --predicate-type https://spdx.dev/Document/v2.3 \
  --cert-identity-regex "$ci" --source-ref refs/heads/main

helm install dataholder "oci://$chart" --values my-values.yaml
```

The workflow that attests an image is `service-image.yml`, which `ci.yml` calls. It was `ci.yml` for the images that CI published before December 2026, so the expression accepts both.

The SBOM does not list the web UIs' npm packages.

## Values

The chart does not render when a required value is missing, and the error names the value. `values.yaml` documents each value with a comment.

| Value | Required | Data holder setting |
|---|---|---|
| `image.tag` | no | The commit of the image `image.repository` (default `ghcr.io/lukemundy/cdr-lab/dataholder`). The default is the chart's `appVersion`. `image.digest` is optional. |
| `brand.preset` or `brand.configMap` | exactly one | `DATA_HOLDER_BRAND`, or `DATA_HOLDER_BRAND_DIR` with the ConfigMap at `/brand` |
| `brand.id` | yes | `DATA_HOLDER_BRAND_ID`: the brand's `dataHolderBrandId` on the Register |
| `publicBaseURL`, `secureBaseURL` | yes | `PUBLIC_BASE_URL` (also the issuer and `BROWSER_BASE_URL`), `SECURE_BASE_URL` |
| `crlMaxAge` | no (data holder default: `1m`) | `CRL_MAX_AGE`, at least `0s` |
| `register.publicBaseURL` | yes | `REGISTER_PUBLIC_BASE_URL`, and `REGISTER_JWKS_URL` with the CDS path `/cdr-register/v1/jwks` |
| `register.statusInterval` | yes | `REGISTER_STATUS_INTERVAL`, more than `0s` and at most `4m` |
| `mail.smtpAddress`, `mail.from` | yes | `SMTP_ADDRESS`, `MAIL_FROM` |
| `internal.allowedHosts` | yes | `INTERNAL_ALLOWED_HOSTS`: the `Host` allowlist for the operator interface and the console |
| `console.enabled` | no (default off) | `CONSOLE_ENABLED`. The console is on the internal listener. |
| `bankSite.enabled`, `bankSite.allowedHosts` | hosts when on (default off) | `BANK_SITE_ENABLED`, `BANK_SITE_ALLOWED_HOSTS`, port 8085 |
| `telemetry.otlpEndpoint` | no (default empty: the pods send no telemetry) | `OTEL_EXPORTER_OTLP_ENDPOINT`. The data holder sends 23 metric series ([ADR 0026](../../docs/adr/0026-send-metrics-only-for-the-state-of-a-process.md)). |
| `database.host`, `database.name` | yes | `PGHOST`, `PGDATABASE`. `database.port` (5432) and `database.sslMode` (`require`) have defaults. |

The console and the online bank site are lab-only features. The chart has no value for the fixed one-time passwords, which exist only for the OpenID conformance suite in the lab.

### The four preset brands

`examples/<preset>.yaml` holds each preset brand's values: `brand.preset`, `brand.id`, `publicBaseURL`, `secureBaseURL` and `mail.from`. Each file matches its brand's record in the Register's example seed, [`services/register/seed/preset-banks.json`](../../services/register/seed/preset-banks.json) ([Register chart](../register/README.md#participant-seed)). Pass both the example file and your deployment's values, for example `--values charts/dataholder/examples/wattle-bank.yaml --values my-values.yaml` from the repository root. When the deployment changes the base URLs, change them in the seed too. If `brand.id` or the base URLs differ from the brand's record on the Register, the pod becomes ready, but data recipients cannot find the brand.

## Secrets

The chart creates no Secrets. Set each existing Secret's name in the values.

| Value | Keys | Use |
|---|---|---|
| `database.ownerSecret` | `username`, `password` | The owner user, used only by the `migrate` init container |
| `database.serviceSecret` | `username`, `password` | The service user, used by the product load and the data holder |
| `pki.publicTLSSecret` | `tls.crt`, `tls.key` | The public listener (8081) and the online bank site (8085) |
| `pki.secureTLSSecret` | `tls.crt`, `tls.key` | The secure listener (8083), a CDR server certificate |
| `pki.caBundleSecret` | `ca.crt` | The CDR CA bundle for client certificates |
| `operator.tokenSecret` | `token` | The operator interface's bearer token |
| `pki.publicRootSecret` (optional) | `ca.crt` | The root that the data holder trusts instead of the system roots when it calls the Register and software products |

A brand directory in `brand.configMap` is an existing ConfigMap, for example from `kubectl create configmap <name> --from-file=<brand directory>`. A ConfigMap holds at most 1 MiB, and the data holder rejects a brand directory over 1 MiB in total. `logo.png` and the photos go into `binaryData`. A brand directory with photos exceeds the 256 KiB that a client-side `kubectl apply` permits in its `kubectl.kubernetes.io/last-applied-configuration` annotation, so use `kubectl create` or `kubectl apply --server-side` ([Kubernetes: Server-Side Apply](https://kubernetes.io/docs/reference/using-api/server-side-apply/)).

## Operation

- PostgreSQL is outside the chart. Before the data holder starts, an init container runs the migrations as the owner user, and a second init container then loads the brand's product catalogue as the service user when the data holder has no products ([ADR 0020](../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md)). The migrations create the role `dataholder_app`, and the product load and the data holder can start only after the operator grants that role to the service user. A role is global to the PostgreSQL server, so all brands on one server share it. With CloudNativePG, also declare `dataholder_app` (`login: false`) as a managed role and list it in the service user's `inRoles`. CloudNativePG does not retry a grant when the role did not exist, and the migration accepts an existing role.
- The pod is ready only after the data holder receives the software product statuses from a Register that it trusts, so a Register outage makes the pod not ready.
- The chart runs one pod, and an upgrade stops the old pod before it starts the new one. A restart ends every authorisation flow and every online bank site session.
- The data holder has four listeners, and the container and the Service expose one port for each: `internal` (8080, plain HTTP), `public` (8081, TLS), `secure` (8083, mTLS) and `bank-site` (8085, TLS, only when the site is on). The internal listener serves the health probes, the operator interface and the console ([ADR 0025](../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md)). Do not expose the internal listener outside the cluster: the console has no login.
- The Services are ClusterIP only. The chart's Service keeps the release's full name when the values add more Services, because the certificates and base URLs use that name. The data holder terminates TLS on the public and secure listeners. The secure listener needs mTLS end to end, so a TLS-terminating proxy cannot sit in front of port 8083: use TCP pass-through. Behind a proxy that terminates TLS on port 443, set the `allowedHosts` values to the host name without a port, because HTTP clients do not send the default port in the `Host` header.

`ci/test-values.yaml` holds the values that the tests and `mise run lint:chart` render, and `ci/lint-values.yaml` turns on each optional part for `lint:chart`. Do not use either for a deployment.
