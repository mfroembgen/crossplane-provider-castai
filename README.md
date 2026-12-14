# Provider crossplane-provider-castai

`crossplane-provider-castai` is a [Crossplane](https://crossplane.io/) provider that
is built using [Upjet](https://github.com/crossplane/upjet) code
generation tools and exposes XRM-conformant managed resources for the
CastAI API.

This fork preserves native HPA settings and embeds the matching
[Terraform provider fork](https://github.com/mfroembgen/terraform-provider-castai).

## Getting Started

Choose a [published package](https://github.com/users/mfroembgen/packages/container/crossplane-provider-castai-api-parity)
and install it with the Upbound CLI.
```
up ctp provider install ghcr.io/mfroembgen/crossplane-provider-castai-api-parity:v0.44.0-tf-9.27.0.1
```

Alternatively, you can use declarative installation:
```
cat <<EOF | kubectl apply -f -
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: crossplane-provider-castai
spec:
  package: ghcr.io/mfroembgen/crossplane-provider-castai-api-parity:v0.44.0-tf-9.27.0.1
EOF
```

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
  package: ghcr.io/mfroembgen/crossplane-provider-castai-api-parity:v0.44.0-tf-9.27.0.1
  runtimeConfigRef:
    name: debug-config
EOF
```

The [upstream API reference](https://doc.crds.dev/github.com/crossplane-contrib/crossplane-provider-castai)
covers the shared resources. See the [ScalingPolicy CRD](package/crds/castai.upbound.io_scalingpolicies.yaml)
for this fork's native HPA fields.

## Upgrading to the Terraform 9.29.0 build

Before upgrading, verify that each `ServiceAccountKey` token has a secure copy
outside `status.atProvider.token`. Rotate any key that lacks one. The upgrade
removes this field and a rollback cannot recover the token. CAST AI returns it
only at creation. For new keys, set `spec.writeConnectionSecretToRef` and read
`attribute.token` in the connection Secret.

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

Install the tools pinned in `mise.toml` with `mise install`. Generation needs
`goimports` on `PATH`, as configured in CI.

Update the submodules, such as the common build scripts:
```console
make submodules
```

Run the complete code-generation pipeline:
```console
make generate
```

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

To update the embedded [Terraform provider fork](https://github.com/mfroembgen/terraform-provider-castai):

1. Set `TERRAFORM_PROVIDER_VERSION` to the upstream release the fork is based
   on and `TERRAFORM_PROVIDER_COMMIT` to the fork commit carrying its patches
   in `Makefile`. Generation and the image build compile the provider from that
   commit, the image with the Go version in `.tool-versions`.
2. Run `make submodules` once, then `make generate`. This builds the provider,
   extracts its schema, pulls the documentation, transforms Plugin
   Framework attributes for Upjet v1, and regenerates the Go API and CRDs.
3. Run `make vendor vendor.check reviewable` and inspect changes to existing API
   fields before publishing. The native HPA serialization test must pass.
4. If exposing a new Terraform resource, add its external name in
   `config/external_name.go`, create its configuration package, and register it
   in `config/provider.go` before regenerating.

A push to `fork-sync/**` builds and checks both Linux packages without
publishing them. After review, dispatch CI on `main` with `publish=true`.
CI refuses to replace an existing version. Keep upstream tags on upstream
commits and record the patched commit and package digest in the fork release.

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/crossplane-contrib/crossplane-provider-castai/issues).
