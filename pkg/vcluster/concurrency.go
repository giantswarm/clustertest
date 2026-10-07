package vcluster

import (
	"context"
	"os"
	"strconv"
	"time"

	orgv1alpha1 "github.com/giantswarm/organization-operator/api/v1alpha1"
	cr "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/giantswarm/clustertest/v5/pkg/client"
	"github.com/giantswarm/clustertest/v5/pkg/env"
	"github.com/giantswarm/clustertest/v5/pkg/logger"
	"github.com/giantswarm/clustertest/v5/pkg/wait"
)

// DefaultMaxConcurrent is how many test vclusters may exist on a management cluster at
// once, unless `E2E_VCLUSTER_MAX_CONCURRENT` says otherwise.
const DefaultMaxConcurrent = 10

// MaxConcurrent returns the cap on concurrent test vclusters.
func MaxConcurrent() int {
	if v, err := strconv.Atoi(os.Getenv(env.VClusterMaxConcurrent)); err == nil && v > 0 {
		return v
	}
	return DefaultMaxConcurrent
}

// Count returns how many test vclusters exist on the management cluster, counting the
// labelled Organizations that are not being deleted.
func Count(ctx context.Context, mcClient *client.Client) (int, error) {
	orgs := &orgv1alpha1.OrganizationList{}
	if err := mcClient.List(ctx, orgs, cr.HasLabels{LabelE2EVCluster}); err != nil {
		return 0, err
	}

	count := 0
	for _, org := range orgs.Items {
		if org.DeletionTimestamp == nil {
			count++
		}
	}
	return count, nil
}

// WaitForSlot blocks while maxConcurrent or more test vclusters exist on the management
// cluster, until ctx is done. Two runs checking at the same time can both pass, so the cap
// is approximate.
func WaitForSlot(ctx context.Context, mcClient *client.Client, maxConcurrent int) error {
	return wait.For(func() (bool, error) {
		count, err := Count(ctx, mcClient)
		if err != nil {
			logger.Log("Failed to count test vclusters: %v", err)
			return false, nil
		}
		if count >= maxConcurrent {
			logger.Log("%d test vclusters exist, the cap is %d: waiting for one to go away", count, maxConcurrent)
			return false, nil
		}
		return true, nil
	}, wait.WithContext(ctx), wait.WithInterval(30*time.Second))
}
