# Provider crossplane-provider-castai

`crossplane-provider-castai` is a [Crossplane](https://crossplane.io/) provider that
is built using [Upjet](https://github.com/crossplane/upjet) code
generation tools and exposes XRM-conformant managed resources for the
CastAI API.

This fork preserves native HPA settings in both ScalingPolicy API groups.
It embeds [Terraform provider 9.29.0 with the native HPA patches](https://github.com/mfroembgen/terraform-provider-castai/commit/2e6aff364dfe2d9e275308a226b9e06d6732e262).
Both scopes expose the same 44 resources. Enterprise child organization management
stays outside the fork's API.

## Getting Started

### Install

Choose a [published fork package](https://github.com/users/mfroembgen/packages/container/crossplane-provider-castai-api-parity)
and replace `<version>` with its exact tag. Use Crossplane v2 for namespaced compositions.
Read the [upgrade checks](#upgrading-to-v100) before moving from v0.44.0.

```
cat <<EOF | kubectl apply -f -
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: crossplane-provider-castai
spec:
  package: ghcr.io/mfroembgen/crossplane-provider-castai-api-parity:<version>
EOF
```

### Configure credentials

The provider authenticates with a CAST AI API key. Store it in a secret in the
namespace Crossplane runs in (`crossplane-system` by default):
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: castai-creds
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "api_token": "<your CAST AI API key>"
    }
```

`api_url` can be set next to `api_token`. It is optional. When it is not set,
the provider pod's `CASTAI_API_URL` is used, and `https://api.cast.ai` if that
is not set either.

Then create a provider config that points at the secret. Which kind you need
depends on the resources you create:

| You create | API group | Provider config | Example |
|---|---|---|---|
| Cluster-scoped resources | `castai.upbound.io` | `ProviderConfig` (cluster-scoped) | [providerconfig.yaml](examples/providerconfig/providerconfig.yaml) |
| Namespaced resources, one set of credentials | `castai.m.upbound.io` | `ClusterProviderConfig` | [clusterproviderconfig.yaml](examples/providerconfig/clusterproviderconfig.yaml) |
| Namespaced resources, credentials per namespace | `castai.m.upbound.io` | `ProviderConfig` (namespaced) | [providerconfig-namespaced.yaml](examples/providerconfig/providerconfig-namespaced.yaml) |

The examples use the `upbound-system` namespace. Change it to the namespace of
your secret.

- A namespaced resource that does not set `spec.providerConfigRef` uses the
  `ClusterProviderConfig` named `default`.
- A namespaced `ProviderConfig` accepts only the `Secret` source and always
  reads the secret from its own namespace. The secret must contain a non-empty
  `api_token`. If `api_url` is set, it must be an `https` URL on `api.cast.ai`
  or `api.<region>.cast.ai`.

### Debug logging

To run the provider with debug logging, create a `DeploymentRuntimeConfig` and
reference it from the `Provider` via `spec.runtimeConfigRef`:
```
cat <<EOF | kubectl apply -f -
apiVersion: pkg.crossplane.io/v1beta1
kind: DeploymentRuntimeConfig
metadata:
  name: debug-config
spec:
  deploymentTemplate:
    spec:
      selector: {}
      template:
        spec:
          containers:
            - name: package-runtime
              args:
                - --debug
---
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: crossplane-provider-castai
spec:
  package: ghcr.io/mfroembgen/crossplane-provider-castai-api-parity:<version>
  runtimeConfigRef:
    name: debug-config
EOF
```

See the [cluster](package/crds/castai.upbound.io_scalingpolicies.yaml) and
[namespaced](package/crds/castai.m.upbound.io_scalingpolicies.yaml) ScalingPolicy CRDs.

## Upgrading to v1.0.0

Follow the [upstream migration checklist](https://github.com/crossplane-contrib/crossplane-provider-castai/releases/tag/v1.0.0#before-you-upgrade)
on a non-production control plane first. Check removed flags, external secret
stores, EdgeLocation credentials, RBAC for both groups and the permissions of
anyone who can use a ClusterProviderConfig. The embedded provider skips the
Terraform CLI validation step. Check new specs against the fork's schema and
monitor repeated API writes. Replace readiness checks that use `AsyncOperation`.

This fork uses `VIRTUALNODE` and `NATIVE` for OmniCluster provisioning mode.
Both ServiceAccountKey kinds keep the token in connection details. When moving
from a package that still exposes tokens in status, follow the steps below.

Before upgrading, verify that each `ServiceAccountKey` token has a secure copy
outside `status.atProvider.token`. Rotate any key that lacks one. The upgrade
removes this field and a rollback cannot recover the token. CAST AI returns it
only at creation. For new keys, set `spec.writeConnectionSecretToRef` and read
`attribute.token` in the connection Secret.

When moving from upstream, add the owning `organizationId` to
`spec.forProvider` or `spec.initProvider` in your `SSOConnection` manifests.
Both scopes require it when management policies include `*`, `Create` or
`Update`. Restrict read access to these resources in both API groups.
Their status retains the DNS verification records across restarts.

Review `blockInvitations` and `defaultRoleId` in existing `SSOConnection` specs.
Earlier builds could copy observed values into the spec. This build leaves
omitted fields unmanaged and keeps any values already present. The invitation
setting applies to the whole organization.

When adopting a `ScalingPolicy`, omit `hpaSettings` to leave the live HPA
unmanaged. If you remove previously tracked HPA settings, late initialization
can restore them. A configured HPA requires `minReplicas` of at least 1 and
`RESOURCE` metrics with positive whole-number `UTILIZATION` targets.

To keep infinite memory scaling detection off, set `enabled: false` under
`spec.forProvider.anomalyDetection[0].infiniteMemoryScaling[0]`. If you keep
`anomalyDetection` and omit `infiniteMemoryScaling`, this build preserves an
observed `false`. The Terraform v9.27.0 build could turn detection back on.
Omitting all of `anomalyDetection` does not guarantee detection stays off.

For GKE `NodeConfiguration`, omitting `secureBoot` or `enablePrivateNodes`
inherits the node pool setting. Explicit `false` disables Secure Boot or requests
an external IP, respectively. Terraform does not plan an update when the only
change is between omission and `false`. When adopting a resource without a
`gke` block in the spec, Crossplane can copy observed `true` values into the
block and skip `false` values. Check the resulting spec and the effective
settings in CAST AI.

## Developing

Update the submodules, such as the common build scripts:
```console
make submodules
```

Run code-generation pipeline:
```console
make generate
```

The [CAST AI Terraform provider fork](https://github.com/mfroembgen/terraform-provider-castai)
is a Go dependency of this provider (see `go.mod`). It is compiled into the
provider binary and Upjet calls its resource functions in process, so the
provider image contains no Terraform CLI and no Terraform provider plugin. The
Terraform CLI is only downloaded by `make generate`, to dump the provider
schema into `config/schema.json`.

Every resource is generated twice: as a cluster-scoped kind in the
`castai.upbound.io` API group (`apis/cluster`, `config/cluster`) and as a
namespaced kind in the `castai.m.upbound.io` API group (`apis/namespaced`,
`config/namespaced`).

Run against a Kubernetes cluster:

```console
make run
```

Build packages:

```console
make all
```

Build binary:

```console
make build
```

### Updating to a New Terraform Provider Version

1. Set `TERRAFORM_PROVIDER_VERSION` in the Makefile to the underlying Terraform
   release. Resolve the patched commit with
   `go mod download -json github.com/mfroembgen/terraform-provider-castai@<commit>`.
   Confirm the full commit hash and use the returned version for the replacement
   in `go.mod`. Run `go mod tidy`.
2. Follow [the development setup](CONTRIBUTING.md#setup) and run `make generate`.
   The schema plugin, documentation and compiled provider use the same Go module.
   Upjet v2 does not parse `omitzero` markers, so the generator restores the
   scale-down window tag before generating CRDs. This keeps an observed zero
   distinct from an omitted window, which defaults to 300 seconds.
3. Review any new resources before exposing them. Check for new required fields,
   replacement behavior, defaults and secret handling.

4. Follow these steps to add a supported resource.
   - Add an external name entry in `config/external_name.go`.
   - Create a resource config package under `config/cluster/<resource>/config.go`
     and a copy under `config/namespaced/<resource>/config.go`. Reference types
     point at `apis/cluster/...` in the first and `apis/namespaced/...` in the
     second.
   - Register both `Configure` functions in `config/provider.go`.
   - If the resource is implemented with the Terraform Plugin Framework
     upstream (it is listed in `Resources()` in `castai/provider_framework.go`
     rather than in `ResourcesMap` in `castai/provider.go`), add it to
     `frameworkResources` in `config/provider.go`.

5. **Build and verify**:

   ```console
   go build ./...
   ```

Run `make vendor vendor.check reviewable` and confirm a second generation is clean.

A push to `fork-sync/**` verifies Linux amd64 and arm64 packages without
publishing. Only an explicit CI dispatch on the fork's `main` with
`publish=true` publishes to GHCR. CI refuses to replace an existing version.
Keep upstream tags on their original commits.

## Report a Bug

Report fork-specific problems in the [fork repository](https://github.com/mfroembgen/crossplane-provider-castai).
