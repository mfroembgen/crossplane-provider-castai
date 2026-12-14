package workloadscalingpolicy

import (
	"strings"

	"github.com/crossplane/upjet/pkg/config"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("castai_workload_scaling_policy", func(r *config.Resource) {
		r.ShortGroup = ""
		r.Kind = "ScalingPolicy"
		r.LateInitializer.IgnoredFields = []string{"anomaly_detection.infinite_memory_scaling"}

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
			docs[behaviorPath+"scale_down.policies.value"] = "(Number)"
			docs[behaviorPath+"scale_up.policies.value"] = "(Number)"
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

		// An omitted scale-down window means 300 s, so late initialization
		// must keep an observed 0 instead of dropping it as empty.
		window := config.GetSchema(r.TerraformResource, behaviorPath+"scale_down.stabilization_window_seconds")
		window.Description += "\n+upjet:crd:field:JSONTag=stabilizationWindowSeconds,omitzero\n+optional"
	})
}
