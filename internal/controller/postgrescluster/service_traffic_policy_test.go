package postgrescluster

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v2 "github.com/percona/percona-postgresql-operator/v3/pkg/apis/pgv2.percona.com/v2"
	upstream "github.com/percona/percona-postgresql-operator/v3/pkg/apis/upstream.pgv2.percona.com/v1beta1"
)

func TestPerconaTrafficPolicyServiceGeneration(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v2.AddToScheme(scheme))
	require.NoError(t, upstream.AddToScheme(scheme))
	reconciler := &Reconciler{Client: fake.NewClientBuilder().WithScheme(scheme).Build()}
	for _, internal := range []string{"", "Cluster", "Local"} {
		for _, external := range []string{"", "Cluster", "Local"} {
			t.Run(internal+"/"+external, func(t *testing.T) {
				expose := &v2.ServiceExpose{Type: "LoadBalancer"}
				if internal != "" {
					policy := corev1.ServiceInternalTrafficPolicyType(internal)
					expose.InternalTrafficPolicy = &policy
				}
				if external != "" {
					policy := corev1.ServiceExternalTrafficPolicyType(external)
					expose.ExternalTrafficPolicy = &policy
				}
				cr := &v2.PerconaPGCluster{}
				cr.Name, cr.Namespace = "policies", "test"
				cr.Spec.CRVersion = "3.1.1"
				cr.Spec.Port = new(int32(5432))
				cr.Spec.Expose = expose
				cr.Spec.ExposeReplicas = expose.DeepCopy()
				cr.Spec.Proxy = &v2.PGProxySpec{PGBouncer: &v2.PGBouncerSpec{ServiceExpose: expose.DeepCopy()}}
				cr.Default()
				cluster, err := cr.ToCrunchy(context.Background(), nil, scheme)
				require.NoError(t, err)
				primary, err := reconciler.generatePatroniLeaderLeaseService(cluster)
				require.NoError(t, err)
				replicas, err := reconciler.generateClusterReplicaService(cluster)
				require.NoError(t, err)
				pooler, specified, err := reconciler.generatePGBouncerService(cluster)
				require.NoError(t, err)
				require.True(t, specified)
				for _, service := range []*corev1.Service{primary, replicas, pooler} {
					require.Equal(t, corev1.ServiceTypeLoadBalancer, service.Spec.Type)
					require.Equal(t, expose.InternalTrafficPolicy, service.Spec.InternalTrafficPolicy, service.Name)
					require.Equal(t, external, string(service.Spec.ExternalTrafficPolicy), service.Name)
				}
			})
		}
	}
}
