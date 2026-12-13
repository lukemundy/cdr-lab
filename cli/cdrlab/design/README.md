# cdrlab

`cdrlab` is the one CLI of the lab ([ADR 0035][adr-0035]). It creates the mock CDR CA and the mock public CA, obtains CDR certificates through the Register, issues public TLS certificates, starts, stops and resets the compose lab, and adds participants and customers to a running lab. The Jobs of a [cluster deployment](../../../docs/spec/glossary.md#cluster-deployment) run its commands and write Kubernetes Secrets. A lab user on a host runs them and gets files. This specification also covers the `cdrlab` image.

## Context

```mermaid
flowchart LR
  labuser["Lab user<br>[Person]"]
  job["Job of the umbrella chart<br>[External system]"]
  cdrlab["cdrlab<br>[System]"]
  k8s["Kubernetes API<br>[External system]"]
  register["Mock CDR Register<br>[External system]"]
  dataholder["Mock data holder<br>[External system]"]
  compose["Docker Compose<br>[External system]"]

  labuser -- "Runs a command<br>CLI" --> cdrlab
  job -- "Runs a command<br>Container" --> cdrlab
  cdrlab -- "Reads and writes Secrets<br>HTTPS" --> k8s
  cdrlab -- "Sends a CSR, receives the certificate and the CDR CA bundle<br>HTTP, operator interface" --> register
  cdrlab -- "Adds participants<br>HTTP, operator interface" --> register
  cdrlab -- "Adds customers<br>HTTP, operator interface" --> dataholder
  cdrlab -- "Starts, stops and resets the compose lab<br>Process" --> compose

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class labuser person
  class cdrlab system
  class job,k8s,register,dataholder,compose external
```

## Areas

| Area | File | Summary |
|---|---|---|
| Commands | [commands.md](commands.md) | The commands, the version, Kubernetes access and the `cdrlab` image. |
| Certificates | [certificates.md](certificates.md) | CA set-up, CDR certificates through the Register and public TLS certificates. |
| Compose lab | [compose-lab.md](compose-lab.md) | Starting, stopping and resetting the compose lab, in the source mode and the release mode. |
| Onboarding | [onboarding.md](onboarding.md) | Adding participants to the Register and customers to a data holder brand, through their operator interfaces. |
| Non-functional requirements | [non-functional-requirements.md](non-functional-requirements.md) | Security, telemetry, integrity and portability of all commands. |

## Library specifications

| Library | Specification |
|---|---|
| `pkg/ca` | [CA library](../../../pkg/ca/DESIGN.md) |
| `pkg/platform/buildinfo` | None. |

## Goals

- Commands that create the mock CDR CA and a cluster deployment's CDR certificates, with no host step.
- The same commands, writing files, for the compose lab.
- Starting the compose lab from a release, on a host that has only Docker with Compose ([ADR 0038][adr-0038]).
- One image that the umbrella chart's Jobs run.
- Onboarding a software product, a data holder brand and test customers into a compose lab or a cluster deployment, through the operator interfaces ([ADR 0040][adr-0040]).
- The same files for onboarding and for the umbrella chart's seed data.

## Non-goals

- A cluster deployment's public TLS certificates. cert-manager or the lab user supplies them ([umbrella chart: public TLS certificates](../../../charts/cdr-lab/DESIGN.md#lab-0040)).
- Revoking a replaced certificate. It expires ([Judgement: no revocation of a replaced certificate](certificates.md#cli-0102)).
- The conformance suite and the OpenID conformance suite from a release. They run the Go tests in a checkout ([ADR 0038][adr-0038]).
- Two labs on one Docker host. The compose project has one name and fixed host ports.
- Changing or removing a participant or customer. The operator console or a fresh deployment does this ([Judgement: add-only loads of the operator interfaces (ADR 0040)][adr-0040]).
- A host that runs Windows without WSL 2 ([release: the platforms of the binaries](../../../tools/release/DESIGN.md#rls-0115)).

## Withdrawn

None.

[adr-0035]: ../../../docs/adr/0035-give-the-lab-one-cli-cdrlab-in-cli-with-an-image-that-follows-the-rules-of-a-service-image.md
[adr-0038]: ../../../docs/adr/0038-run-the-compose-lab-with-cdrlab-from-a-compose-project-in-the-binary-and-issue-its-cdr-certificates-from-the-host.md
[adr-0040]: ../../../docs/adr/0040-add-participants-and-customers-with-add-only-loads-of-the-operator-interfaces-from-cdrlab-and-from-the-umbrella-values.md
