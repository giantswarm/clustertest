package vcluster

import (
	"context"
	"encoding/json"
	"testing"

	helmv2 "github.com/fluxcd/helm-controller/api/v2"
	orgv1alpha1 "github.com/giantswarm/organization-operator/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"

	"github.com/giantswarm/clustertest/v5/pkg/client"
	"github.com/giantswarm/clustertest/v5/pkg/env"
	"github.com/giantswarm/clustertest/v5/pkg/helmrelease"
	"github.com/giantswarm/clustertest/v5/pkg/organization"
)

func lookup(t *testing.T, values map[string]any, path ...string) any {
	t.Helper()
	var cur any = values
	for _, key := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			t.Fatalf("value at %v is not a map", path)
		}
		cur = m[key]
	}
	return cur
}

func TestBuild(t *testing.T) {
	org := organization.New("t-abc")
	res, err := Build(Config{
		Name:         "t-vc",
		Organization: org,
		Values:       "controlPlane:\n  distro:\n    k8s:\n      image:\n        tag: v1.35.0\nsync:\n  toHost:\n    ingresses:\n      enabled: true\n",
	})
	if err != nil {
		t.Fatal(err)
	}

	hr := res.HelmRelease
	if hr.Name != "t-vc" || hr.Namespace != "org-t-abc" || hr.Spec.ReleaseName != "t-vc" {
		t.Errorf("unexpected HelmRelease identity %s/%s (release %s)", hr.Namespace, hr.Name, hr.Spec.ReleaseName)
	}
	if hr.Spec.KubeConfig != nil {
		t.Errorf("the vcluster HelmRelease must install into the MC, got a kubeConfig")
	}
	if hr.Labels[LabelE2EVCluster] != "t-vc" {
		t.Errorf("HelmRelease label %s = %q", LabelE2EVCluster, hr.Labels[LabelE2EVCluster])
	}
	chart := hr.Spec.Chart.Spec
	if chart.Chart != DefaultChartName || chart.Version != DefaultChartVersion || chart.SourceRef.Kind != "HelmRepository" || chart.SourceRef.Name != SourceName {
		t.Errorf("unexpected chart %+v", chart)
	}
	if !IsVClusterHelmRelease(hr) {
		t.Errorf("IsVClusterHelmRelease is false for the built HelmRelease")
	}

	values := map[string]any{}
	if err := json.Unmarshal(hr.Spec.Values.Raw, &values); err != nil {
		t.Fatal(err)
	}
	if got := lookup(t, values, "exportKubeConfig", "server"); got != "https://t-vc.org-t-abc.svc:443" {
		t.Errorf("exportKubeConfig.server = %v", got)
	}
	if got := lookup(t, values, "controlPlane", "proxy", "extraSANs"); len(got.([]any)) != 1 || got.([]any)[0] != "t-vc.org-t-abc.svc" {
		t.Errorf("controlPlane.proxy.extraSANs = %v", got)
	}
	if got := lookup(t, values, "controlPlane", "distro", "k8s", "image", "tag"); got != "v1.35.0" {
		t.Errorf("the cluster values should override the Kubernetes version, got %v", got)
	}
	if got := lookup(t, values, "controlPlane", "distro", "k8s", "securityContext", "runAsNonRoot"); got != true {
		t.Errorf("hardened distro securityContext lost in the merge, got %v", got)
	}
	if got := lookup(t, values, "controlPlane", "statefulSet", "persistence", "volumeClaim", "enabled"); got != false {
		t.Errorf("persistence should be disabled, got %v", got)
	}
	if got := lookup(t, values, "sync", "toHost", "ingresses", "enabled"); got != true {
		t.Errorf("extra values not merged, got %v", got)
	}

	quota := res.ResourceQuota.Spec.Hard
	for _, name := range []corev1.ResourceName{corev1.ResourceServicesLoadBalancers, corev1.ResourceServicesNodePorts} {
		if q, ok := quota[name]; !ok || !q.IsZero() {
			t.Errorf("quota %s should be 0, got %v", name, quota[name])
		}
	}
	if res.ResourceQuota.Namespace != "org-t-abc" || res.LimitRange.Namespace != "org-t-abc" {
		t.Errorf("quota and limit range must live in the org namespace")
	}

	if res.Source.Kind != helmrelease.SourceKindHelmRepository || res.Source.URL != DefaultRepositoryURL || res.Source.Namespace != "org-t-abc" {
		t.Errorf("unexpected source %+v", res.Source)
	}

	cm := res.ClusterValues
	if cm.Name != "t-vc-cluster-values" {
		t.Errorf("cluster values ConfigMap name = %s", cm.Name)
	}
	clusterValues := map[string]any{}
	if err := yaml.Unmarshal([]byte(cm.Data["values"]), &clusterValues); err != nil {
		t.Fatal(err)
	}
	if clusterValues["clusterID"] != "t-vc" || clusterValues["provider"] != "vcluster" || clusterValues["baseDomain"] == "" {
		t.Errorf("unexpected cluster values %v", clusterValues)
	}
}

func TestBuildRequiresNameAndOrg(t *testing.T) {
	if _, err := Build(Config{Name: "t-vc"}); err == nil {
		t.Error("expected an error without an organization")
	}
}

func TestLabelOrg(t *testing.T) {
	org := organization.New("t-abc")
	LabelOrg(org, "t-vc", true)

	orgCR, err := org.Build()
	if err != nil {
		t.Fatal(err)
	}
	if orgCR.Labels[LabelE2EVCluster] != "t-vc" {
		t.Errorf("org label = %q", orgCR.Labels[LabelE2EVCluster])
	}
	if orgCR.Annotations[AnnotationKeep] != "true" {
		t.Errorf("org keep annotation missing")
	}
	if _, ok := orgCR.Annotations["e2e-test-cleanup"]; !ok {
		t.Errorf("the delete annotation must be kept")
	}
}

func TestKubeconfigSecret(t *testing.T) {
	kubeconfig := clientcmdapi.Config{
		Clusters: []clientcmdapi.NamedCluster{{Name: "my-vcluster", Cluster: clientcmdapi.Cluster{Server: "https://localhost:8443", CertificateAuthorityData: []byte("ca")}}},
	}
	raw, err := yaml.Marshal(kubeconfig)
	if err != nil {
		t.Fatal(err)
	}

	vcSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "vc-t-vc", Namespace: "org-t-abc"},
		Data:       map[string][]byte{"config": raw},
	}

	secret, err := KubeconfigSecret("t-vc", "org-t-abc", vcSecret)
	if err != nil {
		t.Fatal(err)
	}
	if secret.Name != "t-vc-kubeconfig" || secret.Namespace != "org-t-abc" {
		t.Errorf("unexpected secret %s/%s", secret.Namespace, secret.Name)
	}

	got := clientcmdapi.Config{}
	if err := yaml.Unmarshal(secret.Data["value"], &got); err != nil {
		t.Fatal(err)
	}
	if got.Clusters[0].Cluster.Server != "https://t-vc.org-t-abc.svc:443" {
		t.Errorf("server = %s", got.Clusters[0].Cluster.Server)
	}
	if string(got.Clusters[0].Cluster.CertificateAuthorityData) != "ca" {
		t.Errorf("CA data lost")
	}

	if _, err := KubeconfigSecret("t-vc", "org-t-abc", &corev1.Secret{}); err == nil {
		t.Error("expected an error for a secret without a kubeconfig")
	}
}

func TestIsVClusterHelmRelease(t *testing.T) {
	other := &helmv2.HelmRelease{Spec: helmv2.HelmReleaseSpec{Chart: &helmv2.HelmChartTemplate{Spec: helmv2.HelmChartTemplateSpec{Chart: "hello-world"}}}}
	if IsVClusterHelmRelease(other) {
		t.Error("an app HelmRelease is not a vcluster")
	}
	if IsVClusterHelmRelease(&helmv2.HelmRelease{}) {
		t.Error("a HelmRelease using chartRef is not a vcluster")
	}
}

func TestCountAndMaxConcurrent(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = orgv1alpha1.AddToScheme(scheme)

	now := metav1.Now()
	orgs := []runtime.Object{
		&orgv1alpha1.Organization{ObjectMeta: metav1.ObjectMeta{Name: "a", Labels: map[string]string{LabelE2EVCluster: "a"}}},
		&orgv1alpha1.Organization{ObjectMeta: metav1.ObjectMeta{Name: "b", Labels: map[string]string{LabelE2EVCluster: "b"}}},
		&orgv1alpha1.Organization{ObjectMeta: metav1.ObjectMeta{Name: "c", Labels: map[string]string{LabelE2EVCluster: "c"}, DeletionTimestamp: &now, Finalizers: []string{"x"}}},
		&orgv1alpha1.Organization{ObjectMeta: metav1.ObjectMeta{Name: "capa-test"}},
	}
	mc := &client.Client{Client: fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(orgs...).Build()}

	count, err := Count(context.Background(), mc)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("Count = %d, want 2", count)
	}

	if err := WaitForSlot(context.Background(), mc, 3); err != nil {
		t.Errorf("WaitForSlot below the cap: %v", err)
	}

	t.Setenv(env.VClusterMaxConcurrent, "4")
	if MaxConcurrent() != 4 {
		t.Errorf("MaxConcurrent = %d, want 4", MaxConcurrent())
	}
	t.Setenv(env.VClusterMaxConcurrent, "nope")
	if MaxConcurrent() != DefaultMaxConcurrent {
		t.Errorf("MaxConcurrent = %d, want the default", MaxConcurrent())
	}
}
