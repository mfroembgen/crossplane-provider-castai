package config_test

import (
	"encoding/json"
	"testing"

	"github.com/crossplane/upjet/v2/pkg/resource"

	cluster "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
	namespaced "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1"
)

func TestLateInitializationPreservesOmittedSettings(t *testing.T) {
	for _, tc := range []struct {
		name                string
		cluster, namespaced resource.Terraformed
		spec                string
		observation         string
		omitted             []string
	}{
		{
			name:        "credentials do not acquire conflicting impersonation settings",
			cluster:     &cluster.GkeCluster{},
			namespaced:  &namespaced.GkeCluster{},
			spec:        `{"spec":{"forProvider":{"credentialsJsonSecretRef":{"name":"gcp-credentials","namespace":"default","key":"credentials"}}}}`,
			observation: `{"target_service_account_email":"target@example.invalid","castai_service_account_email":"delegate@example.invalid"}`,
			omitted:     []string{"target_service_account_email", "castai_service_account_email"},
		},
		{
			name:        "omitted networking mode remains externally managed",
			cluster:     &cluster.NodeTemplate{},
			namespaced:  &namespaced.NodeTemplate{},
			spec:        `{"spec":{"forProvider":{}}}`,
			observation: `{"clm_networking_mode":"tc"}`,
			omitted:     []string{"clm_networking_mode"},
		},
		{
			name:        "omitted soft zonal spreading remains externally managed",
			cluster:     &cluster.AutoScalerPolicies{},
			namespaced:  &namespaced.AutoScalerPolicies{},
			spec:        `{"spec":{"forProvider":{}}}`,
			observation: `{"soft_zonal_topology_spreading_enabled":true}`,
			omitted:     []string{"soft_zonal_topology_spreading_enabled"},
		},
		{
			name:        "omitted SSO invitation and default role settings remain externally managed",
			cluster:     &cluster.SSOConnection{},
			namespaced:  &namespaced.SSOConnection{},
			spec:        `{"spec":{"forProvider":{}}}`,
			observation: `{"block_invitations":true,"default_role_id":"role-a"}`,
			omitted:     []string{"block_invitations", "default_role_id"},
		},
	} {
		for scope, obj := range map[string]resource.Terraformed{"cluster": tc.cluster, "namespaced": tc.namespaced} {
			t.Run(tc.name+"/"+scope, func(t *testing.T) {
				if err := json.Unmarshal([]byte(tc.spec), obj); err != nil {
					t.Fatal(err)
				}
				if _, err := obj.LateInitialize([]byte(tc.observation)); err != nil {
					t.Fatal(err)
				}
				parameters, err := obj.GetParameters()
				if err != nil {
					t.Fatal(err)
				}
				for _, key := range tc.omitted {
					if _, present := parameters[key]; present {
						t.Errorf("late initialization took ownership of omitted setting %s", key)
					}
				}
			})
		}
	}
}
