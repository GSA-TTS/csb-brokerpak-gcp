---
title: 'Draft GCP project-vending broker contract'
description: 'Disabled-by-default design for governed project creation and billing association'
status: 'draft'
tier: 2
last_updated: '2026-10-28'
nist_controls: ['AC-3', 'AC-6', 'AU-12', 'CM-5', 'CM-8', 'SI-10']
---

# GCP project vending

Tracking: https://github.com/GSA-TTS/cloud-sandbox/issues/86
Stacked base: `428c8ce740825d8cefe57f5b1b93717153a83280`.
This draft does not register a service, create a project or change IAM. Original
checkout Kubernetes repairs remain uncommitted and are not included in this base.

## Authorization gates

The current broker can read its project but sees no organizations or billing
accounts. This is not project-creation or billing-link authority. Organization/
folder or an approved no-organization path, billing account and bootstrap identity
are unset. Do not elevate the shared runtime service account.

Verify project-create permission on the selected parent, project billing-assignment
and billing-account association permission on approved scopes, and bounded API/
policy/identity bootstrap rights. Review exact API permissions and organization
policies before assigning anything. Existing Vertex/storage bindings create keys;
their runtime grants must not be retired as part of a project-only assumption.

## Proposed OSBAPI contract

- Offering `csb-google-project`, plan `governed-sandbox`; stable IDs and schema
  allocated at contract approval. Disabled provision dispatch until configured.
- Inputs: validated project request name, owner, approval and lease reference.
  Parent, billing account and allowed API/policy profile are operator configuration.
  Project IDs must satisfy actual provider rules and remain immutable.
- Asynchronous provision: durable instance/fingerprint, provider operation and
  project-number correlation; accepts_incomplete enforced. Separate project create,
  billing link and baseline bootstrap stages with honest partial-failure states.
- Retry discovers the same owned project, never silently adopts another project.
  Unknown operation or mismatched instance handle cannot return success.
- Metadata/delegation binding requires its own approval; no owner-role keys.
  Unsupported binding fails explicitly until delegated access is implemented.
- Renew/update uses atomic lease revisions; no billing/parent mutation via ordinary
  tenant parameters. Unbind revokes only the binding grant.

## Deprovision and billing

Inventory and reconcile child resources, bind grants and retained evidence before
requesting deletion. Project deletion has retention/undelete semantics and does not
prove immediate permanent removal or zero outstanding charges. Define the terminal
OSBAPI state and residual billing checks in the ADR. Never purge state after an
ambiguous timeout or detach shared billing/network resources as cleanup.

## Implementation increments and tests

1. Approved parent/billing model and separate bootstrap/runtime ADR.
2. Catalog/schema and disabled dispatcher; existing broker/CF compatibility tests.
3. Provider adapter/durable async state and safe orphan reconciliation.
4. Approved IAM/API/policy/budget bootstrap and metadata/delegation contract.
5. Isolated gated live create, denial/retry paths and approved deletion evidence.

Test invalid/missing parent, denied billing link, duplicate IDs, restart, unknown
operations, partial baseline failure, lease races, child resources, delayed delete,
undelete and residual charges. Observed state must not be replaced by a guessed
success. Mocked account creation is not a real project lifecycle.

AI-assisted design: GPT 6.1 Sol/OpenCode; human review required.

## Executable contract probe

## HCL provisioning increment

`terraform/project/provision/` defines `google_project` with exact provider 7.36.0.
The branch manifest registers `google-project.yml`; CSB executes HCL and retains
operation/state rather than relying on a custom Go provisioning loop.
The explicit parentless `none` choice produces null org_id/folder_id, and the
approved billing resource prefix is stripped for the provider argument.
auto_create_network=false causes the provider to remove the default network after
creation and enable Compute API; it is not proof that no network existed transiently.

Creation is disabled unless operator config explicitly enables it. Both
deletion_policy=PREVENT and prevent_destroy retain the project until separately
approved teardown. The bind template is empty; CSB surfaces provision metadata,
not credentials or delegation. No baseline enforcement is claimed beyond these
declared settings. Owner/approval outputs are metadata, not GCP IAM role grants.
The offering has not been deployed or live-created.

### Live service-account restriction

Google documents that service accounts cannot create projects outside an
organization and must specify a parent. The parentless mocked plan is only a
configuration test: it does not prove that the configured service account can
create this project. The approved parentless choice therefore blocks unattended
broker execution. Billing grants do not remove this restriction. Re-approve an
organization/folder parent or design a separately reviewed user-authenticated
execution path before enabling the offering. Do not copy user ADC refresh tokens
into CF. Source:
https://docs.cloud.google.com/resource-manager/docs/creating-managing-projects

Run `mise exec -- tofu test` in the module for mocked plan checks; these do not
prove billing or project creation authority. Bundled broker OpenTofu stays 1.11.8,
while local Mise pins 1.13.2; verify the bundled runtime before live deployment.

### Earlier probe

`go test -race ./tools/tenancycontract` tests a provider-free request/scope validator.
Valid input still returns `ErrLiveDisabled`. The package is not broker-dispatched
and has no provider adapter or durable operation store. Syntax checks do not prove
project availability, provider policy compliance, permission or approval validity.
The operator approved a parentless-project path. Set Parent to the explicit local
sentinel `none`; empty configuration still fails closed. The future provider
adapter must omit the API parent field, not send the string `none` to Google.
Parentless projects do not inherit an organization/folder policy baseline; an
approved alternative baseline and billing association remain required. This
approval does not create a project or prove project/billing creation permissions.
