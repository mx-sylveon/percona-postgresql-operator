# Moxie Service Traffic Policies

The Moxie fork exposes `internalTrafficPolicy` and `externalTrafficPolicy`
through `ServiceExpose`, covering `spec.expose`, `spec.exposeReplicas`, and
`spec.proxy.pgBouncer.expose`. In 3.1, the shared type also covers
`spec.logicalReplicas[].expose`; its separate Service reconciler forwards
the policies and clears previously explicit values when they are removed.
Both fields are optional pointers so omission preserves Kubernetes defaults. Explicit `Cluster` and `Local` values pass
through conversion to the generated primary, replica, and PgBouncer Services.
Generated CRDs must retain these fields; an image-only port is insufficient.

This customization originates in commit
`74cd484ea0f3fd8d38a528791de442914c49e72d` on the `v2.9.0` base. The 3.0 port
is commit `1b72ce92cb04df6eb1e565b531bfd8b8892764c0`. This port uses upstream
`v3.1.1` (`b312d2bf9320baa2c3232553084c88ea6eb8ff4b`) and its `/v3` Go module
path. It uses the current Kubernetes policy type names and validates both fields against
`Cluster` and `Local`, matching the underlying Service API. Upstream 3.0.0
and 3.1.1 do not expose these fields in their Percona API. Preserve the port
when advancing to either release unless upstream provides equivalent behavior.

## Regeneration And Validation

Use the repository-pinned controller generator and an installed kustomize:

```bash
make generate-deepcopy generate-percona-crd KUSTOMIZE=kustomize
kustomize build ./config/crd/ > ./deploy/crd.yaml
kustomize build ./config/bundle/ > ./deploy/bundle.yaml
kustomize build ./config/cw-bundle/ > ./deploy/cw-bundle.yaml
go test ./pkg/apis/pgv2.percona.com/v2 -count=1
go test ./internal/controller/postgrescluster \
  -run '^TestPerconaTrafficPolicyServiceGeneration$' -count=1
go test ./percona/controller/pgcluster \
  -run '^TestLogicalReplicaServiceTrafficPolicies$' -count=1
go build -o /tmp/moxie-postgres-operator ./cmd/postgres-operator
git diff --check
```

The tests cover the original API locations at CR versions 2.9, 3.0, and
3.1.1, omitted and explicit policy values, independent policy combinations,
JSON round trips, deepcopy isolation, all four exposure schema locations in
five generated CRD/bundle artifacts, and generated Services using in-memory
clients. Logical-replica tests also cover updates and removal of policies.
They require no live Kubernetes cluster.

Build a replacement image from reviewed, committed source and record the
source revision, build inputs, image digest, and matching generated CRD bundle.
The generated deployment bundles retain upstream image references; select the
reviewed custom image before using either bundle for deployment.
The consuming `toothless-server` repository owns its deployment pin, rollout
sequence, and operational evidence. Its live inventory must be checked before
applying the custom CRDs or image. Do not substitute stock CRDs that prune these
fields, even if a particular cluster currently leaves them unset.

The 3.0 API-group migration is separate from this customization. Follow the
[upstream upgrade guidance](https://docs.percona.com/percona-operator-for-postgresql/3.1.1/update-operator.html)
and the consuming repository's active migration plan. These source checks do
not establish live migration, recovery, or Kubernetes 1.36 readiness.
