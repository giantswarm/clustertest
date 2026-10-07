// Package vcluster builds and checks the resources for a test vcluster on a management cluster.
//
// A test vcluster is a Flux HelmRelease of the upstream vcluster chart, installed into the
// org namespace of an Organization created for that one run. Everything for the run lives in
// that namespace: the HelmRelease and its source, the vcluster and the pods it syncs onto
// the management cluster, a ResourceQuota, the `<name>-kubeconfig` secret Flux uses to reach
// the vcluster, and a minimal `<name>-cluster-values` ConfigMap.
//
// The Organization and its namespace are labelled with [LabelE2EVCluster], which is how
// [WaitForSlot] counts the vclusters on a management cluster and how the cleanup of leaked
// vclusters finds them.
//
// The lifecycle itself is driven by `clustertest.Framework` when a Cluster's provider is
// `application.ProviderVCluster`; this package only holds the building blocks.
package vcluster
