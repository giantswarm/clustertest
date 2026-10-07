package client

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"reflect"
	"strings"

	certmanager "github.com/cert-manager/cert-manager/pkg/api"
	helm "github.com/fluxcd/helm-controller/api/v2"
	sourcev1 "github.com/fluxcd/source-controller/api/v1"
	sourcev1beta2 "github.com/fluxcd/source-controller/api/v1beta2"
	applicationv1alpha1 "github.com/giantswarm/apiextensions-application/api/v1alpha1"
	orgv1alpha1 "github.com/giantswarm/organization-operator/api/v1alpha1"
	releasev1alpha1 "github.com/giantswarm/releases/sdk/api/v1alpha1"
	helmclient "github.com/mittwald/go-helm-client"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	_ "k8s.io/client-go/plugin/pkg/client/auth/oidc" // nolint
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api/v1"
	"k8s.io/kubectl/pkg/scheme"
	kubeadm "sigs.k8s.io/cluster-api/api/controlplane/kubeadm/v1beta2"
	capi "sigs.k8s.io/cluster-api/api/core/v1beta2"
	cr "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
	"sigs.k8s.io/yaml"

	"github.com/giantswarm/clustertest/v5/pkg/application"
	"github.com/giantswarm/clustertest/v5/pkg/logger"
)

// Client extends the client from controller-runtime
type Client struct {
	cr.Client

	config      *rest.Config
	clusterName string
}

// New creates a new Kubernetes client for the provided kubeconfig file
//
// The client is an extension of the client from controller-runtime and provides some additional helper functions.
// The creation of the client doesn't confirm connectivity to the cluster and REST discovery is set to lazy discovery
// so the client can be created while the cluster is still being set up.
func New(kubeconfigPath string) (*Client, error) {
	return NewWithContext(kubeconfigPath, "")
}

// NewFromRawKubeconfig is like New but takes in the string contents of a Kubeconfig and creates a client for it
//
// The client is an extension of the client from controller-runtime and provides some additional helper functions.
// The creation of the client doesn't confirm connectivity to the cluster and REST discovery is set to lazy discovery
// so the client can be created while the cluster is still being set up.
func NewFromRawKubeconfig(kubeconfig string) (*Client, error) {
	clusterName, err := getClusterNameFromKubeConfig([]byte(kubeconfig), "")
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster name - %v", err)
	}
	clientConfig, err := clientcmd.NewClientConfigFromBytes([]byte(kubeconfig))
	if err != nil {
		return nil, fmt.Errorf("failed to create config - %v", err)
	}
	restConfig, err := clientConfig.ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to create rest config - %v", err)
	}
	restConfig.ServerName, err = getTLSServerNameFromKubeConfig([]byte(kubeconfig))
	if err != nil {
		return nil, fmt.Errorf("failed to get TLS server name - %v", err)
	}

	return newClient(restConfig, clusterName)
}

// NewFromSecret creates a new Kubernetes client from a cluster kubeconfig found in a secret on the MC.
//
// The client is an extension of the client from controller-runtime and provides some additional helper functions.
// The creation of the client doesn't confirm connectivity to the cluster and REST discovery is set to lazy discovery
// so the client can be created while the cluster is still being set up.
func NewFromSecret(ctx context.Context, kubeClient *Client, clusterName string, namespace string) (*Client, error) {
	// Get kubeconfig.
	kubeconfig, err := kubeClient.GetClusterKubeConfig(ctx, clusterName, namespace)
	if err != nil {
		return nil, fmt.Errorf("failed to get kubeconfig: %w", err)
	}

	// Return new client from kubeconfig.
	return NewFromRawKubeconfig(kubeconfig)
}

// NewWithContext creates a new Kubernetes client for the provided kubeconfig file and changes the current context to the provided value
//
// The client is an extension of the client from controller-runtime and provides some additional helper functions.
// The creation of the client doesn't confirm connectivity to the cluster and REST discovery is set to lazy discovery
// so the client can be created while the cluster is still being set up.
func NewWithContext(kubeconfigPath string, contextName string) (*Client, error) {
	if kubeconfigPath == "" {
		return nil, fmt.Errorf("a kubeconfig file must be provided")
	}

	data, err := os.ReadFile(kubeconfigPath) // #nosec G304
	if err != nil {
		return nil, fmt.Errorf("failed to create context from kubeconfig file '%s' - %v", kubeconfigPath, err)
	}
	clusterName, err := getClusterNameFromKubeConfig(data, contextName)
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster name - %v", err)
	}

	// Allow falling back to the default context if not actually provided
	if contextName == "" {
		contextName, err = getCurrentContext(data)
		if err != nil {
			return nil, fmt.Errorf("failed to get current context name from kubeconfig - %v", err)
		}
	}

	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		&clientcmd.ClientConfigLoadingRules{ExplicitPath: kubeconfigPath},
		&clientcmd.ConfigOverrides{
			CurrentContext: contextName,
		},
	).ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to create config - %v", err)
	}

	return newClient(cfg, clusterName)
}

func newClient(config *rest.Config, clusterName string) (*Client, error) {
	// Tune QPS/Burst and install a retrying transport before the HTTP client is
	// built so all requests made through this client benefit from it.
	applyClientResilience(config)

	httpClient, err := rest.HTTPClientFor(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create http client - %v", err)
	}
	mapper, err := apiutil.NewDynamicRESTMapper(config, httpClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create new dynamic client - %v", err)
	}

	client, err := cr.New(config, cr.Options{Scheme: scheme.Scheme, Mapper: mapper})
	if err != nil {
		return nil, fmt.Errorf("failed to create new client - %v", err)
	}

	// Add known CRDs to scheme
	_ = applicationv1alpha1.AddToScheme(client.Scheme())
	_ = orgv1alpha1.AddToScheme(client.Scheme())
	_ = capi.AddToScheme(client.Scheme())
	_ = kubeadm.AddToScheme(client.Scheme())
	_ = releasev1alpha1.AddToScheme(client.Scheme())
	_ = certmanager.AddToScheme(client.Scheme())
	_ = helm.AddToScheme(client.Scheme())
	_ = sourcev1.AddToScheme(client.Scheme())
	_ = sourcev1beta2.AddToScheme(client.Scheme())
	_ = gatewayv1.AddToScheme(client.Scheme())

	return &Client{
		Client:      client,
		config:      config,
		clusterName: clusterName,
	}, nil
}

// getClusterNameFromKubeConfig gets the cluster name of the cluster selected for the provided context.
// The cluster name is the human-friendly name found in the KubeConfig.
// If an empty `contextName` is provided it will use the `CurrentContext` from the provided KubeConfig.
func getClusterNameFromKubeConfig(data []byte, contextName string) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("empty kubeconfig provided")
	}

	kubeconfig := clientcmdapi.Config{}
	err := yaml.Unmarshal(data, &kubeconfig)
	if err != nil {
		return "", err
	}

	// Default to the context in the kubeconfig if not provided
	if contextName == "" {
		contextName = kubeconfig.CurrentContext
	}

	clusterName := ""
	for _, context := range kubeconfig.Contexts {
		if context.Name == contextName {
			clusterName = context.Context.Cluster
			break
		}
	}

	return clusterName, nil
}

// getCurrentContext returns the set current context from the provided kubeconfig
func getCurrentContext(data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("empty kubeconfig provided")
	}

	kubeconfig := clientcmdapi.Config{}
	err := yaml.Unmarshal(data, &kubeconfig)
	if err != nil {
		return "", err
	}

	return kubeconfig.CurrentContext, nil
}

// getTLSServerNameFromKubeConfig gets the TLS server name of the cluster selected for the provided context.
// TLS server name is used to check server certificate, and is only valid for teleport kubeconfig.
func getTLSServerNameFromKubeConfig(data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("empty kubeconfig provided")
	}

	kubeconfig := clientcmdapi.Config{}
	err := yaml.Unmarshal(data, &kubeconfig)
	if err != nil {
		return "", err
	}

	tlsServerName := ""
	for _, cluster := range kubeconfig.Clusters {
		if cluster.Cluster.TLSServerName != "" {
			tlsServerName = cluster.Cluster.TLSServerName
			break
		}
	}

	return tlsServerName, nil
}

// CheckConnection attempts to connect to the clusters API server and returns an error if not successful.
// A successful connection is defined as a valid response from the api-server but not necessarily a success response.
// For example, both a "Not Found" and a "Forbidden" response from the server is still a valid, working connection to
// the cluster and doesn't cause this function to return an error.
func (c *Client) CheckConnection() error {
	var ns corev1.NamespaceList
	err := c.List(context.Background(), &ns)
	if isSuccessfulConnectionError(err) {
		// The API server did return but with a known error.
		// For now, we consider this a successful connection to the cluster.
		return nil
	}

	return err
}

// CheckReadyz calls the API server's `/readyz` endpoint and returns an error unless it
// reports the server as ready.
func (c *Client) CheckReadyz(ctx context.Context) error {
	clientset, err := kubernetes.NewForConfig(c.config)
	if err != nil {
		return err
	}

	body, err := clientset.Discovery().RESTClient().Get().AbsPath("/readyz").DoRaw(ctx)
	if err != nil {
		return fmt.Errorf("/readyz: %w (%s)", err, strings.TrimSpace(string(body)))
	}
	return nil
}

// GetClusterKubeConfig retrieves the kubeconfig from the secret associated with the provided cluster name.
func (c *Client) GetClusterKubeConfig(ctx context.Context, clusterName string, clusterNamespace string) (string, error) {
	// Get Teleport kubeconfig.
	kubeconfig, err := c.getTeleportKubeConfig(ctx, clusterName, "giantswarm")
	if err != nil {
		logger.Log("Failed to get Teleport kubeconfig, falling back to CAPI kubeconfig: %v", err)

		// Get CAPI kubeconfig.
		kubeconfig, err = c.getCAPIKubeConfig(ctx, clusterName, clusterNamespace)
		if err != nil {
			return "", fmt.Errorf("failed to get CAPI kubeconfig: %w", err)
		}
	}

	// Return kubeconfig.
	return kubeconfig, nil
}

// getTeleportKubeConfig retrieves the kubeconfig from the secret that is created by Teleport tbot on the MC.
func (c *Client) getTeleportKubeConfig(ctx context.Context, clusterName string, clusterNamespace string) (string, error) {
	// Concatenate kubeconfig Secret name.
	kubeconfigSecretName := fmt.Sprintf("teleport-%s-kubeconfig", clusterName)

	// Get kubeconfig Secret.
	var kubeconfigSecret corev1.Secret
	err := c.Get(ctx, types.NamespacedName{Name: kubeconfigSecretName, Namespace: clusterNamespace}, &kubeconfigSecret)
	if err != nil {
		return "", fmt.Errorf("failed to get Secret %s/%s: %w", clusterNamespace, kubeconfigSecretName, err)
	}

	// Check kubeconfig.
	if len(kubeconfigSecret.Data["kubeconfig.yaml"]) == 0 {
		return "", fmt.Errorf("kubeconfig in Secret %s/%s not populated", clusterNamespace, kubeconfigSecretName)
	}

	// Unmarshal kubeconfig.
	kubeconfig := clientcmdapi.Config{}
	err = yaml.Unmarshal(kubeconfigSecret.Data["kubeconfig.yaml"], &kubeconfig)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal kubeconfig from Secret %s/%s: %w", clusterNamespace, kubeconfigSecretName, err)
	}

	// Marshal kubeconfig.
	kubeconfigBytes, err := yaml.Marshal(kubeconfig)
	if err != nil {
		return "", fmt.Errorf("failed to marshal kubeconfig from Secret %s/%s: %w", clusterNamespace, kubeconfigSecretName, err)
	}

	// Return kubeconfig.
	return string(kubeconfigBytes), nil
}

// IsTeleportKubeconfig checks if the kubeconfig being used is one provided by Teleport or not
func (c *Client) IsTeleportKubeconfig() bool {
	return strings.Contains(c.config.ServerName, "teleport")
}

// getCAPIKubeConfig retrieves the Kubeconfig from the secret that is created by CAPI controllers on the MC
//
// The server hostname used in the kubeconfig is modified to use the DNS name if it is found to be using an IP address.
func (c *Client) getCAPIKubeConfig(ctx context.Context, clusterName string, clusterNamespace string) (string, error) {
	// Concatenate kubeconfig Secret name.
	kubeconfigSecretName := fmt.Sprintf("%s-kubeconfig", clusterName)

	// Get kubeconfig Secret.
	var kubeconfigSecret corev1.Secret
	err := c.Get(ctx, types.NamespacedName{Name: kubeconfigSecretName, Namespace: clusterNamespace}, &kubeconfigSecret)
	if err != nil {
		return "", fmt.Errorf("failed to get kubeconfig Secret %s/%s: %w", clusterNamespace, kubeconfigSecretName, err)
	}

	// Check kubeconfig.
	if len(kubeconfigSecret.Data["value"]) == 0 {
		return "", fmt.Errorf("kubeconfig in Secret %s/%s not populated", clusterNamespace, kubeconfigSecretName)
	}

	// Unmarshal kubeconfig.
	kubeconfig := clientcmdapi.Config{}
	err = yaml.Unmarshal(kubeconfigSecret.Data["value"], &kubeconfig)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal kubeconfig from Secret %s/%s: %w", clusterNamespace, kubeconfigSecretName, err)
	}

	// Iterate clusters.
	for i := range kubeconfig.Clusters {
		// Get cluster.
		cluster := &kubeconfig.Clusters[i]

		// Parse cluster server to URL.
		clusterServerURL, err := url.Parse(cluster.Cluster.Server)
		if err != nil {
			return "", fmt.Errorf("failed to parse cluster server %q to URL: %w", cluster.Cluster.Server, err)
		}

		// Check if cluster server hostname needs to be updated.
		if c.needsToUpdateServerHostname(clusterServerURL.Hostname()) {
			// Concatenate cluster values ConfigMap name.
			configMapName := fmt.Sprintf("%s-cluster-values", clusterName)

			// Get cluster values ConfigMap.
			var clusterValuesConfigMap corev1.ConfigMap
			err := c.Get(ctx, types.NamespacedName{Name: configMapName, Namespace: clusterNamespace}, &clusterValuesConfigMap)
			if err != nil {
				return "", fmt.Errorf("failed to get cluster values ConfigMap %s/%s: %w", clusterNamespace, configMapName, err)
			}

			// Unmarshal cluster values.
			var clusterValues struct {
				BaseDomain string `yaml:"baseDomain"`
			}
			err = yaml.Unmarshal([]byte(clusterValuesConfigMap.Data["values"]), &clusterValues)
			if err != nil {
				return "", fmt.Errorf("failed to unmarshal cluster values from ConfigMap %s/%s: %w", clusterNamespace, configMapName, err)
			}

			// Update cluster server.
			cluster.Cluster.Server = fmt.Sprintf("https://api.%s:%s", clusterValues.BaseDomain, clusterServerURL.Port())
		}
	}

	// Marshal kubeconfig.
	kubeconfigBytes, err := yaml.Marshal(kubeconfig)
	if err != nil {
		return "", fmt.Errorf("failed to marshal kubeconfig from Secret %s/%s: %w", clusterNamespace, kubeconfigSecretName, err)
	}

	// Return kubeconfig.
	return string(kubeconfigBytes), nil
}

// needsToUpdateServerHostname returns true when the server address needs to be updated so that we can reach the server through our VPN.
// Currently, there are two scenarios where this happens
// - CAPA: the server is a hostname pointing to an AWS ELB hostname
// - CAPG: the server is an IP
func (c *Client) needsToUpdateServerHostname(hostname string) bool {
	return net.ParseIP(hostname) != nil || strings.Contains(hostname, "elb.amazonaws.com")
}

// GetHelmValues retrieves the helm values of a Helm release in the provided
// name and namespace and it will Unmarshal the values into the provided values
// struct.
func (c *Client) GetHelmValues(name, namespace string, values interface{}) error {
	rv := reflect.ValueOf(values)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("values must be a pointer, instead got %v", reflect.TypeOf(values))
	}

	helmClient, err := c.getHelmClient(namespace)
	if err != nil {
		return err
	}

	rawValues, err := helmClient.GetReleaseValues(name, true)
	if err != nil {
		return err
	}

	yamlValues, err := yaml.Marshal(rawValues)
	if err != nil {
		return err
	}

	return yaml.Unmarshal(yamlValues, values)
}

func (c *Client) getHelmClient(releaseNamespace string) (helmclient.Client, error) {
	opt := &helmclient.RestConfClientOptions{
		Options: &helmclient.Options{
			Namespace: releaseNamespace,
		},
		RestConfig: c.config,
	}

	helmClient, err := helmclient.NewClientFromRestConf(opt)
	if err != nil {
		return nil, fmt.Errorf("failed to create helm client: %w", err)
	}

	return helmClient, nil
}

// CreateOrUpdate attempts first to create the object given but if an AlreadyExists error
// is returned it instead updates the existing resource.
func (c *Client) CreateOrUpdate(ctx context.Context, obj cr.Object) error {
	existingObj := unstructured.Unstructured{}
	existingObj.SetGroupVersionKind(obj.GetObjectKind().GroupVersionKind())

	err := c.Get(ctx, cr.ObjectKeyFromObject(obj), &existingObj)
	switch {
	case err == nil:
		// Update:
		obj.SetResourceVersion(existingObj.GetResourceVersion())
		obj.SetUID(existingObj.GetUID())
		return c.Patch(ctx, obj, cr.MergeFrom(existingObj.DeepCopy()))
	case errors.IsNotFound(err):
		// Create:
		return c.Create(ctx, obj)
	default:
		return err
	}
}

// DeployApp takes an Application and applies its manifests to the cluster in the correct order,
// ensuring the ConfigMap is made available first.
func (c *Client) DeployApp(ctx context.Context, app application.Application) error {
	appCR, configMap, err := app.Build()
	if err != nil {
		return err
	}

	return c.DeployAppManifests(ctx, appCR, configMap)
}

// DeployAppManifests takes an applications App CR and ConfigMap manifests and ensures
// they are applied in the correct order, with the ConfigMap being added first.
func (c *Client) DeployAppManifests(ctx context.Context, appCR *applicationv1alpha1.App, configMap *corev1.ConfigMap) error {
	if err := c.CreateOrUpdate(ctx, configMap); err != nil {
		return fmt.Errorf("failed to apply cluster configmap: %v", err)
	}
	if err := c.CreateOrUpdate(ctx, appCR); err != nil {
		return fmt.Errorf("failed to apply cluster app CR: %v", err)
	}

	return nil
}

// DeleteApp removes an App CR and its ConfigMap from the cluster
func (c *Client) DeleteApp(ctx context.Context, app application.Application) error {
	appCR, configMap, err := app.Build()
	if err != nil {
		return err
	}

	if err := c.Delete(ctx, appCR); err != nil {
		return fmt.Errorf("failed to delete app CR: %v", err)
	}
	if err := c.Delete(ctx, configMap); err != nil {
		return fmt.Errorf("failed to delete app CR: %v", err)
	}

	return nil
}

// GetAPIServerEndpoint returns the full URL for the API server
func (c *Client) GetAPIServerEndpoint() string {
	return c.config.Host
}

// GetClusterName returns the friendly name of the Cluster from the KubeConfig
func (c *Client) GetClusterName() string {
	return c.clusterName
}

// GetPodsForDeployment returns a list of Pods that match the given Deployments selector
func (c *Client) GetPodsForDeployment(ctx context.Context, deployment *appsv1.Deployment) (*corev1.PodList, error) {
	pods := &corev1.PodList{}

	selector, err := metav1.LabelSelectorAsSelector(deployment.Spec.Selector)
	if err != nil {
		return pods, err
	}

	err = c.List(ctx, pods, cr.MatchingLabelsSelector{Selector: selector})
	if err != nil {
		return pods, err
	}

	return pods, nil
}

// GetPodsForStatefulSet returns a list of Pods that match the given StatefulSet selector
func (c *Client) GetPodsForStatefulSet(ctx context.Context, statefulset *appsv1.StatefulSet) (*corev1.PodList, error) {
	pods := &corev1.PodList{}

	selector, err := metav1.LabelSelectorAsSelector(statefulset.Spec.Selector)
	if err != nil {
		return pods, err
	}

	err = c.List(ctx, pods, cr.MatchingLabelsSelector{Selector: selector})
	if err != nil {
		return pods, err
	}

	return pods, nil
}

// GetPodsForDaemonSet returns a list of Pods that match the given DaemonSet selector
func (c *Client) GetPodsForDaemonSet(ctx context.Context, daemonset *appsv1.DaemonSet) (*corev1.PodList, error) {
	pods := &corev1.PodList{}

	selector, err := metav1.LabelSelectorAsSelector(daemonset.Spec.Selector)
	if err != nil {
		return pods, err
	}

	err = c.List(ctx, pods, cr.MatchingLabelsSelector{Selector: selector})
	if err != nil {
		return pods, err
	}

	return pods, nil
}
