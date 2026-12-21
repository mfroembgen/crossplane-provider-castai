package config

import (
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
)

func configureFork(p *config.Provider, generation bool) {
	p.AddResourceConfigurator("castai_autoscaler_policies", func(r *config.Resource) {
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, "soft_zonal_topology_spreading_enabled")
	})
	p.AddResourceConfigurator("castai_gke_cluster", func(r *config.Resource) {
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, "target_service_account_email", "castai_service_account_email")
	})
	p.AddResourceConfigurator("castai_sso_connection", func(r *config.Resource) {
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, "block_invitations", "default_role_id")
	})
	if generation {
		p.AddResourceConfigurator("castai_node_configuration", func(r *config.Resource) {
			if r.MetaResource != nil {
				delete(r.MetaResource.ArgumentDocs, "enable_private_nodes")
			}
		})
		p.AddResourceConfigurator("castai_workload_scaling_policy", configureNativeHPA)
	}
}

func configureNativeHPA(r *config.Resource) {
	const hpaSpecPath = "hpa_settings.native_hpa_spec."
	const behaviorPath = hpaSpecPath + "behavior."
	if r.MetaResource != nil && r.MetaResource.ArgumentDocs != nil {
		r.MetaResource.Description = strings.NewReplacer(
			"hpa_settings", "hpaSettings",
			"Removing a previously configured block requests removal of those settings.",
			"Late initialization can restore previously tracked HPA settings removed from the spec.",
		).Replace(r.MetaResource.Description)
		docs := r.MetaResource.ArgumentDocs
		docs["startup.period_seconds"] = "(Number)"
		docs[hpaSpecPath+"metrics.type"] = "(String) Set to RESOURCE."
		docs[hpaSpecPath+"metrics.resource.name"] = "(String) Resource name, such as cpu or memory."
		docs[hpaSpecPath+"metrics.resource.target.type"] = "(String) Set to UTILIZATION."
		for _, direction := range []string{"scale_down", "scale_up"} {
			docs[behaviorPath+direction+".policies.type"] = "(String) PODS_SCALING_POLICY or PERCENT_SCALING_POLICY."
			docs[behaviorPath+direction+".policies.value"] = "(Number)"
		}
	}

	crdFieldNames := strings.NewReplacer("scale_up", "scaleUp", "scale_down", "scaleDown", "max_replicas", "maxReplicas")
	for _, path := range []string{
		hpaSpecPath + "behavior",
		hpaSpecPath + "min_replicas",
		behaviorPath + "scale_down.stabilization_window_seconds",
		behaviorPath + "scale_up.stabilization_window_seconds",
	} {
		field := config.GetSchema(r.TerraformResource, path)
		field.Description = crdFieldNames.Replace(field.Description)
		if r.MetaResource != nil && r.MetaResource.ArgumentDocs != nil {
			docs := r.MetaResource.ArgumentDocs
			fieldName := path[strings.LastIndexByte(path, '.')+1:]
			docs[path] = crdFieldNames.Replace(docs[fieldName])
		}
	}

	window := config.GetSchema(r.TerraformResource, behaviorPath+"scale_down.stabilization_window_seconds")
	window.Description += "\n+upjet:crd:field:JSONTag=stabilizationWindowSeconds\n+optional"
}
