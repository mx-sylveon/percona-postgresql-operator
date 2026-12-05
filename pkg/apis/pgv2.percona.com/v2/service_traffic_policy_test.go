package v2

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/yaml"
)

func TestServiceTrafficPolicies(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, AddToScheme(scheme))
	for _, version := range []string{"2.9.0", "3.0.0", "3.1.1"} {
		for _, policy := range []string{"", "Cluster", "Local"} {
			t.Run(version+"/"+policy, func(t *testing.T) {
				expose := &ServiceExpose{Type: "LoadBalancer"}
				if policy != "" {
					internal := corev1.ServiceInternalTrafficPolicyType(policy)
					external := corev1.ServiceExternalTrafficPolicyType(policy)
					expose.InternalTrafficPolicy = &internal
					expose.ExternalTrafficPolicy = &external
				}
				// Exercise all three public API locations and the actual
				// Percona-to-upstream conversion used by reconciliation.
				cr := &PerconaPGCluster{}
				cr.Name, cr.Namespace = "policies", "test"
				cr.Spec.CRVersion = version
				cr.Spec.Expose = expose
				cr.Spec.ExposeReplicas = expose.DeepCopy()
				cr.Spec.Proxy = &PGProxySpec{PGBouncer: &PGBouncerSpec{ServiceExpose: expose.DeepCopy()}}
				cr.Default()
				converted, err := cr.ToCrunchy(context.Background(), nil, scheme)
				require.NoError(t, err)
				require.Equal(t, expose.InternalTrafficPolicy, converted.Spec.Service.InternalTrafficPolicy)
				require.Equal(t, expose.ExternalTrafficPolicy, converted.Spec.Service.ExternalTrafficPolicy)
				require.Equal(t, expose.InternalTrafficPolicy, converted.Spec.ReplicaService.InternalTrafficPolicy)
				require.Equal(t, expose.ExternalTrafficPolicy, converted.Spec.ReplicaService.ExternalTrafficPolicy)
				require.Equal(t, expose.InternalTrafficPolicy, converted.Spec.Proxy.PGBouncer.Service.InternalTrafficPolicy)
				require.Equal(t, expose.ExternalTrafficPolicy, converted.Spec.Proxy.PGBouncer.Service.ExternalTrafficPolicy)

				encoded, err := json.Marshal(expose)
				require.NoError(t, err)
				var decoded ServiceExpose
				require.NoError(t, json.Unmarshal(encoded, &decoded))
				require.Equal(t, expose, &decoded)
				if policy == "" {
					require.NotContains(t, string(encoded), "TrafficPolicy")
				} else {
					copy := expose.DeepCopy()
					*copy.InternalTrafficPolicy = "changed"
					*copy.ExternalTrafficPolicy = "changed"
					require.Equal(t, policy, string(*expose.InternalTrafficPolicy))
					require.Equal(t, policy, string(*expose.ExternalTrafficPolicy))
				}
			})
		}
	}
	var absent *ServiceExpose
	require.Nil(t, absent.ToCrunchy("3.0.0"))
}

func TestServiceTrafficPolicySchemas(t *testing.T) {
	for _, artifact := range []string{
		"build/crd/percona/generated/pgv2.percona.com_perconapgclusters.yaml",
		"config/crd/bases/pgv2.percona.com_perconapgclusters.yaml",
		"deploy/crd.yaml",
		"deploy/bundle.yaml",
		"deploy/cw-bundle.yaml",
	} {
		t.Run(artifact, func(t *testing.T) {
			f, err := os.Open(filepath.Join("../../../..", artifact))
			require.NoError(t, err)
			defer f.Close()
			decoder := yaml.NewYAMLOrJSONDecoder(f, 4096)
			found := false
			for {
				var crd apiextv1.CustomResourceDefinition
				err := decoder.Decode(&crd)
				if err == io.EOF {
					break
				}
				require.NoError(t, err)
				if crd.Name != "perconapgclusters.pgv2.percona.com" {
					continue
				}
				found = true
				for _, version := range crd.Spec.Versions {
					for _, path := range [][]string{
						{"spec", "expose"},
						{"spec", "exposeReplicas"},
						{"spec", "proxy", "pgBouncer", "expose"},
						{"spec", "logicalReplicas", "[]", "expose"},
					} {
						schema := *version.Schema.OpenAPIV3Schema
						for _, key := range path {
							if key == "[]" {
								require.NotNil(t, schema.Items)
								require.NotNil(t, schema.Items.Schema)
								schema = *schema.Items.Schema
							} else {
								schema = schema.Properties[key]
							}
						}
						for _, field := range []string{"internalTrafficPolicy", "externalTrafficPolicy"} {
							prop, ok := schema.Properties[field]
							require.True(t, ok, "%s: %v.%s", version.Name, path, field)
							require.Equal(t, "string", prop.Type)
							require.NotContains(t, schema.Required, field)
							var values []string
							for _, value := range prop.Enum {
								var decoded string
								require.NoError(t, json.Unmarshal(value.Raw, &decoded))
								values = append(values, decoded)
							}
							require.ElementsMatch(t, []string{"Cluster", "Local"}, values)
						}
					}
				}
			}
			require.True(t, found, "PerconaPGCluster schema missing")
		})
	}
}
