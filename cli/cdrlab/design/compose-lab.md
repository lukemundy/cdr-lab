# cdrlab: Compose lab

This area covers starting, stopping and resetting the compose lab with `cdrlab`, in the source mode and the release mode.

## Compose lab

`cdrlab up` has a source mode for a repository checkout and a release mode for a host without a checkout ([ADR 0038][adr-0038]).

- <a id="cli-0134"></a>**CLI-0134** The lab directory is the current directory. An input can set a different directory. ([Judgement: the current directory as the lab directory](#cli-0173))
- <a id="cli-0135"></a>**CLI-0135** The compose lab's CAs and certificates are in `.lab/pki` in the lab directory. ([Judgement: the current directory as the lab directory](#cli-0173))
- <a id="cli-0136"></a>**CLI-0136** `cdrlab` runs Docker Compose as `docker compose`. When the environment variable `CDRLAB_COMPOSE` is set, `cdrlab` runs that command instead, for example `docker-compose`. ([Judgement: the Compose command from the environment](#cli-0174))
- <a id="cli-0137"></a>**CLI-0137** An input selects the source mode. In the source mode, `cdrlab up` uses the lab directory's compose project, and Compose builds the images. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0138"></a>**CLI-0138** In the source mode, an input makes Compose use the existing images without a build, for example the images that CI loads. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0139"></a>**CLI-0139** The binary contains the compose project for its commit: the compose file, the certificate list, the seed file of the Register and the lab PostgreSQL's set-up SQL files. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0140"></a>**CLI-0140** In the release mode, `cdrlab up` writes the binary's compose project into the lab directory and records the binary's version there. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0141"></a>**CLI-0141** In the release mode, Compose pulls each service's image from `ghcr.io/lukemundy/cdr-lab/<service>`, tagged with the binary's version. ([release: the version tag of each image](../../../tools/release/DESIGN.md#rls-0030); [Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0142"></a>**CLI-0142** In the release mode, one input sets a different image repository prefix and another sets a different image tag, for example `ghcr.io/lukemundy/cdr-lab/rehearsal` and `rehearsal-<run ID>`. ([release: the images of a rehearsal](../../../tools/release/DESIGN.md#rls-0014))
- <a id="cli-0143"></a>**CLI-0143** When the binary's version is not a [release version](../../../tools/release/DESIGN.md#rls-0004) and no input sets an image tag, the release mode changes nothing and fails. The error tells the user to use the source mode or a release binary. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0144"></a>**CLI-0144** When the lab directory contains a file of the binary's compose project but no `cdrlab` version record, the release mode changes nothing and fails. Examples are a lab directory that is a repository checkout, or one with a user's seed file at the project's seed file path. ([Judgement: the release mode changes only a lab of its own version](#cli-0175))
- <a id="cli-0145"></a>**CLI-0145** When the lab directory's version record differs from the binary's version, the release mode changes nothing and fails. The error shows both versions and tells the user to run `cdrlab reset`. ([Judgement: the release mode changes only a lab of its own version](#cli-0175))

## Start of the compose lab

- <a id="cli-0146"></a>**CLI-0146** `cdrlab up` runs these steps in sequence and stops at the first step that fails. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
  1. In the release mode, it writes the compose project.
  2. It runs [the CA set-up](certificates.md#cli-0119), with `.lab/pki` as the output.
  3. It runs [the public certificate command](certificates.md#cli-0130) for each public TLS certificate in the certificate list.
  4. It starts the Register and the services that the Register depends on, and waits until the Register is healthy.
  5. It runs [the certificate command](certificates.md#cli-0030), with files as the output, for each CDR certificate in the certificate list.
  6. It starts the other services and waits until each is healthy or has completed.
- <a id="cli-0147"></a>**CLI-0147** The certificate list holds the URL of the Register operator interface as seen from the host, and the operator token. For each certificate, it holds the inputs for its command and its files. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0193"></a>**CLI-0193** The certificate list is the JSON file `lab/certificates.json` of the compose project. When a path in the list is outside the lab directory, `cdrlab up` changes nothing and fails. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0194"></a>**CLI-0194** The keys of each CDR certificate in the list are the flag names of [the certificate command](certificates.md#cli-0030), so that a different tool can pass the entries to that command. For example, the key `legal-entity-id` maps to `-legal-entity-id`. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0148"></a>**CLI-0148** `cdrlab up` obtains every certificate in the certificate list, even for a service it does not start, such as the three other preset brands and `basalt`. ([Judgement: each certificate of the list at each start](#cli-0176))
- <a id="cli-0149"></a>**CLI-0149** Any user can read every key file in the certificate list. ([PKI: lab keys that any user can read](../../../pki/DESIGN.md#pki-0077))
- <a id="cli-0150"></a>**CLI-0150** When the inputs name services, `cdrlab up` starts only those services and their dependencies in step 6. ([Compose: up][compose-up])
- <a id="cli-0151"></a>**CLI-0151** An input starts the three other preset brands as well (the compose profile `all-banks`). ([Judgement: one preset brand by default](../../../services/dataholder/design/deployment.md#dh-1360))
- <a id="cli-0195"></a>**CLI-0195** An input starts the other preset data recipient brand as well (the compose profile `all-recipients`). An input can turn on both profiles. ([Judgement: the name `all-recipients` for the profile](../../../services/datarecipient/design/deployment.md#dr-0653))
- <a id="cli-0152"></a>**CLI-0152** `cdrlab up` starts the telemetry backend, unless an input turns it off. With telemetry off, the services export no telemetry. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0153"></a>**CLI-0153** When the wait in step 4 or step 6 takes more than 60 seconds, `cdrlab up` fails and the error names each unhealthy service. An input can set a different time. ([Compose: up][compose-up])

## Stop and reset of the compose lab

- <a id="cli-0154"></a>**CLI-0154** `cdrlab down` stops and removes the containers of every compose profile. It keeps the volumes and `.lab/pki`. ([Judgement: the compose lab from a compose project in the binary (ADR 0038)][adr-0038])
- <a id="cli-0155"></a>**CLI-0155** `cdrlab reset` stops and removes the containers and volumes of every compose profile, and deletes `.lab/pki`. ([PKI: a lab reset deletes the CAs and the Register database](../../../pki/DESIGN.md#pki-0065))
- <a id="cli-0156"></a>**CLI-0156** In the release mode, `cdrlab reset` also deletes the compose project and the version record that `cdrlab up` wrote, and no other file. ([Judgement: the release mode changes only a lab of its own version](#cli-0175))
- <a id="cli-0157"></a>**CLI-0157** When the lab directory contains no lab, `cdrlab down` and `cdrlab reset` change nothing and exit with status 0. ([Judgement: the CA set-up changes no CA that exists](certificates.md#cli-0100))

## Judgements

### <a id="cli-0173"></a>CLI-0173 The current directory as the lab directory

- Kind: choice
- Basis: Step 3.2. Compose finds the compose file in the current directory ([Compose: `docker compose`][compose-cli]). The mise tasks run in the root of the repository.
- Reason: The same rule then yields the checkout root in the source mode and the user's own directory in the release mode. A fixed user directory would differ on each operating system.

### <a id="cli-0174"></a>CLI-0174 The Compose command from the environment

- Kind: choice
- Basis: Step 3.2. Docker installs Compose as the plugin `docker compose` ([Docker: install Compose][compose-install]). `mise.toml` pins the program `docker-compose`, and a Podman host uses it with Podman's Docker API.
- Reason: A host with only Docker needs no setting. A developer gets the pinned version through one variable, which mise sets.

### <a id="cli-0175"></a>CLI-0175 The release mode changes only a lab of its own version

- Kind: choice
- Basis: Step 3.3. A release makes no promise about a deployment's data while the major version is 0 ([ADR 0027][adr-0027]).
- Reason: Images of a different version can fail on the lab's data, and the cause is then unclear. A refusal with a clear error costs a reset, and the lab data has no value. The record also prevents overwriting a checkout or another compose project. The check covers every project file, not only the compose file, because the release mode must never overwrite a file it did not write.

### <a id="cli-0176"></a>CLI-0176 Each certificate of the list at each start

- Kind: choice
- Basis: Step 3.3. A start with a compose profile can follow an earlier start without one.
- Reason: Then every service has its certificate when a later start turns on its profile. Each start also renews every certificate within its renewal window, so a lab that stays up for more than 13 months renews at its next start.

[adr-0027]: ../../../docs/adr/0027-release-all-artifacts-with-one-version-from-a-manual-workflow-on-main.md
[adr-0038]: ../../../docs/adr/0038-run-the-compose-lab-with-cdrlab-from-a-compose-project-in-the-binary-and-issue-its-cdr-certificates-from-the-host.md
[compose-cli]: https://docs.docker.com/reference/cli/docker/compose/
[compose-install]: https://docs.docker.com/compose/install/
[compose-up]: https://docs.docker.com/reference/cli/docker/compose/up/
