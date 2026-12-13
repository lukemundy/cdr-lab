# cdrlab: Certificates

This area covers setting up the mock CDR CA and the mock public CA, the CDR certificates `cdrlab` obtains through the Register, and the public TLS certificates it issues.

## CA set-up

- <a id="cli-0010"></a>**CLI-0010** When the output is Secrets, the CA set-up creates the mock CDR CA and writes two Secrets: the intermediate Secret and the CDR CA bundle Secret. The command takes the name of each Secret. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="cli-0011"></a>**CLI-0011** The CA set-up creates each CA with the CA library's profiles, and each CA key is an RSA 4096 key. ([CA library: one root CA and one issuing intermediate CA](../../../pkg/ca/DESIGN.md#ca-0001); [CA library: a public CA that is separate from the CDR CA](../../../pkg/ca/DESIGN.md#ca-0009); [PKI: the CA keys](../../../pki/DESIGN.md#pki-0003))
- <a id="cli-0012"></a>**CLI-0012** The intermediate Secret has the type `kubernetes.io/tls`. `tls.crt` holds the intermediate certificate and `tls.key` holds the intermediate key. ([Kubernetes: TLS Secrets][k8s-tls-secret])
- <a id="cli-0013"></a>**CLI-0013** The CDR CA bundle Secret holds the CDR CA bundle in the key `ca.crt`: the intermediate certificate and then the root certificate, in PEM. ([relying parties trust the CDR CA bundle](../../../pki/DESIGN.md#pki-0013))
- <a id="cli-0014"></a>**CLI-0014** When both Secrets exist, the CA set-up changes nothing and exits with status 0. ([Judgement: the CA set-up changes no CA that exists](#cli-0100))
- <a id="cli-0015"></a>**CLI-0015** When only one of the two Secrets exists, the CA set-up changes nothing and fails. The error names the absent Secret. ([Judgement: the CA set-up changes no CA that exists](#cli-0100))
- <a id="cli-0016"></a>**CLI-0016** Security: the CA set-up writes the root key of the mock CDR CA to 0 Secrets and 0 files. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
- <a id="cli-0017"></a>**CLI-0017** When the CA set-up writes the first Secret and then fails to write the second, it deletes the first, so a failed run leaves neither Secret. ([Judgement: the CA set-up changes no CA that exists](#cli-0100))
- <a id="cli-0119"></a>**CLI-0119** When the output is a directory, the CA set-up creates the mock CDR CA and the mock public CA, and writes these files in the directory. ([PKI: only the owner reads a root key](../../../pki/DESIGN.md#pki-0073); [PKI: the deployment sets who reads the intermediate key](../../../pki/DESIGN.md#pki-0074))
  - `cdr/root.crt`, `cdr/intermediate.crt`, `cdr/ca-bundle.pem` and `public/root.crt`, which any user can read
  - `cdr/intermediate.key`, which any user can read
  - `public/root.key`, which only the owner can read
- <a id="cli-0120"></a>**CLI-0120** `cdr/ca-bundle.pem` is the CDR CA bundle: the intermediate certificate and then the root certificate, in PEM. ([relying parties trust the CDR CA bundle](../../../pki/DESIGN.md#pki-0013))
- <a id="cli-0121"></a>**CLI-0121** When every file in the directory exists, the CA set-up changes nothing and exits with status 0. ([Judgement: the CA set-up changes no CA that exists](#cli-0100))
- <a id="cli-0122"></a>**CLI-0122** When only some of the directory's files exist, the CA set-up changes nothing and fails. The error names an absent file. ([Judgement: the CA set-up changes no CA that exists](#cli-0100))
- <a id="cli-0123"></a>**CLI-0123** When a file write fails, the CA set-up deletes every file it wrote in that run. ([Judgement: the CA set-up changes no CA that exists](#cli-0100))

## CDR certificate

- <a id="cli-0030"></a>**CLI-0030** The certificate command obtains a CDR certificate through the Register issue path and writes it to the output, a Secret or files. ([Judgement: CDR certificates from the Register (ADR 0032)][adr-0032])
  - a server certificate for a data holder brand, [through its issue path](../../../services/register/design/certificate-management.md#reg-0634)
  - a client certificate for a software product, [through its issue path](../../../services/register/design/certificate-management.md#reg-0632)
- <a id="cli-0031"></a>**CLI-0031** The command takes these inputs. ([Register: certificate management](../../../services/register/design/certificate-management.md#reg-0600))
  - the URL of the Register operator interface, and the operator token
  - the certificate kind, and the identifiers of the legal entity and of the brand or software product
  - the subject's CN and O
  - for a server certificate, the DNS names
  - the output: the Secret name, or the certificate file and the key file
- <a id="cli-0032"></a>**CLI-0032** The command creates a new RSA 2048 key and a CSR with [the CA library's CSR profile](../../../pkg/ca/DESIGN.md#ca-0010). ([CDS: Certificate Signing Request Profile][cds-csr-profile])
- <a id="cli-0033"></a>**CLI-0033** Security: the command sends the CSR only, never the private key. ([Register: no private key](../../../services/register/design/certificate-management.md#reg-0603))
- <a id="cli-0034"></a>**CLI-0034** When the output is a Secret, it has the type `kubernetes.io/tls`. ([Kubernetes: TLS Secrets][k8s-tls-secret])
  - `tls.crt`: the certificate chain from the issue response
  - `tls.key`: the private key
  - `ca.crt`: the CDR CA bundle from the Register
- <a id="cli-0035"></a>**CLI-0035** When the output holds a certificate that meets every one of these conditions, the command changes nothing and exits with status 0. ([Judgement: a renewal window of 30 days](#cli-0101))
  - It expires more than the renewal window after the run time.
  - It chains to the Register's CDR CA bundle.
  - It has the subject and DNS names from the inputs.
  - Its key matches the output's key.
- <a id="cli-0036"></a>**CLI-0036** The renewal window is 30 days. An input can set a different window. ([Judgement: a renewal window of 30 days](#cli-0101))
- <a id="cli-0037"></a>**CLI-0037** Integrity: when the issue fails, for example because the Register is not ready or refuses the CSR, the command fails and does not change the output. ([Judgement: a renewal window of 30 days](#cli-0101))
- <a id="cli-0038"></a>**CLI-0038** When the Register refuses the CSR, the error shows the response's status and `detail`. ([RFC 9457][rfc9457])
- <a id="cli-0039"></a>**CLI-0039** The command does not revoke the certificate it replaces. ([Judgement: no revocation of a replaced certificate](#cli-0102))
- <a id="cli-0124"></a>**CLI-0124** When the output is files, the command writes the issue response's certificate chain to the certificate file and the private key to the key file, in PEM. ([RFC 8555, section 9.1][rfc8555-chain]; [RFC 7468][rfc7468])
- <a id="cli-0125"></a>**CLI-0125** Only the owner can read a key file the command writes, unless an input permits any user to read it. ([Judgement: a key file for the owner only, by default](#cli-0171))
- <a id="cli-0126"></a>**CLI-0126** Integrity: the command replaces each file as one unit, so a reader gets either the earlier file or the new file, never a partial file. ([reloading a certificate file](../../../pkg/cds/DESIGN.md#cdsl-0089))
- <a id="cli-0127"></a>**CLI-0127** When an input supplies a CSR file, the command sends that CSR and writes only the certificate file. It takes the subject and DNS names from the CSR. ([Judgement: certificates issued from a lab user's CSR](#cli-0172))
- <a id="cli-0128"></a>**CLI-0128** When an input supplies a CSR file together with a subject, a DNS name or a key file, the command fails. ([Judgement: certificates issued from a lab user's CSR](#cli-0172))
- <a id="cli-0129"></a>**CLI-0129** With a CSR file, the key in [the renewal check](#cli-0035) is the CSR's public key. ([Judgement: certificates issued from a lab user's CSR](#cli-0172))

## Public TLS certificate

- <a id="cli-0130"></a>**CLI-0130** The public certificate command issues a TLS server certificate from the mock public CA in the input directory, for the DNS names in the input. The first DNS name is the CN. ([CA library: the profile of a public TLS server certificate](../../../pkg/ca/DESIGN.md#ca-0038); [CA library: the subject of a public TLS server certificate](../../../pkg/ca/DESIGN.md#ca-0039))
- <a id="cli-0131"></a>**CLI-0131** The command creates a new RSA 2048 key, and writes the certificate file and the key file under the rules for [CDR certificate files](#cli-0124). ([Judgement: public TLS certificates from the public CA files](#cli-0170))
- <a id="cli-0132"></a>**CLI-0132** When the certificate file holds a certificate that meets every one of these conditions, the command changes nothing and exits with status 0. ([Judgement: a renewal window of 30 days](#cli-0101))
  - It expires more than the renewal window after the run time.
  - It chains to the directory's public root certificate.
  - It has the DNS names from the inputs.
  - Its key matches the key file.
- <a id="cli-0133"></a>**CLI-0133** The command makes 0 network calls. ([Judgement: public TLS certificates from the public CA files](#cli-0170))

## Judgements

### <a id="cli-0100"></a>CLI-0100 The CA set-up changes no CA that exists

- Kind: choice
- Basis: Step 3.3. Every certificate the Register issued chains to the intermediate, and the Register holds that intermediate's revocations ([PKI: the Register keeps the only list of revocations](../../../pki/DESIGN.md#pki-0050)).
- Reason: A new CA under a running Register makes every issued certificate fail. One Secret or file without the other is a broken state, and a fresh deployment is the simplest fix.

### <a id="cli-0101"></a>CLI-0101 A renewal window of 30 days

- Kind: choice
- Basis: Step 3.3. A CDR certificate is valid for 13 months ([CA library: the validity of a CDR certificate](../../../pkg/ca/DESIGN.md#ca-0026)). The CDS gives no renewal time.
- Reason: A daily run then has 30 tries before a certificate expires, and the old certificate stays in use after a failed try. Renewal also happens when the CA or the names change, so changed values take effect at the next run.

### <a id="cli-0102"></a>CLI-0102 No revocation of a replaced certificate

- Kind: choice
- Basis: Step 3.3. The CDS permits a renewal with the same subject ([CA library: no check of a unique subject DN](../../../pkg/ca/DESIGN.md#ca-0037)). A replaced lab certificate is not compromised.
- Reason: Its key exists only in the output, which the command overwrites. Revocation would add a call that can fail after a successful renewal.

### <a id="cli-0170"></a>CLI-0170 Public TLS certificates from the public CA files

- Kind: choice
- Basis: Step 3.3. The Register is not a public CA ([Judgement: no server certificate for a data recipient](../../../services/register/design/certificate-management.md#reg-0647)), and the public CA is separate from the CDR CA ([CA library: a public CA that is separate from the CDR CA](../../../pkg/ca/DESIGN.md#ca-0009)).
- Reason: The public root key exists only in the lab directory, so the host issues the compose lab's public TLS certificates. A cluster deployment gets them from cert-manager.

### <a id="cli-0171"></a>CLI-0171 A key file for the owner only, by default

- Kind: choice
- Basis: Step 3.2. [CWE-732][cwe-732] lists an overly broad permission on a critical resource as a weakness. The compose lab's containers read the keys as a different user ([Judgement: lab keys that any user can read](../../../pki/DESIGN.md#pki-0095)).
- Reason: The default must suit every deployment, so it is the narrow permission. `cdrlab up` applies the wider permission for the compose lab only.

### <a id="cli-0172"></a>CLI-0172 Certificates issued from a lab user's CSR

- Kind: choice
- Basis: Step 3.1. A participant supplies a CSR, and the CA never receives its private key ([Register: no private key](../../../services/register/design/certificate-management.md#reg-0603)).
- Reason: A lab user can test software that generates its own key. The Register checks the names, so the command sends the CSR unchanged.

[adr-0032]: ../../../docs/adr/0032-issue-each-cdr-certificate-of-a-deployment-through-the-register-and-renew-it-with-no-manual-step.md
[cds-csr-profile]: https://consumerdatastandardsaustralia.github.io/standards-archives/standards-1.36.0/#certificate-signing-request-profile
[cwe-732]: https://cwe.mitre.org/data/definitions/732.html
[k8s-tls-secret]: https://kubernetes.io/docs/concepts/configuration/secret/#tls-secrets
[rfc7468]: https://www.rfc-editor.org/rfc/rfc7468
[rfc8555-chain]: https://www.rfc-editor.org/rfc/rfc8555#section-9.1
[rfc9457]: https://www.rfc-editor.org/rfc/rfc9457
