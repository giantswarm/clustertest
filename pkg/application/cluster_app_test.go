package application

import (
	"testing"
)

func TestClusterAppDefaults(t *testing.T) {
	clusterName := "example"
	cluster := NewClusterApp(clusterName, ProviderAWS)

	if cluster.Name != clusterName {
		t.Errorf("Cluster name not as expected. Expected %s, Actual: %s", clusterName, cluster.Name)
	}

	if cluster.ClusterApp.Organization.GetNamespace() != cluster.GetNamespace() {
		t.Errorf("ClusterApp namespace not as expected. Expected %s, Actual: %s", cluster.GetNamespace(), cluster.ClusterApp.Organization.GetNamespace())
	}
}

func TestVClusterHasNoReleaseOrDefaultApps(t *testing.T) {
	cluster := NewClusterApp("example", ProviderVCluster)

	if cluster.ClusterApp.AppName != "vcluster" {
		t.Errorf("ClusterApp should be the vcluster chart, got %s", cluster.ClusterApp.AppName)
	}

	isDefault, err := cluster.IsDefaultApp(*New("example-cilium", "cilium"))
	if err != nil {
		t.Fatal(err)
	}
	if isDefault {
		t.Error("a vcluster has no default apps")
	}

	built, err := cluster.Build()
	if err != nil {
		t.Fatal(err)
	}
	if built.Release != nil || built.Cluster != nil {
		t.Error("a vcluster builds neither a Release nor a cluster App")
	}
}
