# Data holder developers

This guide is for a team that develops data holder software and uses the lab as the CDR Register. It covers the Register side only: onboarding your data holder brand, its server certificate, and the Register APIs your software calls.

The lab's mock data recipient lists each active banking brand on the Register ([DR-0719](../../services/datarecipient/design/participation.md#dr-0719)). After you add your data holder as a participant, it appears in the recipient's bank list at the next Register refresh (`REGISTER_CACHE_INTERVAL`). You can also use your own test client, with the client certificate of a software product that you add as described in the [ADR developers guide](adr-developers.md).

The commands use the compose lab ([install guide](install.md)). They run in the lab directory. The Register operator interface is at `http://localhost:8080` with the token `lab-operator-token`. For a cluster deployment, see [a cluster deployment](#a-cluster-deployment).

## Onboard your data holder brand

Onboarding takes two commands: add the participant records, then obtain your brand's server certificate ([cdrlab: the onboarding of a data holder brand](../../cli/cdrlab/design/onboarding.md#cli-0191)).

1. Write a participant load file with your legal entity and its brand. The format is the same as the Register's seed file ([`services/register/seed/example.json`](../../services/register/seed/example.json)). The base URIs are the URLs of your software, for example on the host. Use invented data only:

   ```json
   {"dataHolders": [{
     "legalEntityId": "3d836f62-0fe0-4e7d-9d36-eee05bd8c827",
     "legalEntityName": "Example Mutual Limited",
     "logoUri": "https://mutual.example/logo.svg",
     "status": "ACTIVE",
     "dataHolderBrands": [{
       "dataHolderBrandId": "6862797b-9bef-48fe-b3ac-61d03044063b",
       "brandName": "Example Mutual",
       "industries": ["banking"],
       "logoUri": "https://mutual.example/logo.svg",
       "status": "ACTIVE",
       "endpointDetail": {
         "version": "v1",
         "publicBaseUri": "https://localhost:9443",
         "productBaseUri": "https://localhost:9443",
         "resourceBaseUri": "https://localhost:9444",
         "infosecBaseUri": "https://localhost:9443",
         "websiteUri": "https://mutual.example"
       },
       "jwksEndpoint": "https://localhost:9443/jwks"
     }]
   }]}
   ```

2. Add the records. The command adds each record the Register does not have, and changes no existing record ([Register: the participant load](../../services/register/design/operator-interface.md#reg-1531)):

   ```sh
   export REGISTER_OPERATOR_TOKEN=lab-operator-token
   ./cdrlab participants add -register-url http://localhost:8080 -file example-mutual.json
   ```

3. Get the CDR server certificate for your brand's mTLS listener. The Register issues it from a CSR, and the key stays on your host:

   ```sh
   mkdir -p mutual
   ./cdrlab cert issue -register-url http://localhost:8080 -kind server \
     -legal-entity-id 3d836f62-0fe0-4e7d-9d36-eee05bd8c827 -brand-id 6862797b-9bef-48fe-b3ac-61d03044063b \
     -cn localhost -o "Example Mutual Limited" -dns localhost -cert mutual/secure.crt -key mutual/secure.key
   ```

   Run the same command again before the certificate expires. It issues a new certificate only within the renewal window ([cdrlab: a renewal window of 30 days](../../cli/cdrlab/design/certificates.md#cli-0101)).

Your brand is now in the Register APIs:

```sh
http --verify .lab/pki/public/root.crt https://localhost:8081/cdr-register/v1/banking/data-holders/brands/summary x-v:2 |
  jq '.data[] | select(.brandName == "Example Mutual")'
```

To change or remove a record, use the Register's operator console (`http://localhost:8080`) or make a new lab. A load never changes an existing record.

## The trust of your software

- Your mTLS listener trusts the CDR CA bundle `.lab/pki/cdr/ca-bundle.pem` for client certificates, and serves `mutual/secure.crt`.
- The CDR CA's certificates carry the Register's CRL URL. From the host, the CRL is at `http://localhost:8080/crl/cdr-intermediate.crl`.
- Your software trusts the public root `.lab/pki/public/root.crt` for TLS to the Register's public APIs.

## The Register APIs that a data holder calls

The Register's public APIs need no authentication. They are at `https://localhost:8081` from the host and at `https://register:8081` from a container on the compose network. The [Register APIs specification](../../services/register/design/register-apis.md) lists the versions and rules:

```sh
root=.lab/pki/public/root.crt
http --verify $root https://localhost:8081/cdr-register/v1/all/data-recipients x-v:4
http --verify $root https://localhost:8081/cdr-register/v1/all/data-recipients/status x-v:3
http --verify $root https://localhost:8081/cdr-register/v1/all/data-recipients/brands/software-products/status x-v:3
http --verify $root https://localhost:8081/cdr-register/v1/jwks
```

Your software uses the JWKS to verify a registration's software statement assertion (SSA) ([Register: the SSA](../../services/register/design/software-statement-assertion.md#reg-0401)).

## A cluster deployment

In a cluster deployment, reach the Register operator interface with `kubectl port-forward`, and add `localhost:8080` to its Host allowlist ([operator access](../../charts/cdr-lab/README.md#operator-access)). Then run the same commands, with the token from the operator token Secret. Read the CA bundle and the public root from their Secrets:

```sh
kubectl port-forward --namespace lab service/register 8080:8080 &
export REGISTER_OPERATOR_TOKEN=$(kubectl get secret --namespace lab lab-operator-token -o jsonpath='{.data.token}' | base64 -d)
kubectl get secret --namespace lab cdr-ca-bundle -o jsonpath='{.data.ca\.crt}' | base64 -d > ca-bundle.pem
```

Your brand's base URIs must then be URLs that clients in the cluster can reach.
