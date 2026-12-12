# Release

A release assigns one version, `vX.Y.Z`, to the artifacts of one `main` commit. It promotes each service's tested image without a rebuild, packages the version's charts, builds the `cdrlab` binaries, signs and attests the artifacts, and publishes a GitHub Release with the release notes. A maintainer starts each release by hand. Each service's deployment area covers the publications from `main`.

## Context

```mermaid
flowchart LR
  maintainer["Maintainer<br>[Person]"]
  labuser["Lab user<br>[Person]"]
  release["Release<br>[System]"]
  github["GitHub<br>[External system]"]
  registry["Container registry ghcr.io<br>[External system]"]
  sigstore["Sigstore<br>[External system]"]

  maintainer -- "Starts a release of a commit<br>GitHub Actions" --> release
  release -- "Reads the CI result, writes the tag and the GitHub Release<br>HTTPS" --> github
  release -- "Tags the images, pushes the charts, stores signatures and attestations<br>HTTPS (OCI)" --> registry
  release -- "Obtains signing certificates, logs the signatures<br>HTTPS" --> sigstore
  labuser -- "Reads the release notes, downloads the CLI binaries<br>HTTPS" --> github
  labuser -- "Verifies and pulls the images and the charts<br>HTTPS (OCI)" --> registry

  classDef person fill:#08427b,color:#fff,stroke:#052e56
  classDef system fill:#1168bd,color:#fff,stroke:#0b4884
  classDef external fill:#999,color:#fff,stroke:#6b6b6b
  class maintainer,labuser person
  class release system
  class github,registry,sigstore external
```

## Library specifications

None.

## Goals

- One version for the images, charts and `cdrlab` binaries of one tested `main` commit.
- Release notes that tell a lab user what changed and whether an upgrade needs a fresh deployment.
- Signatures, provenance and an SBOM that a lab user can verify before deploying.

## Non-goals

- Publishing the images and charts from `main`. The deployment areas of the [Register](../../services/register/design/deployment.md), the [data holder](../../services/dataholder/design/deployment.md) and the [data recipient](../../services/datarecipient/design/deployment.md) cover it.
- A promise to keep data across an upgrade. While the major version is 0, a release makes none ([ADR 0027][adr-0027]).
- `service.version` in telemetry. It remains [the build's short commit ID](../../pkg/platform/telemetry/DESIGN.md#tele-0003).
- Package manager entries for `cdrlab`, such as Homebrew ([ADR 0039][adr-0039]).
- `cdrlab` binaries for Windows ([Judgement: binaries for Linux and macOS](#rls-0130)).

## Start and version

- <a id="rls-0001"></a>**RLS-0001** A maintainer starts a release by hand, for one `main` commit. CI never starts a release. ([GitHub Actions: `workflow_dispatch`][gha-workflow-dispatch]; [Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
- <a id="rls-0002"></a>**RLS-0002** When the commit is not in `main`'s first-parent history, the release refuses it. ([Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
- <a id="rls-0003"></a>**RLS-0003** The release pushes no commit to a branch. Its only change to the repository is the version's git tag. ([Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
- <a id="rls-0004"></a>**RLS-0004** The version is a SemVer 2.0.0 version with the prefix `v` and no prerelease or build metadata, for example `v0.3.1`. ([SemVer 2.0.0][semver]; [Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
- <a id="rls-0005"></a>**RLS-0005** The release calculates the version from the Conventional Commits after the earlier version tag, up to the release commit. ([Conventional Commits 1.0.0][conventional-commits]; [Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
  - A breaking change produces the next major version, or the next minor version while the major version is 0.
  - Without a breaking change, a `feat` commit produces the next minor version.
  - Without a breaking change or a `feat` commit, a `fix` commit produces the next patch version.
- <a id="rls-0006"></a>**RLS-0006** When the repository has no version tag, the version is `v0.1.0`. ([SemVer 2.0.0: FAQ][semver-faq-initial]; [Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
- <a id="rls-0007"></a>**RLS-0007** When no commit after the earlier version tag changes the version, for example because they are all `docs` commits, the release refuses the commit. ([Judgement: no release with the same version as the earlier release](#rls-0100))
- <a id="rls-0008"></a>**RLS-0008** When the version already has a git tag, the release refuses it. ([SemVer 2.0.0, item 3][semver]; [Judgement: a published version never changes](#rls-0101))
- <a id="rls-0009"></a>**RLS-0009** Every artifact of a release carries the release's version. ([Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
  - each service's image
  - each service's chart
  - the `cdrlab` image
  - the umbrella chart
  - the `cdrlab` binaries
- <a id="rls-0011"></a>**RLS-0011** Every rule in this specification for a service image also applies to the `cdrlab` image. For example, the release refuses a commit when the `cdrlab` image commit is not the last commit that changes an input of its image. ([Judgement: the image of the lab CLI (ADR 0035)][adr-0035])
- <a id="rls-0010"></a>**RLS-0010** Two releases never run at the same time. ([GitHub Actions: concurrency][gha-concurrency]; [Judgement: one release at a time](#rls-0102))

## Modes

- <a id="rls-0012"></a>**RLS-0012** A maintainer sets one mode for each run of the release: `check`, `rehearse` or `release`. ([Judgement: prove the release before the first version](#rls-0114))
- <a id="rls-0013"></a>**RLS-0013** In the mode `check`, the release runs all checks and writes the release notes. It pushes no artifact, signs and attests nothing, and creates no git tag or GitHub Release. ([Judgement: prove the release before the first version](#rls-0114))
- <a id="rls-0014"></a>**RLS-0014** In the mode `rehearse`, the release runs all checks and every step of the mode `release` up to the release notes, with these differences. ([Judgement: prove the release before the first version](#rls-0114))
  - Each service's image goes to `ghcr.io/lukemundy/cdr-lab/rehearsal/<service>`, tagged `rehearsal-<run ID>`.
  - Each chart goes to `oci://ghcr.io/lukemundy/cdr-lab/rehearsal/charts/<chart>`, with the version `0.0.0-rehearsal.<run ID>` and the `appVersion` `rehearsal-<run ID>`.
  - The `cdrlab` binaries have the version `rehearsal-<run ID>` and are artifacts of the workflow run.
  - The run ID is the workflow run's ID.
- <a id="rls-0015"></a>**RLS-0015** In the mode `rehearse`, the release creates no git tag or GitHub Release, and pushes nothing to a release's repositories. ([Judgement: prove the release before the first version](#rls-0114))

## Checks

- <a id="rls-0020"></a>**RLS-0020** When the release commit's CI run on `main` did not pass, the release refuses the commit. Examples are a failed run, a cancelled run, an incomplete run, or a commit with no run. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="rls-0021"></a>**RLS-0021** The [image commit](../../docs/spec/glossary.md#image-commit) of a service is the first commit that has an image of that service, searching `main`'s first-parent history backwards from the release commit. A commit has an image when the service's image carries its full commit ID as a tag. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="rls-0022"></a>**RLS-0022** For each service, when a commit after the image commit, up to the release commit, changes an input of the image, the release refuses the commit. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="rls-0023"></a>**RLS-0023** The release and CI's path filter read each service image's inputs from one file in the repository. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="rls-0024"></a>**RLS-0024** The release completes all checks in this group, and the version checks, before it tags or pushes an artifact. ([Judgement: the release fails closed](#rls-0103))
- <a id="rls-0025"></a>**RLS-0025** Integrity: when a release step fails, the version has 0 git tags and 0 published GitHub Releases. ([Judgement: the release fails closed](#rls-0103))
- <a id="rls-0026"></a>**RLS-0026** A release of the same commit after a failed release gets the same version and replaces every artifact the failed release pushed. ([Judgement: the release fails closed](#rls-0103))

## Images

- <a id="rls-0030"></a>**RLS-0030** For each service, the release adds the tag `vX.Y.Z` to the image commit's image. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="rls-0031"></a>**RLS-0031** The release builds no image. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="rls-0032"></a>**RLS-0032** Integrity: for each service, the digest of the tag `vX.Y.Z` equals the digest of the image commit's full commit ID tag. The release fails when the two digests differ. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])

## Charts

- <a id="rls-0040"></a>**RLS-0040** The release packages each service's chart and the umbrella chart from the release commit. The chart version is `X.Y.Z` without the `v`, and the `appVersion` is `vX.Y.Z`. For example, the chart for `v0.3.1` has the version `0.3.1`. ([Helm: charts and versioning][helm-chart-versions]; [Judgement: the chart version has no `v`](#rls-0104); [Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="rls-0041"></a>**RLS-0041** The release pushes each chart to the same OCI repository as the charts from `main`, `oci://ghcr.io/lukemundy/cdr-lab/charts/<chart>`. ([Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
- <a id="rls-0042"></a>**RLS-0042** When the values set no image tag, a release's chart deploys its service's image tagged `vX.Y.Z`. ([the Register chart's default image tag](../../services/register/design/deployment.md#reg-1514); [the data holder chart's default image tag](../../services/dataholder/design/deployment.md#dh-2646); [Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])
- <a id="rls-0043"></a>**RLS-0043** When the values set no image tag, a release's umbrella chart deploys each of its images with the tag `vX.Y.Z`. ([the umbrella chart's default image tags](../../charts/cdr-lab/DESIGN.md#lab-0085); [Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029])

## Signatures and attestations

- <a id="rls-0050"></a>**RLS-0050** The release signs the digest of every image and chart in the release with a keyless cosign signature. ([Sigstore: signing containers][sigstore-sign]; [Judgement: keyless cosign and GitHub artifact attestations (ADR 0031)][adr-0031])
- <a id="rls-0051"></a>**RLS-0051** Each signature's certificate identifies the repository's release workflow, run from `main`, with the GitHub Actions OIDC issuer. ([cosign: verify][cosign-verify]; [Judgement: keyless cosign and GitHub artifact attestations (ADR 0031)][adr-0031])
- <a id="rls-0052"></a>**RLS-0052** Every image in a release has a provenance attestation from GitHub artifact attestations, created by the CI run on `main` that built the image. ([GitHub: artifact attestations][gh-attestations]; [Judgement: the provenance comes from the build that made the artifact](#rls-0105))
- <a id="rls-0053"></a>**RLS-0053** Every chart in a release has a provenance attestation from GitHub artifact attestations, created by the release. ([GitHub: artifact attestations][gh-attestations]; [Judgement: the provenance comes from the build that made the artifact](#rls-0105))
- <a id="rls-0054"></a>**RLS-0054** Every image in a release has an SBOM attestation in SPDX JSON, created by the CI run on `main` that built the image. ([GitHub: use artifact attestations][gh-attestations-use]; [SPDX 2.3][spdx]; [Judgement: an SBOM in SPDX JSON](#rls-0106))
- <a id="rls-0055"></a>**RLS-0055** An image's SBOM lists the Go modules of the service binary. ([Judgement: the SBOM does not list the npm packages](#rls-0107))
- <a id="rls-0056"></a>**RLS-0056** Each attestation is stored with the repository's attestations and in the registry alongside the artifact. ([GitHub: use artifact attestations][gh-attestations-use]; [Judgement: the attestations also in the registry](#rls-0108))
- <a id="rls-0057"></a>**RLS-0057** Security: the repository and its secrets hold 0 private signing keys. ([Judgement: keyless cosign and GitHub artifact attestations (ADR 0031)][adr-0031])
- <a id="rls-0058"></a>**RLS-0058** Security: no job that runs for a pull request has permission to write packages, write attestations or obtain an OIDC token. ([GitHub Actions: permissions][gha-permissions]; [Judgement: keyless cosign and GitHub artifact attestations (ADR 0031)][adr-0031])

## CLI binaries

- <a id="rls-0115"></a>**RLS-0115** The release builds the `cdrlab` binary from the release commit for each of these platforms, without cgo. ([Go: environment variables][go-env]; [Judgement: binaries for Linux and macOS](#rls-0130); [Judgement: build the binaries in the release (ADR 0039)][adr-0039])
  - `linux/amd64`
  - `linux/arm64`
  - `darwin/amd64`
  - `darwin/arm64`
- <a id="rls-0116"></a>**RLS-0116** Each binary reports the release version and the release commit's full commit ID as [its version](../../cli/cdrlab/design/commands.md#cli-0114). ([Judgement: build the binaries in the release (ADR 0039)][adr-0039])
- <a id="rls-0117"></a>**RLS-0117** Each binary is in the archive `cdrlab-vX.Y.Z-<os>-<arch>.tar.gz`, for example `cdrlab-v0.3.1-linux-arm64.tar.gz`, together with the repository's `LICENSE` and `NOTICE` files and the licence notices of its third-party code. ([Judgement: licence notices in each image (ADR 0018)][adr-0018])
- <a id="rls-0118"></a>**RLS-0118** The release attaches each archive and the checksum file `cdrlab-vX.Y.Z-checksums.txt` to the GitHub Release. The checksum file lists the SHA-256 of each archive, in `sha256sum` format. ([GNU coreutils: sha256sum][sha256sum]; [Judgement: one signature for the checksum file](#rls-0131))
- <a id="rls-0119"></a>**RLS-0119** The release signs the checksum file with a keyless cosign signature that has [the identity of every signature](#rls-0051). It attaches the Sigstore bundle as `cdrlab-vX.Y.Z-checksums.txt.sigstore.json`. ([Sigstore: signing blobs][sigstore-sign-blob]; [Judgement: one signature for the checksum file](#rls-0131))
- <a id="rls-0120"></a>**RLS-0120** Every archive has a provenance attestation and an SBOM attestation in SPDX JSON from GitHub artifact attestations, created by the release. ([Judgement: the provenance comes from the build that made the artifact](#rls-0105); [Judgement: an SBOM in SPDX JSON](#rls-0106))
- <a id="rls-0121"></a>**RLS-0121** An archive's SBOM lists the Go modules of its binary. ([Judgement: an SBOM in SPDX JSON](#rls-0106))
- <a id="rls-0122"></a>**RLS-0122** `go install github.com/lukemundy/cdr-lab/cli/cdrlab/cmd/cdrlab@vX.Y.Z` builds the release's `cdrlab`. ([Go: go install][go-install]; [Judgement: build the binaries in the release (ADR 0039)][adr-0039])
- <a id="rls-0123"></a>**RLS-0123** The release notes include the commands that download a platform's archive and verify its checksum, the cosign signature of the checksum file and the archive's provenance attestation. They also include the `go install` command and the `cdrlab up` command. ([cosign: verify][cosign-verify]; [GitHub CLI: `gh attestation verify`][gh-attestation-verify]; [Judgement: build the binaries in the release (ADR 0039)][adr-0039])
- <a id="rls-0124"></a>**RLS-0124** In the modes `rehearse` and `release`, before the GitHub Release is published, the release runs `cdrlab up` in the release mode with the run's `linux/amd64` binary and the run's images. It runs in a directory without a repository checkout. ([Judgement: start the compose lab from the binary before the publication](#rls-0132))
- <a id="rls-0125"></a>**RLS-0125** When the run's compose lab does not become healthy, the release fails. ([Judgement: start the compose lab from the binary before the publication](#rls-0132); [Judgement: the release fails closed](#rls-0103))

## Release notes

- <a id="rls-0060"></a>**RLS-0060** The release publishes one GitHub Release for the version, with the git tag `vX.Y.Z` on the release commit. ([Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
- <a id="rls-0061"></a>**RLS-0061** After the GitHub Release is published, its git tag and assets cannot change. ([GitHub: immutable releases][gh-immutable-releases]; [Judgement: a published version never changes](#rls-0101))
- <a id="rls-0062"></a>**RLS-0062** The release notes exist only in the GitHub Release. The repository has no changelog file. ([Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
- <a id="rls-0063"></a>**RLS-0063** The release notes start with the section "Needs a fresh deployment", which every release has. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
- <a id="rls-0064"></a>**RLS-0064** When the diff from the earlier version tag to the release commit contains one of these changes, the section says the release needs a fresh deployment and lists the files. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
  - a migration file that the earlier version had is changed, renamed or deleted
  - an entry in an event golden file that the earlier version had is changed or removed
  - an event golden file that the earlier version had is deleted
- <a id="rls-0065"></a>**RLS-0065** A new migration file or a new event golden file entry does not make a release need a fresh deployment. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
- <a id="rls-0066"></a>**RLS-0066** When the release does not need a fresh deployment, the section says so. When the repository has no earlier version tag, the section says that the release is the first release. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
- <a id="rls-0067"></a>**RLS-0067** The release notes include the changelog: one line per Conventional Commit after the earlier version tag, up to the release commit. The lines are grouped by type, then by scope, and each breaking change is marked. ([Conventional Commits 1.0.0][conventional-commits]; [Judgement: one version from a manual workflow on main (ADR 0027)][adr-0027])
- <a id="rls-0068"></a>**RLS-0068** For each service, the release notes list the image commit and the image digest. ([Judgement: promote the tested image with no rebuild (ADR 0029)][adr-0029]; [Judgement: the digests in the release notes](#rls-0109))
- <a id="rls-0069"></a>**RLS-0069** The release notes list the digest of every chart in the release. ([Judgement: the digests in the release notes](#rls-0109))
- <a id="rls-0070"></a>**RLS-0070** The release notes and each chart's README state that the SBOM does not list the web UIs' npm packages. ([Judgement: the SBOM does not list the npm packages](#rls-0107))
- <a id="rls-0071"></a>**RLS-0071** The release notes link to the commands that verify the artifacts, in each chart's README. ([Judgement: verify by digest, then install by digest](#rls-0110))

## Event golden files

- <a id="rls-0080"></a>**RLS-0080** Every service that stores events has an event golden file in the repository, with one entry per event type the service registers. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
- <a id="rls-0081"></a>**RLS-0081** An entry is a sample of the event type, encoded with the service's codec. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
- <a id="rls-0082"></a>**RLS-0082** When a registered event type has no sample, the service's tests fail. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
- <a id="rls-0083"></a>**RLS-0083** When an event type's encoded sample differs from its entry in the event golden file, the service's tests fail. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
- <a id="rls-0084"></a>**RLS-0084** The tests rewrite the event golden file only when a person asks, for example with a flag on the test command. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
- <a id="rls-0085"></a>**RLS-0085** Every field of a sample has a value other than its type's zero value. This includes every field of a nested object, every item of a list and every value of a map, and a list or map has at least one item. When a field of a sample has the zero value, the service's tests fail. ([Judgement: each field of a sample has a value](#rls-0111))
- <a id="rls-0086"></a>**RLS-0086** When the service's codec cannot decode an event golden file entry back to its sample, the service's tests fail. ([Judgement: the codec decodes each entry](#rls-0112))
- <a id="rls-0087"></a>**RLS-0087** When the event golden file has an entry for an event type the service does not register, the service's tests fail. ([Judgement: a fresh deployment from the migrations and the event golden files (ADR 0028)][adr-0028])
- <a id="rls-0088"></a>**RLS-0088** A service's event golden file is `services/<service>/internal/app/testdata/events.golden.json`. It is one indented JSON object with sorted keys. An entry's key is `<stream type>/<event type>`, and its value is an object with the fields `schemaVersion` and `payload`. ([Judgement: the path and the format of the event golden file](#rls-0113))

## Verification by a lab user

- <a id="rls-0090"></a>**RLS-0090** Each chart's README lists the commands that verify these items of a release. ([cosign: verify][cosign-verify]; [GitHub CLI: `gh attestation verify`][gh-attestation-verify]; [Judgement: verify by digest, then install by digest](#rls-0110))
  - the cosign signature of the chart digest and the image digest
  - the provenance attestation of the chart and the image
  - the SBOM attestation of the image
- <a id="rls-0091"></a>**RLS-0091** Each chart's README tells the lab user to verify the chart by its digest and then install the chart by that digest. ([Helm: provenance and integrity][helm-provenance]; [Judgement: verify by digest, then install by digest](#rls-0110))
- <a id="rls-0092"></a>**RLS-0092** The verify commands require the identity of the release workflow on `main` and the GitHub Actions OIDC issuer. ([cosign: verify][cosign-verify]; [Judgement: keyless cosign and GitHub artifact attestations (ADR 0031)][adr-0031])

## Judgements

### <a id="rls-0100"></a>RLS-0100 No release with the same version as the earlier release

- Kind: choice
- Basis: Step 3.3. A `docs`, `chore` or `refactor` commit changes no part of the version ([Conventional Commits 1.0.0][conventional-commits]).
- Reason: A release without a version change would reuse the earlier release's version, and a version cannot have two sets of artifacts. Refusing is simpler than a patch bump that no commit asks for.

### <a id="rls-0101"></a>RLS-0101 A published version never changes

- Kind: choice
- Basis: Step 3.2. "Once a versioned package has been released, the contents of that version MUST NOT be modified" ([SemVer 2.0.0, item 3][semver]). GitHub immutable releases lock a published release's tag and assets ([GitHub: immutable releases][gh-immutable-releases]).
- Reason: A lab user who pins a version gets the same artifacts at every install. A fix needs a new version.

### <a id="rls-0102"></a>RLS-0102 One release at a time

- Kind: choice
- Basis: Step 3.3. GitHub Actions can place a workflow's runs in one concurrency group ([GitHub Actions: concurrency][gha-concurrency]).
- Reason: Two simultaneous releases would calculate the same version from the same tags. Running one at a time is the simplest way to prevent this.

### <a id="rls-0103"></a>RLS-0103 The release fails closed

- Kind: choice
- Basis: Step 3.2. GitHub recommends a draft release that receives its assets before it is published ([GitHub: immutable releases][gh-immutable-releases]).
- Reason: A lab user sees a version only after every artifact has its version, signature and attestations. Before the GitHub Release is published, no user depends on the version, so a repeated release can replace the artifacts.

### <a id="rls-0104"></a>RLS-0104 The chart version has no `v`

- Kind: choice
- Basis: Step 3.2. A chart version must be a SemVer 2 version ([Helm: charts and versioning][helm-chart-versions]). "v1.2.3" is not a semantic version ([SemVer 2.0.0: FAQ][semver-faq-v]).
- Reason: `X.Y.Z` is the SemVer form of the version, so `helm install --version` accepts it. The `appVersion` stays `vX.Y.Z` because it is the image tag.

### <a id="rls-0105"></a>RLS-0105 The provenance comes from the build that made the artifact

- Kind: choice
- Basis: Step 3.2. A SLSA provenance describes how an artifact was built: its build definition, source and builder ([SLSA: provenance][slsa-provenance]).
- Reason: A service's image commit can be older than the release commit, so a provenance from the release would name the wrong source commit for the image. The release builds each chart, so the release attests it.

### <a id="rls-0106"></a>RLS-0106 An SBOM in SPDX JSON

- Kind: choice
- Basis: Step 3.2. GitHub artifact attestations accept an SBOM in SPDX or CycloneDX JSON ([GitHub: use artifact attestations][gh-attestations-use]). `gh attestation verify` uses a fixed predicate type for SPDX 2.3 ([GitHub: use artifact attestations][gh-attestations-use]).
- Reason: Both formats meet the need, and one format is simplest. A lab user then verifies the SBOM with one fixed predicate type.

### <a id="rls-0107"></a>RLS-0107 The SBOM does not list the npm packages

- Kind: gap
- Basis: Step 3.2. An SBOM lists every component of the software ([NTIA: minimum elements of an SBOM][ntia-sbom]).
- Reason: A service binary embeds the web UIs, and the image has no npm lock file, so scanning the image does not find the npm packages. Scanning the lock file and filtering to each image's packages is more work than the first SBOM version needs. The notes and the chart READMEs state the gap, so that a user does not rely on the SBOM for npm packages.

### <a id="rls-0108"></a>RLS-0108 The attestations also in the registry

- Kind: choice
- Basis: Step 3.2. GitHub can push an image's attestation to its registry ([GitHub: use artifact attestations][gh-attestations-use]), and `gh attestation verify` can read the attestation from the registry ([GitHub CLI: `gh attestation verify`][gh-attestation-verify]).
- Reason: A cluster tool reads the registry, not GitHub's attestations API. The attestation then stays with the artifact when a team copies the artifact to its own registry.

### <a id="rls-0109"></a>RLS-0109 The digests in the release notes

- Kind: choice
- Basis: Step 3.3. A lab user verifies and installs a chart by its digest ([Judgement: verify by digest, then install by digest](#rls-0110)).
- Reason: The notes then list every value the verify and install commands need, and a lab user can compare each digest with the registry.

### <a id="rls-0110"></a>RLS-0110 Verify by digest, then install by digest

- Kind: choice
- Basis: Step 3.2. Helm verifies only PGP provenance files ([Helm: provenance and integrity][helm-provenance]). cosign verifies a digest's signature ([cosign: verify][cosign-verify]).
- Reason: `helm install` does not verify a cosign signature. A tag can move after verification but a digest cannot, so the installed chart is the verified chart.

### <a id="rls-0111"></a>RLS-0111 Each field of a sample has a value

- Kind: choice
- Basis: Step 3.2. `encoding/json` omits a field with the `omitempty` option when its value is empty, and encodes a nil pointer as `null` ([Go: encoding/json][go-json]).
- Reason: A field missing from the encoded sample is missing from the event golden file. Then renaming the field or changing its type does not change the file, and the release does not detect the change.

### <a id="rls-0112"></a>RLS-0112 The codec decodes each entry

- Kind: choice
- Basis: Step 3.3. ADR 0028 compares the encoded samples with the file. A field can encode but not decode, for example a type with a `MarshalJSON` method and no `UnmarshalJSON` method.
- Reason: The release must know whether the new version can read the stored events. Decoding every entry with the service's codec shows this directly, at small cost.

### <a id="rls-0113"></a>RLS-0113 The path and the format of the event golden file

- Kind: choice
- Basis: Step 3.3. A service's codecs are in its `internal/app` package, and Go tools ignore a `testdata` directory ([Go: test packages][go-testdata]). An event type name is unique only within its codec.
- Reason: The release finds the files with one pattern and compares the entries by key. Indented JSON lets a reviewer see a payload change in the diff. The stream type in the key keeps two codecs of one service apart.

### <a id="rls-0114"></a>RLS-0114 Prove the release before the first version

- Kind: choice
- Basis: Step 3.3. A published version never changes ([Judgement: a published version never changes](#rls-0101)), so a release workflow defect found by the first release stays in that version.
- Reason: A check and a rehearsal prove the checks, notes, pushes, signatures and attestations before a maintainer publishes a version. The rehearsal names keep its artifacts apart from a release's artifacts, and a maintainer can delete them.

### <a id="rls-0130"></a>RLS-0130 Binaries for Linux and macOS

- Kind: choice
- Basis: Step 3.3. `cdrlab up` needs Docker with Compose. Docker Desktop for Windows runs the containers in WSL 2 ([Docker: install Docker Desktop on Windows][docker-windows]), where the Linux binary runs.
- Reason: The four platforms cover Linux hosts and Macs with Intel or Apple silicon. A Windows binary needs a different file permission model for the key files, and no CI job tests it.

### <a id="rls-0131"></a>RLS-0131 One signature for the checksum file

- Kind: choice
- Basis: Step 3.2. `cosign verify-blob` verifies a file with its Sigstore bundle ([cosign: verify][cosign-verify]). `sha256sum --check` verifies every file listed in a checksum file ([GNU coreutils: sha256sum][sha256sum]).
- Reason: A lab user verifies one signature per platform, and the release has two more assets than the archives. Each archive's provenance attestation also records its digest.

### <a id="rls-0132"></a>RLS-0132 Start the compose lab from the binary before the publication

- Kind: choice
- Basis: Step 3.3. No CI job on `main` builds a release binary ([ADR 0039][adr-0039]), and a published version never changes ([Judgement: a published version never changes](#rls-0101)).
- Reason: The run proves the binary, its compose project and the run's images together, before a lab user can get them. A directory without a checkout proves that `cdrlab up` needs no file from the repository.

## Withdrawn

None.

[adr-0018]: ../../docs/adr/0018-container-images-with-a-web-ui-build-stage.md
[adr-0027]: ../../docs/adr/0027-release-all-artifacts-with-one-version-from-a-manual-workflow-on-main.md
[adr-0028]: ../../docs/adr/0028-find-the-need-for-a-fresh-deployment-from-the-migrations-and-the-event-golden-files.md
[adr-0029]: ../../docs/adr/0029-promote-the-tested-image-of-each-service-to-a-release-with-no-rebuild.md
[adr-0035]: ../../docs/adr/0035-give-the-lab-one-cli-cdrlab-in-cli-with-an-image-that-follows-the-rules-of-a-service-image.md
[adr-0031]: ../../docs/adr/0031-sign-releases-with-keyless-cosign-and-attest-provenance-and-an-sbom.md
[adr-0039]: ../../docs/adr/0039-build-the-cdrlab-binaries-in-the-release-with-the-release-version-and-sign-their-checksums-with-keyless-cosign.md
[docker-windows]: https://docs.docker.com/desktop/setup/install/windows-install/
[go-env]: https://pkg.go.dev/cmd/go#hdr-Environment_variables
[go-install]: https://go.dev/ref/mod#go-install
[sha256sum]: https://www.gnu.org/software/coreutils/manual/html_node/sha2-utilities.html
[sigstore-sign-blob]: https://docs.sigstore.dev/cosign/signing/signing_with_blobs/
[conventional-commits]: https://www.conventionalcommits.org/en/v1.0.0/#specification
[cosign-verify]: https://docs.sigstore.dev/cosign/verifying/verify/
[gh-attestation-verify]: https://cli.github.com/manual/gh_attestation_verify
[gh-attestations]: https://docs.github.com/en/actions/concepts/security/artifact-attestations
[gh-attestations-use]: https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations
[gh-immutable-releases]: https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases
[gha-concurrency]: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#concurrency
[gha-permissions]: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#permissions
[gha-workflow-dispatch]: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_dispatch
[go-json]: https://pkg.go.dev/encoding/json#Marshal
[go-testdata]: https://pkg.go.dev/cmd/go#hdr-Test_packages
[helm-chart-versions]: https://helm.sh/docs/topics/charts/
[helm-provenance]: https://helm.sh/docs/topics/provenance/
[ntia-sbom]: https://www.ntia.gov/report/2021/minimum-elements-software-bill-materials-sbom
[semver]: https://semver.org/spec/v2.0.0.html
[semver-faq-initial]: https://semver.org/spec/v2.0.0.html#how-should-i-deal-with-revisions-in-the-0yz-initial-development-phase
[semver-faq-v]: https://semver.org/spec/v2.0.0.html#is-v123-a-semantic-version
[sigstore-sign]: https://docs.sigstore.dev/cosign/signing/signing_with_containers/
[slsa-provenance]: https://slsa.dev/spec/v1.0/provenance
[spdx]: https://spdx.github.io/spdx-spec/v2.3/
