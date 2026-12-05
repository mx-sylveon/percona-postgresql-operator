package pgcluster

import (
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v2 "github.com/percona/percona-postgresql-operator/v3/pkg/apis/pgv2.percona.com/v2"
)

func TestLogicalReplicaServiceTrafficPolicies(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v2.AddToScheme(scheme))
	r := &PGClusterReconciler{Client: fake.NewClientBuilder().WithScheme(scheme).Build()}
	cr := testLogicalReplicaCluster()
	cr.Spec.CRVersion = "3.1.1"
	spec := &v2.LogicalReplicaSpec{Name: "analytics"}
	key := client.ObjectKey{Namespace: cr.Namespace, Name: logicalReplicaObjectName(cr, spec.Name)}
	// Reconcile the same Service through every independent policy combination,
	// including removal of previously explicit values.
	for _, internal := range []string{"Local", "Cluster", ""} {
		for _, external := range []string{"Local", "Cluster", ""} {
			t.Run(internal+"/"+external, func(t *testing.T) {
				spec.Expose = &v2.ServiceExpose{Type: "LoadBalancer"}
				if internal != "" {
					spec.Expose.InternalTrafficPolicy = new(corev1.ServiceInternalTrafficPolicyType(internal))
				}
				if external != "" {
					spec.Expose.ExternalTrafficPolicy = new(corev1.ServiceExternalTrafficPolicyType(external))
				}
				require.NoError(t, r.reconcileLogicalReplicaService(t.Context(), cr, spec))
				service := new(corev1.Service)
				require.NoError(t, r.Client.Get(t.Context(), key, service))
				require.Equal(t, corev1.ServiceTypeLoadBalancer, service.Spec.Type)
				require.Equal(t, spec.Expose.InternalTrafficPolicy, service.Spec.InternalTrafficPolicy)
				require.Equal(t, external, string(service.Spec.ExternalTrafficPolicy))
			})
		}
	}
	spec.Expose.InternalTrafficPolicy = new(corev1.ServiceInternalTrafficPolicyLocal)
	spec.Expose.ExternalTrafficPolicy = new(corev1.ServiceExternalTrafficPolicyLocal)
	require.NoError(t, r.reconcileLogicalReplicaService(t.Context(), cr, spec))
	spec.Expose = nil
	require.NoError(t, r.reconcileLogicalReplicaService(t.Context(), cr, spec))
	service := new(corev1.Service)
	require.NoError(t, r.Client.Get(t.Context(), key, service))
	require.Nil(t, service.Spec.InternalTrafficPolicy)
	require.Empty(t, service.Spec.ExternalTrafficPolicy)
}
