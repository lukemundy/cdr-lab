# Umbrella chart

A Helm chart that deploys the lab to one Kubernetes namespace as one release: the mock CDR Register, a set of the four preset brands of the mock data holder, and a set of the two preset brands of the mock data recipient, `sorrel` and `basalt`. The chart creates the mock CDR CA when it is absent, obtains and renews the CDR certificates from the Register, and adds the participants and customers from its values ([seed data](#seed-data)). The requirements are in the [umbrella chart specification](DESIGN.md), and the decisions are in [ADR 0033](../../docs/adr/0033-deploy-the-lab-to-a-cluster-with-one-umbrella-chart-that-derives-each-brand-from-its-register-record.md) and [ADR 0034](../../docs/adr/0034-expose-the-tls-listeners-of-a-cluster-deployment-with-optional-gateway-api-tlsroutes-in-passthrough-mode.md).

A namespace holds one release of the chart. The Services have fixed names (`register` and the name of each brand, for example `wattle-bank` and `sorrel`), and so do the Secrets. For a second lab, use a second namespace.

The chart uses the [bjw-s common library chart](https://github.com/bjw-s-labs/helm-charts/tree/main/charts/library/common), as the [Register chart](../register/README.md) and the [data holder chart](../dataholder/README.md) do. It does not use those two charts as subcharts: a subchart gets its values only from the values files, but this chart must pass each brand the brand ID and base URIs from its Register record. The chart therefore builds the containers for the Register and each brand itself, and a test fails when their variables differ from the service charts.

A brand from a brand directory needs the data holder chart, with its own record in the Register seed.

## Before the install

The chart creates no PostgreSQL, mail server, cert-manager or Gateway. Create these in the release's namespace before the install:

1. **The databases and the users.** Create a database for the Register, for each brand and for each data recipient brand, each with an owner user that has `CREATEROLE` and a service user. The migrations create the roles `register_app`, `dataholder_app` and `datarecipient_app`, and the operator grants them to the service users ([ADR 0020](../../docs/adr/0020-service-migrations-create-roles-and-the-operator-creates-users.md)). Supply each user as a Secret with the keys `username` and `password`. See [PostgreSQL with CloudNativePG](#postgresql-with-cloudnativepg).
2. **The operator token.** A Secret with the token in the key `token`, for example `kubectl create secret generic lab-operator-token --from-literal=token=$(openssl rand -hex 16)`. The Register, each brand and each Job of the chart use the token.
3. **The public TLS certificates.** Set a cert-manager issuer in `publicTLS.issuerRef`, or create the Secrets yourself. See [Public TLS certificates](#public-tls-certificates).
4. **A mail server** for each brand's one-time password emails and each data recipient brand's emails, for example [Mailpit](https://mailpit.axllent.org). A brand sends no email until a consumer authorises.

Each pod must reach the CRL URL and each base URI that has an external host name. For external host names, the cluster must resolve them and the pods must reach the Gateway (see [Routes](#routes)).

## Install

`values.yaml` documents each value with a comment. The chart does not render when a required value is missing, and the error names the value. A brand's values have no field of its Register record: the chart takes the brand ID, names, statuses and base URIs from one source, so a brand cannot disagree with its record. The values file below runs the Register, the four preset brands and the two data recipient brands `sorrel` and `basalt`, with no external host names:

```yaml
operator:
  tokenSecret: lab-operator-token
database:
  host: pg-rw
publicTLS:
  issuerRef: {name: lab-ca, kind: Issuer}
  rootSecret: public-root
register:
  database: {name: register, ownerSecret: register-owner, serviceSecret: register-service}
dataHolders:
  registerStatusInterval: 5s
brands:
  wattle-bank:
    database: {name: wattle_bank, ownerSecret: wattle-bank-owner, serviceSecret: wattle-bank-service}
    mail: {smtpAddress: "mail:1025", from: no-reply@wattlebank.test}
  redgum-bank:
    database: {name: redgum_bank, ownerSecret: redgum-bank-owner, serviceSecret: redgum-bank-service}
    mail: {smtpAddress: "mail:1025", from: no-reply@redgumbank.test}
  harbour-bank:
    database: {name: harbour_bank, ownerSecret: harbour-bank-owner, serviceSecret: harbour-bank-service}
    mail: {smtpAddress: "mail:1025", from: no-reply@harbourbank.test}
  kestrel-bank:
    database: {name: kestrel_bank, ownerSecret: kestrel-bank-owner, serviceSecret: kestrel-bank-service}
    mail: {smtpAddress: "mail:1025", from: no-reply@kestrelbank.test}
dataRecipients:
  registerCacheInterval: 6h
recipientBrands:
  sorrel:
    database: {name: sorrel, ownerSecret: sorrel-owner, serviceSecret: sorrel-service}
    mail: {smtpAddress: "mail:1025", from: no-reply@sorrel.test}
    contactEmail: cdr@sorrel.test
  basalt:
    database: {name: basalt, ownerSecret: basalt-owner, serviceSecret: basalt-service}
    mail: {smtpAddress: "mail:1025", from: no-reply@basalt.test}
    contactEmail: cdr@basalt.test
```

The chart also supplies each data recipient brand's Register record, with the URIs of its web app listener and public listener.

Release `vX.Y.Z` publishes the chart as `oci://ghcr.io/lukemundy/cdr-lab/charts/cdr-lab`, version `X.Y.Z`, with the `appVersion` `vX.Y.Z`. The default tag of each image (Register, data holder, data recipient and `cdrlab`) is the `appVersion`. After the CI cluster job passes on `main`, CI also publishes the chart with the version `0.0.0-g<short commit>`, whose default image tags are each image's [image commit](../../docs/spec/glossary.md#image-commit). From a checkout, set the image tags, for example to the commit of a published image:

```sh
helm install cdr-lab oci://ghcr.io/lukemundy/cdr-lab/charts/cdr-lab --version X.Y.Z \
  --namespace lab --values my-values.yaml --wait --timeout 10m
helm install cdr-lab charts/cdr-lab --namespace lab --values my-values.yaml \
  --set images.register.tag=<commit>,images.dataholder.tag=<commit>,images.datarecipient.tag=<commit>,images.cdrlab.tag=<commit> \
  --wait --timeout 10m
```

At the install:

1. The CA Job runs `cdrlab ca init`. It creates the mock CDR CA when its two Secrets are absent, and changes nothing when they exist. The root key goes to no Secret.
2. The Register starts when the CA Secrets and its public TLS Secret exist. Its init containers run the migrations and load the seed, only into a Register with no participants. The Register issues the certificate for its own mTLS listener.
3. The certificate Job of each brand runs `cdrlab cert issue`. It retries until the Register is ready, and fails after 10 minutes.
4. Each brand starts when its CDR server certificate Secret exists.
5. The participants Job runs `cdrlab participants add` with the Register seed, and the customers Job of each brand that has customers runs `cdrlab customers add`. Each retries until its service is ready, and fails after 10 minutes.

A pod whose Secret is absent does not start, so no step waits for a manual action. A Job that fails has the state `Failed`, and `helm install --wait` stops with an error. Use `--timeout 10m` or more, because the certificate Jobs retry for 10 minutes. `kubectl logs job/<name>` shows the cause.

Each brand's CronJob `<release>-<brand>-renew` runs the same command once a day (`certificates.schedule`). It obtains a new certificate when the current one expires within 30 days, or when the CA or the names change. Each service reloads its certificate files within 5 minutes, without a restart.

### Verify an install

```sh
kubectl get pods,jobs --namespace lab
kubectl run check --rm -it --restart=Never --namespace lab --image=docker.io/library/alpine:3.22 -- \
  sh -c 'apk add -q curl && curl -sk -H "x-v: 2" https://register:8081/cdr-register/v1/banking/data-holders/brands/summary'
```

The response lists each brand in the release with its base URIs. Use `-k` only for this check: a client must trust the public root.

## Secrets

| Secret | Writer | Content |
|---|---|---|
| `cdr-ca-intermediate` | CA Job | `kubernetes.io/tls`: the mock CDR intermediate CA's certificate and key. Only the Register pod mounts it. |
| `cdr-ca-bundle` | CA Job | `ca.crt`: the intermediate and root certificates. |
| `<brand>-secure-tls` | the brand's certificate Job and CronJob | `kubernetes.io/tls`: the CDR server certificate for the brand's mTLS listener, and `ca.crt`. |
| `register-public-tls`, `<brand>-public-tls` | cert-manager, or the team | `kubernetes.io/tls`: the public listener's certificate. |
| `<data recipient brand>-public-tls` | cert-manager, or the team | `kubernetes.io/tls`: the certificate for a data recipient brand's web app listener and public listener. |
| `<data recipient brand>-client-tls` | the data recipient brand's certificate Job and CronJob | `kubernetes.io/tls`: the CDR client certificate for the brand's software product, and `ca.crt`. |

The Secrets that the Jobs write survive an uninstall, so an install with the same values and databases gives the Register the same CA. To supply your own mock CDR CA, create `cdr-ca-intermediate` and `cdr-ca-bundle` before the install. The CA Job does not change an existing CA, and it fails when only one of the two Secrets exists.

The ServiceAccount of each Job and CronJob that writes a Secret can get, update, patch and delete only the Secrets that it writes, and can create Secrets. The seed Jobs, the Register, the brands and the data recipient brands have no API access.

## Seed data

The values supply the release's seed data: the Register's participants and each brand's customers. The Register records for the release's brands come from the chart. `participants` adds more records in the Register's load file format, for example a data recipient with its brands and software products. `brands.<brand>.customers` lists that brand's customers in the data holder's [customer load file](../../services/dataholder/design/operator-interface.md#customer-load) format. Use invented data only:

```yaml
participants:
  dataRecipients:
    - legalEntityId: 6f6c2a04-6a2f-4c2a-9b77-0c1f8c0a1b01
      legalEntityName: Example Budget Pty Ltd
      accreditationNumber: ADR-EXAMPLE-0001
      accreditationLevel: UNRESTRICTED
      logoUri: https://budget.example/logo.png
      status: ACTIVE
      dataRecipientBrands:
        - dataRecipientBrandId: 1d5e3e7a-6c0b-4d43-9a8a-3f1a2c4b5d02
          brandName: Example Budget
          logoUri: https://budget.example/logo.png
          status: ACTIVE
          softwareProducts:
            - softwareProductId: 2b7f9c1e-0d4a-4e6b-8f3c-5a6b7c8d9e03
              softwareProductName: Example Budget Web
              softwareProductDescription: Example Budget Web, a software product in development
              logoUri: https://web.budget.example/logo.png
              status: ACTIVE
              clientUri: https://web.budget.example
              redirectUris: [https://web.budget.example/callback]
              tosUri: https://web.budget.example/terms
              policyUri: https://web.budget.example/privacy
              jwksUri: https://web.budget.example/jwks
              revocationUri: https://web.budget.example/revoke
              recipientBaseUri: https://cdr.web.budget.example
              scopes: [openid, profile, "bank:accounts.basic:read", "bank:transactions:read", "cdr:registration"]
brands:
  wattle-bank:
    customers:
      - firstName: Jordan
        lastName: Lee
        emailAddress: jordan.lee@example.test
        accounts:
          - productId: wattle-pocket
            accountNumber: "12345678"
            transactions:
              - {type: PAYMENT, status: POSTED, description: Coffee, amount: "-4.50", age: P1D}
          - productId: canopy-rewards-card
            accountNumber: "87654321"
            creditLimit: "500.00"
            openStatus: CLOSED
```

An account names a product of its brand by `productId`, and the data holder supplies the product name, the product category and the brand's BSB. A transaction has an `age` instead of times, and the load sets its times relative to the time of the load. The values schema rejects any field that the load files lack, and the services validate the values.

After each install and each upgrade, the seed Jobs add each record from the values that the service lacks. A participant exists when the Register has a record of the same kind with its identifier, and a customer exists when the brand has a customer with its email address. As a result:

- An upgrade adds only the values' new participants and customers, for example the Register record of a new brand. It changes and removes no existing record.
- Changing or removing a seed record needs a [fresh deployment](#fresh-deployment).
- A list in a second values file replaces the whole list from the first file. To add one customer in a second values file, list all of that brand's customers there.
- A fresh deployment with the same values produces the same participants and the same customers, accounts and transactions. The customer numbers and account IDs change, so find a seed customer by email address and an account by account number.

A seed Job's log shows the participant identifiers and the number of customers that it created, and no customer value. A failed Job reports the response status and `detail`, for example the position of a customer in the file. A brand's customers are in a ConfigMap, at most 1 MiB for each brand.

## Public TLS certificates

With `publicTLS.issuerRef`, the chart creates a cert-manager Certificate, with its Secret, for each public listener and each web app listener. The DNS names are the listener's external host name and Service name, plus the host name of a brand's online bank site when the site is on. cert-manager issues no CDR certificate: the Register issues them.

Without an issuer, create a `kubernetes.io/tls` Secret named as in the table above for the Register, each brand and each data recipient brand, with the same DNS names.

When the public certificates come from a private CA, set `publicTLS.rootSecret` to a Secret that holds only that CA's certificate in the key `ca.crt`. The Register and each brand then trust that root instead of the system roots, for example when a brand calls the Register at `https://register:8081`. Do not use the CA's own Secret: each pod mounts the whole Secret, including its key. For example, with a namespaced cert-manager CA:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata: {name: selfsigned}
spec: {selfSigned: {}}
---
apiVersion: cert-manager.io/v1
kind: Certificate
metadata: {name: public-root-ca}
spec:
  isCA: true
  commonName: cdr-lab public root
  secretName: public-root-ca
  privateKey: {algorithm: ECDSA, size: 256}
  issuerRef: {name: selfsigned, kind: Issuer}
---
apiVersion: cert-manager.io/v1
kind: Issuer
metadata: {name: lab-ca}
spec: {ca: {secretName: public-root-ca}}
```

```sh
kubectl create secret generic public-root \
  --from-literal=ca.crt="$(kubectl get secret public-root-ca -o jsonpath='{.data.ca\.crt}' | base64 -d)"
```

## PostgreSQL with CloudNativePG

Use a [CloudNativePG](https://cloudnative-pg.io) cluster in the namespace, with a managed role for each user and a `Database` for each service. Declare the roles `register_app`, `dataholder_app` and `datarecipient_app` (`login: false`) as managed roles too, and list them in `inRoles` of the service users: CloudNativePG does not retry a grant when the role did not exist, and the migrations accept an existing role. Add one pair of users, Secrets and a `Database` for each brand and each data recipient brand in the release:

```yaml
apiVersion: postgresql.cnpg.io/v1
kind: Cluster
metadata: {name: pg}
spec:
  instances: 1
  storage: {size: 1Gi}
  managed:
    roles:
      - {name: register_app, ensure: present, login: false}
      - {name: dataholder_app, ensure: present, login: false}
      - {name: datarecipient_app, ensure: present, login: false}
      - {name: register_owner, ensure: present, login: true, createrole: true, passwordSecret: {name: register-owner}}
      - {name: register, ensure: present, login: true, inRoles: [register_app], passwordSecret: {name: register-service}}
      - {name: wattle_bank_owner, ensure: present, login: true, createrole: true, passwordSecret: {name: wattle-bank-owner}}
      - {name: wattle_bank, ensure: present, login: true, inRoles: [dataholder_app], passwordSecret: {name: wattle-bank-service}}
---
apiVersion: postgresql.cnpg.io/v1
kind: Database
metadata: {name: register}
spec: {name: register, owner: register_owner, cluster: {name: pg}}
---
apiVersion: postgresql.cnpg.io/v1
kind: Database
metadata: {name: wattle-bank}
spec: {name: wattle_bank, owner: wattle_bank_owner, cluster: {name: pg}}
```

```sh
for user in register-owner:register_owner register-service:register \
  wattle-bank-owner:wattle_bank_owner wattle-bank-service:wattle_bank; do
  kubectl create secret generic "${user%%:*}" --type=kubernetes.io/basic-auth \
    --from-literal=username="${user#*:}" --from-literal=password="$(openssl rand -hex 16)"
done
```

The values' host is the cluster's read-write Service, `pg-rw`. CloudNativePG serves TLS, so the default `database.sslMode` of `require` works.

## Host names and base URIs

Each TLS listener has an external host name and a port: the public and mTLS listeners of the Register and of each brand, a brand's online bank site when it is on, and each data recipient brand's web app. Without a host name, a listener uses its Service name and port, for example `https://wattle-bank:8083`. With a host name but no port, the port is 443 and the base URI has no port, for example `https://mtls.wattle.lab.example`. The Register records' base URIs, the data holder and data recipient settings, the certificates and the Host allowlists all derive from these values. The web app's base URI is also the start of each link in the data recipient's emails, so set a host name that the lab users' browsers can reach.

The brands always call the Register at `https://register:8081`. The CRL URL in each CDR certificate is `http://<public host of the Register>/crl/cdr-intermediate.crl`, or `http://register:8080/crl/cdr-intermediate.crl` without a host name. Each pod and each client must be able to reach it.

## Routes

The routes are off by default, and the chart then creates only ClusterIP Services. With `routes.enabled`, each TLS listener must have a host name, and the chart creates:

- one TLSRoute for each TLS listener, with its host name, for the parent Gateways in `routes.tls.parentRefs`. The Gateway listener must have `tls.mode: Passthrough`, because the services terminate TLS and the mTLS listeners need the client certificate.
- one HTTPRoute for the exact path `/crl/cdr-intermediate.crl` on the public host name of the Register, for the parent Gateways in `routes.crl.parentRefs`, routed to the Register's internal listener.

The chart creates no Gateway, no Ingress and no other route to an internal listener. CI renders the routes and checks them against the Gateway API schemas, but runs no Gateway.

A Gateway with one listener on port 443 routes all TLSRoutes by SNI, because each listener has its own host name:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata: {name: lab, namespace: gateway}
spec:
  gatewayClassName: <class>
  listeners:
    - name: tls
      protocol: TLS
      port: 443
      hostname: "*.lab.example"
      tls: {mode: Passthrough}
      allowedRoutes: {namespaces: {from: All}, kinds: [{kind: TLSRoute}]}
    - name: http
      protocol: HTTP
      port: 80
      hostname: register.lab.example
      allowedRoutes: {namespaces: {from: All}, kinds: [{kind: HTTPRoute}]}
```

```yaml
routes:
  enabled: true
  tls: {parentRefs: [{name: lab, namespace: gateway, sectionName: tls}]}
  crl: {parentRefs: [{name: lab, namespace: gateway, sectionName: http}]}
register:
  public: {host: register.lab.example}
  secure: {host: mtls.register.lab.example}
brands:
  wattle-bank:
    public: {host: wattle.lab.example}
    secure: {host: mtls.wattle.lab.example}
recipientBrands:
  sorrel:
    webApp: {host: sorrel.lab.example}
    public: {host: cdr.sorrel.lab.example}
  basalt:
    webApp: {host: basalt.lab.example}
    public: {host: cdr.basalt.lab.example}
```

When the platform provides a separate port for each listener instead, set the Gateway listener's port in the values, for example `secure: {host: wattle.lab.example, port: 8443}`, and refer to that listener with `sectionName` or `port` in `routes.tls.parentRefs`. The base URI is then `https://wattle.lab.example:8443`.

With passthrough, the services see the Gateway's address as the client address ([production gaps](../../docs/production-gaps.md)).

## Operator access

The operator interface and the operator console are on each service's internal listener (port 8080), which has no route. Reach them with `kubectl port-forward`, so that Kubernetes RBAC controls who can reach them:

```sh
kubectl port-forward --namespace lab service/register 8080:8080
kubectl port-forward --namespace lab service/wattle-bank 8180:8080
```

A port-forward sends the Host header `localhost:<local port>`. Add it to the service's Host allowlist, for example `register.internal.allowedHosts: [localhost:8080]` and `brands.wattle-bank.internal.allowedHosts: [localhost:8180]`. Turn on a console with `register.console.enabled` or `brands.<brand>.console.enabled`. The operator interface's bearer token is in the token Secret.

This Role permits a port-forward in the namespace. Bind it to the operators only: anyone with it can use the operator interface and see all the invented consumer data.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata: {name: lab-operator, namespace: lab}
rules:
  - apiGroups: [""]
    resources: [pods, services]
    verbs: [get, list]
  - apiGroups: [""]
    resources: [pods/portforward]
    verbs: [create]
```

For a browser URL to a console, you can use [oauth2-proxy](https://oauth2-proxy.github.io/oauth2-proxy/configuration/overview) in the namespace with the upstream `http://register:8080/` (the Host header `register:8080` is in the allowlist), behind your own route with TLS. Use it for the console only. oauth2-proxy cannot send the static operator token, so the operator interface stays on port-forward.

## Upgrade

```sh
helm upgrade cdr-lab oci://ghcr.io/lukemundy/cdr-lab/charts/cdr-lab --version X.Y.Z \
  --namespace lab --values my-values.yaml --wait --timeout 10m
```

Each Job's name includes the release revision, for example `cdr-lab-ca-r2`. Each upgrade therefore runs the Jobs again, even when their image changes, and Helm deletes the earlier revision's Jobs. The Jobs change nothing when their Secrets are current, and the seed Jobs add only the new seed records. The Register and each brand run one pod, and an upgrade stops the old pod before it starts the new one. Data survives an upgrade only when the release notes say so: before version 1.0.0, a release can need a fresh deployment.

## Fresh deployment

A fresh deployment deletes all data and the mock CDR CA:

1. `helm uninstall cdr-lab --namespace lab`
2. Delete the Secrets that the Jobs created: `kubectl delete secret --namespace lab cdr-ca-intermediate cdr-ca-bundle <brand>-secure-tls... <data recipient brand>-client-tls...`
3. Create new, empty databases for the Register and each brand, with the same users.
4. Install the chart again. The seed Jobs add the participants and customers from the values.

## Verify a release

The release workflow on `main` signs the chart and each image with keyless cosign, and attests the chart's provenance. Verify the chart by the digest from the release notes, as for the [Register chart](../register/README.md#verify-a-release), with `charts/cdr-lab` as the chart name, and verify each of the three images that it deploys.

`ci/test-values.yaml` holds the values that the tests and `mise run lint:chart` render, and `ci/lint-values.yaml` turns on each optional part for `lint:chart`. Do not use either for a deployment.
