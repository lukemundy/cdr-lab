# Register chart

A Helm chart that runs the mock CDR Register on Kubernetes, built on the [bjw-s common library chart](https://github.com/bjw-s-labs/helm-charts/tree/main/charts/library/common).

CI publishes the chart from `main` as `oci://ghcr.io/lukemundy/cdr-lab/charts/register`, version `0.0.0-g<short commit>`, when the chart changes or when CI publishes the Register image. Pin the exact version: a version range does not include prerelease versions. The chart's `appVersion` is the full commit ID of the Register's [image commit](../../docs/spec/glossary.md#image-commit) and is the default for `image.tag`, so the chart deploys a published image without an `image.tag` in the values.

```sh
helm install register oci://ghcr.io/lukemundy/cdr-lab/charts/register --version 0.0.0-g<short commit> --values my-values.yaml
```

The image is an OCI image index for `linux/amd64` and `linux/arm64`. The CI run that built the image attests its provenance and an SPDX SBOM, in GitHub and in the registry next to the image. To verify them, use the chart's `appVersion` as the image commit:

```sh
gh attestation verify oci://ghcr.io/lukemundy/cdr-lab/register:<image commit> --repo lukemundy/cdr-lab
gh attestation verify oci://ghcr.io/lukemundy/cdr-lab/register:<image commit> --repo lukemundy/cdr-lab \
  --predicate-type https://spdx.dev/Document/v2.3
```

Add `--bundle-from-oci` to read the attestations from the registry. The SBOM lists the binary's Go modules but not the npm packages of the web UIs, even though they are in the binary.

`values.yaml` documents each value. The chart does not render when a required value is missing.

- The chart creates no Secrets. It uses existing Secrets for the database users, the public listener's TLS certificate, the mock CDR intermediate CA, the CDR CA bundle and the operator token. `values.yaml` lists the keys of each Secret. The Register issues and renews its secure listener's certificate, with the DNS names in `secureDNSNames` ([Register: certificate management](../../services/register/design/certificate-management.md#reg-1515)).
- PostgreSQL is outside the chart. An init container runs the migrations as the owner user, and the Register connects as the service user ([ADR 0020](../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md)). The first migration creates the role `register_app`, and the Register can start only after the operator grants that role to the service user. With CloudNativePG, also declare `register_app` (`login: false`) as a managed role and list it in the service user's `inRoles`. CloudNativePG does not retry a grant when the role did not exist, and the migration accepts an existing role.
- The chart runs one pod, and an upgrade stops the old pod before it starts the new one.
- Without `telemetry.otlpEndpoint`, the pod sends no telemetry. With an endpoint, the Register sends 23 metric series, even when traffic increases ([ADR 0026](../../docs/adr/0026-send-metrics-only-for-the-state-of-a-process.md)).
- The Register has three listeners, and the container and the Service expose one port for each: `internal` (8080, plain HTTP), `public` (8081, TLS) and `secure` (8083, mTLS). The internal listener serves the health probes, the operator interface, the operator console and the CRL ([ADR 0025](../../docs/adr/0025-group-the-listeners-of-a-service-by-tls-mode-and-audience.md)).
- The Services are ClusterIP only. The chart's Service keeps the release's full name when the values add more Services, because certificates and the CRL URL use that name. The operator console is off by default. Behind a proxy that terminates TLS on port 443, set `internal.allowedHosts` to the host name without a port, because HTTP clients do not send the default port in the `Host` header.
- Expose only the CRL path of the internal listener outside the cluster, for example with an ingress rule that routes only `/crl/cdr-intermediate.crl` to the port `internal`. The operator interface and the console are on the same port, and the console has no login. The chart creates no ingress, so it cannot enforce this rule.

## Verify a release

Release `vX.Y.Z` publishes the chart as version `X.Y.Z`, with the `appVersion` `vX.Y.Z`, and tags the Register image `vX.Y.Z` on the digest of its image commit. The release workflow on `main` signs the chart and the image with keyless cosign and attests the chart's provenance. The CI run that built the image attests its provenance and its SBOM. The release notes list each digest ([release specification](../../tools/release/DESIGN.md)).

A tag can move after you verify it, but a digest cannot. Verify the chart and the image by their digests from the release notes, and then install the chart by its digest:

```sh
chart=ghcr.io/lukemundy/cdr-lab/charts/register@<chart digest>
image=ghcr.io/lukemundy/cdr-lab/register@<image digest>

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

helm install register "oci://$chart" --values my-values.yaml
```

The workflow that attests an image is `service-image.yml`, which `ci.yml` calls. It was `ci.yml` for the images that CI published before December 2026, so the expression accepts both.

The SBOM does not list the web UIs' npm packages.

## Participant seed

A Register from the chart starts with no participants. To start it with participants, create a ConfigMap with a seed file in the key `participants.json` and set `seed.configMap` to its name. The seed is a lab-only feature, and it is off by default. The requirements are in the [Register specification](../../services/register/design/deployment.md#reg-0911).

```sh
kubectl create configmap register-seed --from-file=participants.json=services/register/seed/preset-banks.json
helm install register oci://ghcr.io/lukemundy/cdr-lab/charts/register --version 0.0.0-g<short commit> --values my-values.yaml --set seed.configMap=register-seed
```

- After the migrations, an init container loads the file as the service user, only when the Register has no participants. It therefore needs the `register_app` grant to the service user, as the Register does. Changing the ConfigMap after the first load has no effect: use the operator interface, or a new database. The load is all or nothing, and the Register process never receives the file.
- [`services/register/seed/preset-banks.json`](../../services/register/seed/preset-banks.json) is an example seed with the four preset banks of the data holder and no data recipients. Each brand has one invented host on `.test`, for example `wattlebank.test`, with the ports from the data holder chart: 8081 for the public, product and infosec base URIs, the logo and the JWKS, and 8083 for the resource base URI. A deployment with one host for each brand changes only these URIs' domain. Each brand's `websiteUri` is a fixed name for that brand. Each brand's base URIs must match `publicBaseURL` and `secureBaseURL` of its data holder release. The data holder chart has the values for each brand that match this file ([data holder chart](../dataholder/README.md#the-four-preset-brands)).
- The Register issues a data holder brand's CDR server certificate only for a brand that it has. Install the Register with the seed before you create the certificates and Secrets for the data holder releases.

`ci/test-values.yaml` holds the values that the tests and `mise run lint:chart` render, and `ci/lint-values.yaml` turns on each optional part for `lint:chart`. Do not use either for a deployment.
