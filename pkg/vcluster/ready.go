package vcluster

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	cr "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/giantswarm/clustertest/v5/pkg/client"
	"github.com/giantswarm/clustertest/v5/pkg/logger"
	"github.com/giantswarm/clustertest/v5/pkg/wait"
)

// IsAPIReady returns a WaitCondition that becomes true once the vcluster API answers
// `/readyz` and CoreDNS is Running inside it. Nodes are not checked: a vcluster only shows
// the nodes its pods are scheduled on.
func IsAPIReady(ctx context.Context, wcClient *client.Client) wait.WaitCondition {
	return func() (bool, error) {
		if err := wcClient.CheckReadyz(ctx); err != nil {
			logger.Log("vcluster API not ready yet: %v", err)
			return false, nil
		}

		pods := &corev1.PodList{}
		if err := wcClient.List(ctx, pods, cr.InNamespace("kube-system"), cr.MatchingLabels{"k8s-app": "vcluster-kube-dns"}); err != nil {
			logger.Log("Failed to list CoreDNS pods in the vcluster: %v", err)
			return false, nil
		}
		for _, pod := range pods.Items {
			if pod.Status.Phase == corev1.PodRunning {
				logger.Log("vcluster API is ready and CoreDNS is Running")
				return true, nil
			}
		}

		logger.Log("CoreDNS not Running in the vcluster yet")
		return false, nil
	}
}
