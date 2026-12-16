package kubernetesnodepool

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/numspot/terraform-provider-numspot/v2/internal/sdk/api"
	"github.com/numspot/terraform-provider-numspot/v2/internal/services/kubernetesnodepool/resource_kubernetes_nodepool"
	"github.com/numspot/terraform-provider-numspot/v2/internal/utils"
)

// createTimeout extracts the optional create timeout from the synthetic
// timeouts {} block and returns it as a *time.Duration for
// core.CreateKubernetesNodePool. It returns nil when the value is unset/unknown
// or malformed, in which case the core falls back to its default retry timeout
// (1h — node pools provision their underlying machines for up to ~1h).
func createTimeout(plan *resource_kubernetes_nodepool.KubernetesNodepoolModel) *time.Duration {
	if plan == nil || plan.Timeouts.IsNull() || plan.Timeouts.Create.IsNull() || plan.Timeouts.Create.IsUnknown() {
		return nil
	}
	d, err := time.ParseDuration(plan.Timeouts.Create.ValueString())
	if err != nil {
		return nil
	}
	return &d
}

func createTaintsBody(ctx context.Context, taints types.Set, diags *diag.Diagnostics) *[]api.KubernetesTaint {
	items := utils.TfSetToGenericList(func(t resource_kubernetes_nodepool.TaintsValue) api.KubernetesTaint {
		return api.KubernetesTaint{
			Effect: api.KubernetesTaintEffect(t.Effect.ValueString()),
			Key:    t.Key.ValueString(),
			Value:  t.Value.ValueStringPointer(),
		}
	}, ctx, taints, diags)
	if len(items) == 0 {
		return nil
	}
	return &items
}
