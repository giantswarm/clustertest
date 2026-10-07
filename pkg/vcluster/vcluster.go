package vcluster

import (
	"encoding/json"
	"fmt"
	"time"

	"dario.cat/mergo"
	helmv2 "github.com/fluxcd/helm-controller/api/v2"
	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api/v1"
	"sigs.k8s.io/yaml"

	"github.com/giantswarm/clustertest/v5/pkg/helmrelease"
	"github.com/giantswarm/clustertest/v5/pkg/organization"
	"github.com/giantswarm/clustertest/v5/pkg/utils"
)

const (
	// LabelE2EVCluster is set to the vcluster name on the Organization, its namespace and
	// the vcluster HelmRelease.
	LabelE2EVCluster = "giantswarm.io/e2e-vcluster"
	// AnnotationKeep is set on the Organization and its namespace when the cluster is
	// meant to outlive the test run (`E2E_WC_KEEP`). The cleanup of leaked vclusters then
	// gives it a longer TTL.
	AnnotationKeep = "giantswarm.io/keep"

	// DefaultChartName is the name of the upstream vcluster chart.
	DefaultChartName = "vcluster"
	// DefaultChartVersion is the vcluster chart version installed unless the cluster asks
	// for another one.
	DefaultChartVersion = "0.37.2"
	// DefaultRepositoryURL is the Helm repository the vcluster chart is pulled from.
	DefaultRepositoryURL = "https://charts.loft.sh"
	// DefaultKubernetesVersion is the Kubernetes version the vcluster runs.
	DefaultKubernetesVersion = "v1.36.0"

	// ServicePort is the port of the vcluster API Service.
	ServicePort = 443

	// SourceName is the name of the HelmRepository the vcluster HelmRelease pulls from.
	SourceName = "vcluster"

	// kubeconfigSecretKey is the key vcluster writes its kubeconfig under in `vc-<name>`.
	kubeconfigSecretKey = "config"
)

// DefaultQuota is the ResourceQuota applied to the org namespace. It covers the vcluster
// itself and every pod it syncs. LoadBalancer and NodePort Services are forbidden: vcluster
// syncs them onto the management cluster, where they would create real cloud load balancers.
func DefaultQuota() corev1.ResourceList {
	return corev1.ResourceList{
		corev1.ResourceRequestsCPU:           resource.MustParse("2"),
		corev1.ResourceRequestsMemory:        resource.MustParse("4Gi"),
		corev1.ResourceServicesLoadBalancers: resource.MustParse("0"),
		corev1.ResourceServicesNodePorts:     resource.MustParse("0"),
	}
}

// DefaultContainerRequests is set as the default request of containers that have none. A
// quota on requests rejects pods without requests, and apps under test don't always set them.
func DefaultContainerRequests() corev1.ResourceList {
	return corev1.ResourceList{
		corev1.ResourceCPU:    resource.MustParse("50m"),
		corev1.ResourceMemory: resource.MustParse("64Mi"),
	}
}

// defaultValues are the hardened chart values: non-root, RuntimeDefault seccomp, all
// capabilities dropped, no persistence and embedded SQLite.
const defaultValues = `
controlPlane:
  distro:
    k8s:
      enabled: true
      securityContext:
        allowPrivilegeEscalation: false
        runAsNonRoot: true
        capabilities:
          drop: [ALL]
        seccompProfile:
          type: RuntimeDefault
  backingStore:
    database:
      embedded:
        enabled: true
  statefulSet:
    image:
      repository: loft-sh/vcluster-oss
    persistence:
      volumeClaim:
        enabled: false
    security:
      podSecurityContext:
        runAsNonRoot: true
        runAsUser: 1000
        runAsGroup: 1000
        fsGroup: 1000
        seccompProfile:
          type: RuntimeDefault
      containerSecurityContext:
        allowPrivilegeEscalation: false
        runAsNonRoot: true
        runAsUser: 1000
        runAsGroup: 1000
        capabilities:
          drop: [ALL]
        seccompProfile:
          type: RuntimeDefault
  coredns:
    security:
      podSecurityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
        seccompProfile:
          type: RuntimeDefault
      containerSecurityContext:
        allowPrivilegeEscalation: false
        capabilities:
          add: [NET_BIND_SERVICE]
          drop: [ALL]
`

// Config describes one test vcluster. Only Name and Organization are required.
type Config struct {
	Name         string
	Organization *organization.Org

	// ChartName defaults to [DefaultChartName].
	ChartName string
	// ChartVersion defaults to [DefaultChartVersion].
	ChartVersion string
	// RepositoryURL defaults to [DefaultRepositoryURL]. An `oci://` URL is supported.
	RepositoryURL string
	// KubernetesVersion defaults to [DefaultKubernetesVersion].
	KubernetesVersion string
	// Values are chart values merged over the defaults.
	Values string
	// Quota defaults to [DefaultQuota].
	Quota corev1.ResourceList
	// Keep marks the cluster to outlive the test run, see [AnnotationKeep].
	Keep bool
}

func (c Config) withDefaults() Config {
	if c.ChartName == "" {
		c.ChartName = DefaultChartName
	}
	if c.ChartVersion == "" {
		c.ChartVersion = DefaultChartVersion
	}
	if c.RepositoryURL == "" {
		c.RepositoryURL = DefaultRepositoryURL
	}
	if c.KubernetesVersion == "" {
		c.KubernetesVersion = DefaultKubernetesVersion
	}
	if c.Quota == nil {
		c.Quota = DefaultQuota()
	}
	return c
}

// Resources are the objects that make up one test vcluster, apart from the Organization.
type Resources struct {
	ResourceQuota *corev1.ResourceQuota
	LimitRange    *corev1.LimitRange
	Source        helmrelease.Source
	HelmRelease   *helmv2.HelmRelease
	ClusterValues *corev1.ConfigMap
}

// LabelOrg sets the vcluster label, and the keep annotation if asked for, on the
// Organization CR. Call it before the Organization is created.
func LabelOrg(org *organization.Org, name string, keep bool) {
	org.WithLabel(LabelE2EVCluster, name)
	if keep {
		org.WithAnnotation(AnnotationKeep, "true")
	}
}

// ServiceURL is the in-cluster URL of the vcluster API on the management cluster.
func ServiceURL(name, namespace string) string {
	return fmt.Sprintf("https://%s.%s.svc:%d", name, namespace, ServicePort)
}

// KubeconfigSecretName is the name of the secret Flux and clustertest read the cluster
// kubeconfig from.
func KubeconfigSecretName(name string) string {
	return fmt.Sprintf("%s-kubeconfig", name)
}

// ClusterValuesName is the name of the cluster values ConfigMap.
func ClusterValuesName(name string) string {
	return fmt.Sprintf("%s-cluster-values", name)
}

// VClusterSecretName is the name of the secret vcluster writes its own kubeconfig to.
func VClusterSecretName(name string) string {
	return fmt.Sprintf("vc-%s", name)
}

// Build returns the resources for the vcluster described by cfg.
func Build(cfg Config) (*Resources, error) {
	if cfg.Name == "" || cfg.Organization == nil {
		return nil, fmt.Errorf("a vcluster needs a name and an organization")
	}
	cfg = cfg.withDefaults()
	namespace := cfg.Organization.GetNamespace()

	labels := utils.GetBaseLabels()
	labels[LabelE2EVCluster] = cfg.Name

	values, err := chartValues(cfg)
	if err != nil {
		return nil, err
	}

	return &Resources{
		ResourceQuota: &corev1.ResourceQuota{
			TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "ResourceQuota"},
			ObjectMeta: metav1.ObjectMeta{Name: cfg.Name, Namespace: namespace, Labels: labels},
			Spec:       corev1.ResourceQuotaSpec{Hard: cfg.Quota},
		},
		LimitRange: &corev1.LimitRange{
			TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "LimitRange"},
			ObjectMeta: metav1.ObjectMeta{Name: cfg.Name, Namespace: namespace, Labels: labels},
			Spec: corev1.LimitRangeSpec{
				Limits: []corev1.LimitRangeItem{{
					Type:           corev1.LimitTypeContainer,
					DefaultRequest: DefaultContainerRequests(),
				}},
			},
		},
		Source: helmrelease.Source{
			Kind:      helmrelease.SourceKindHelmRepository,
			Name:      SourceName,
			Namespace: namespace,
			ChartName: cfg.ChartName,
			URL:       cfg.RepositoryURL,
		},
		HelmRelease: &helmv2.HelmRelease{
			TypeMeta:   metav1.TypeMeta{APIVersion: helmv2.GroupVersion.String(), Kind: helmv2.HelmReleaseKind},
			ObjectMeta: metav1.ObjectMeta{Name: cfg.Name, Namespace: namespace, Labels: labels},
			Spec: helmv2.HelmReleaseSpec{
				Interval:    metav1.Duration{Duration: 1 * time.Minute},
				ReleaseName: cfg.Name,
				Chart: &helmv2.HelmChartTemplate{
					Spec: helmv2.HelmChartTemplateSpec{
						Chart:   cfg.ChartName,
						Version: cfg.ChartVersion,
						SourceRef: helmv2.CrossNamespaceObjectReference{
							Kind: string(helmrelease.SourceKindHelmRepository),
							Name: SourceName,
						},
					},
				},
				Install: &helmv2.Install{
					Remediation: &helmv2.InstallRemediation{Retries: 3},
				},
				Values: values,
			},
		},
		ClusterValues: &corev1.ConfigMap{
			TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "ConfigMap"},
			ObjectMeta: metav1.ObjectMeta{Name: ClusterValuesName(cfg.Name), Namespace: namespace, Labels: labels},
			Data: map[string]string{
				"values": fmt.Sprintf("clusterID: %s\nprovider: vcluster\nbaseDomain: %s.vcluster.local\n", cfg.Name, cfg.Name),
			},
		},
	}, nil
}

// chartValues renders the default values, pins the Kubernetes version, points the exported
// kubeconfig at the in-cluster Service and adds it to the certificate, then merges cfg.Values
// over the result.
func chartValues(cfg Config) (*apiextensionsv1.JSON, error) {
	values := map[string]any{}
	if err := yaml.Unmarshal([]byte(defaultValues), &values); err != nil {
		return nil, fmt.Errorf("parsing default vcluster values: %w", err)
	}

	pinned := map[string]any{
		"controlPlane": map[string]any{
			"distro": map[string]any{
				"k8s": map[string]any{
					"image": map[string]any{"tag": cfg.KubernetesVersion},
				},
			},
		},
		"exportKubeConfig": map[string]any{
			"server": ServiceURL(cfg.Name, cfg.Organization.GetNamespace()),
		},
	}
	// The certificate covers `<name>.<namespace>` but not the `.svc` name Flux connects to.
	pinned["controlPlane"].(map[string]any)["proxy"] = map[string]any{
		"extraSANs": []any{fmt.Sprintf("%s.%s.svc", cfg.Name, cfg.Organization.GetNamespace())},
	}
	if err := mergo.Merge(&values, pinned, mergo.WithOverride); err != nil {
		return nil, err
	}

	extra := map[string]any{}
	if err := yaml.Unmarshal([]byte(cfg.Values), &extra); err != nil {
		return nil, fmt.Errorf("parsing vcluster values: %w", err)
	}
	if err := mergo.Merge(&values, extra, mergo.WithOverride); err != nil {
		return nil, err
	}

	raw, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	return &apiextensionsv1.JSON{Raw: raw}, nil
}

// KubeconfigFromSecret returns the kubeconfig in the `vc-<name>` secret written by
// vcluster, with its server replaced by the given one.
func KubeconfigFromSecret(secret *corev1.Secret, server string) ([]byte, error) {
	data := secret.Data[kubeconfigSecretKey]
	if len(data) == 0 {
		return nil, fmt.Errorf("secret '%s/%s' has no '%s' key yet", secret.Namespace, secret.Name, kubeconfigSecretKey)
	}

	kubeconfig := clientcmdapi.Config{}
	if err := yaml.Unmarshal(data, &kubeconfig); err != nil {
		return nil, fmt.Errorf("parsing kubeconfig in secret '%s/%s': %w", secret.Namespace, secret.Name, err)
	}
	if len(kubeconfig.Clusters) == 0 {
		return nil, fmt.Errorf("kubeconfig in secret '%s/%s' has no cluster", secret.Namespace, secret.Name)
	}
	for i := range kubeconfig.Clusters {
		kubeconfig.Clusters[i].Cluster.Server = server
	}

	return yaml.Marshal(kubeconfig)
}

// KubeconfigSecret returns the `<name>-kubeconfig` secret Flux uses to reach the vcluster,
// built from the `vc-<name>` secret and pointing at the in-cluster Service.
func KubeconfigSecret(name, namespace string, vclusterSecret *corev1.Secret) (*corev1.Secret, error) {
	kubeconfig, err := KubeconfigFromSecret(vclusterSecret, ServiceURL(name, namespace))
	if err != nil {
		return nil, err
	}

	labels := utils.GetBaseLabels()
	labels[LabelE2EVCluster] = name

	return &corev1.Secret{
		TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
		ObjectMeta: metav1.ObjectMeta{Name: KubeconfigSecretName(name), Namespace: namespace, Labels: labels},
		Data:       map[string][]byte{"value": kubeconfig},
	}, nil
}

// IsVClusterHelmRelease reports whether the HelmRelease is a test vcluster.
func IsVClusterHelmRelease(hr *helmv2.HelmRelease) bool {
	if _, ok := hr.Labels[LabelE2EVCluster]; ok {
		return true
	}
	return hr.Spec.Chart != nil && hr.Spec.Chart.Spec.Chart == DefaultChartName
}
