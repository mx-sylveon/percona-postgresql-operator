# Moxie Service Traffic Policies

The Moxie fork exposes `internalTrafficPolicy` and `externalTrafficPolicy`
through `ServiceExpose`, covering `spec.expose`, `spec.exposeReplicas`, and
`spec.proxy.pgBouncer.expose`. Both fields are optional pointers so omission
preserves Kubernetes defaults. Explicit `Cluster` and `Local` values pass
through conversion to the generated primary, replica, and PgBouncer Services.
Generated CRDs must retain these fields; an image-only port is insufficient.

This customization originates in commit
`74cd484ea0f3fd8d38a528791de442914c49e72d` on the `v2.9.0` base. The 3.0 port
uses upstream `v3.0.0` (`1f77e9d3c184a0bfdad3e5d3fe609ec7cb212cd3`). It uses
the current Kubernetes policy type names and validates both fields against
`Cluster` and `Local`, matching the underlying Service API. Upstream 3.0.0
and 3.1.1 do not expose these fields in their Percona API. Preserve the port
when advancing to either release unless upstream provides equivalent behavior.

## Regeneration And Validation

Use the repository-pinned controller generator and an installed kustomize:

```bash
make generate-deepcopy generate-percona-crd KUSTOMIZE=kustomize
kustomize build ./config/crd/ > ./deploy/crd.yaml
go test ./pkg/apis/pgv2.percona.com/v2 -count=1
go test ./internal/controller/postgrescluster \
  -run '^TestPerconaTrafficPolicyServiceGeneration$' -count=1
go build -o /tmp/moxie-postgres-operator ./cmd/postgres-operator
git diff --check
```

The tests cover all three public API locations, omitted and explicit policy
values, independent policy combinations, JSON round trips, deepcopy isolation,
all three shipped Percona CRD artifacts, and generated Services using an
in-memory client. They require no live Kubernetes cluster.

Build a replacement image from reviewed, committed source and record the
source revision, build inputs, image digest, and matching generated CRD bundle.
The consuming `toothless-server` repository owns its deployment pin, rollout
sequence, and operational evidence. Its live inventory must be checked before
applying the custom CRDs or image. Do not substitute stock CRDs that prune these
fields, even if a particular cluster currently leaves them unset.

The 3.0 API-group migration is separate from this customization. Follow the
[upstream upgrade guidance](https://docs.percona.com/percona-operator-for-postgresql/3.0.0/update-operator.html)
and the consuming repository's active migration plan. These source checks do
not establish live migration, recovery, or Kubernetes 1.36 readiness.
