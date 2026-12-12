# Upgrade the lab

This guide describes how to upgrade a compose lab or a cluster deployment to a new release.

Before version 1.0.0, a release makes no promise about a deployment's data. A new version can need a fresh deployment, with new databases and new participants ([ADR 0028](../adr/0028-find-the-need-for-a-fresh-deployment-from-the-migrations-and-the-event-golden-files.md)). The lab data has no value, so a fresh deployment is quick and safe.

## Read the release notes

Each version's release notes are on its GitHub Release. Read them before every upgrade:

1. **Needs a fresh deployment** is the first section. It says "No" when the earlier version's data stays usable. It says "Yes" and lists the changed files when a migration or a stored event of the earlier version changed ([release: the fresh deployment section](../../tools/release/DESIGN.md#rls-0064)). The section compares with the immediately preceding version. When you skip a version, read the section for every version in between.
2. **Changelog** lists each change. A change marked `!` is breaking, for example a change to an API or a chart value.
3. **Images** and **Charts** list the digests to verify before a cluster upgrade ([verify a release](../../charts/cdr-lab/README.md#verify-a-release)).

## The compose lab

`cdrlab up` starts only a lab of its own version. A binary of a different version refuses the lab directory and tells you to reset it ([cdrlab: the release mode changes only a lab of its own version](../../cli/cdrlab/design/compose-lab.md#cli-0145)), so every version change of the compose lab is a fresh deployment. In the lab directory:

```sh
./cdrlab reset
```

Then download the binary for the new version ([install guide](install.md#the-compose-lab-from-a-release)), and start the lab again:

```sh
./cdrlab up
```

`cdrlab reset` deletes the data, the CAs and the files `cdrlab up` wrote. After the start, run the onboarding commands again, for example those in the [ADR developers guide](adr-developers.md). Keep your load files to make this quick.

From a checkout, `mise run reset` and then `mise run up` do the same.

## A cluster deployment

When the release notes say "No", verify the chart, then upgrade the release in place:

```sh
helm upgrade cdr-lab oci://ghcr.io/lukemundy/cdr-lab/charts/cdr-lab --version X.Y.Z \
  --namespace lab --values my-values.yaml --wait --timeout 10m
```

The upgrade runs the chart's Jobs again ([upgrade](../../charts/cdr-lab/README.md#upgrade)). The seed Jobs add only the new seed records in the values, such as participants and customers you added there. They neither change nor remove an existing record ([umbrella chart: only the new records after an upgrade](../../charts/cdr-lab/DESIGN.md#lab-0135)). To change or remove a seed record, make a fresh deployment.

When the release notes say "Yes", make a fresh deployment with the steps in the chart README ([fresh deployment](../../charts/cdr-lab/README.md#fresh-deployment)):

1. Uninstall the release.
2. Delete the Secrets that the Jobs created, so that the new install creates a new mock CDR CA.
3. Create new, empty databases for the Register and each brand, with the same users.
4. Install the new version with the same values.

The seed Jobs then add the participants and customers in the values again. Customer numbers and account IDs change, so find a seed customer by email address and an account by account number. Records you added with `cdrlab` but not in the values are gone. To keep them, put them in the values ([ADR developers guide](adr-developers.md#keep-the-records-in-the-values)).
