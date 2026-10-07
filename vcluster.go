package clustertest

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	helmv2 "github.com/fluxcd/helm-controller/api/v2"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	cr "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/giantswarm/clustertest/v5/pkg/application"
	"github.com/giantswarm/clustertest/v5/pkg/client"
	"github.com/giantswarm/clustertest/v5/pkg/helmrelease"
	"github.com/giantswarm/clustertest/v5/pkg/logger"
	"github.com/giantswarm/clustertest/v5/pkg/organization"
	"github.com/giantswarm/clustertest/v5/pkg/vcluster"
	"github.com/giantswarm/clustertest/v5/pkg/wait"
)

const (
	// vclusterAppDeleteTimeout bounds the uninstall of the app HelmReleases targeting a
	// vcluster before they are suspended instead.
	vclusterAppDeleteTimeout = 3 * time.Minute
	// vclusterDeleteTimeout bounds the uninstall of the vcluster HelmRelease.
	vclusterDeleteTimeout = 5 * time.Minute
)

// applyVCluster creates the Organization and the vcluster resources on the MC, waits until
// the vcluster is ready, writes the `<name>-kubeconfig` secret Flux uses to reach it and
// installs the baseline CRDs. It returns an admin client for the vcluster.
func (f *Framework) applyVCluster(ctx context.Context, cluster *application.Cluster) (*client.Client, error) {
	cfg := vcluster.Config{
		Name:         cluster.Name,
		Organization: cluster.Organization,
		Keep:         keepWorkloadCluster(),
	}
	if cluster.ClusterApp != nil {
		cfg.ChartName = cluster.ClusterApp.AppName
		cfg.ChartVersion = cluster.ClusterApp.Version
		cfg.Values = cluster.ClusterApp.Values
	}

	resources, err := vcluster.Build(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to build vcluster resources: %w", err)
	}

	if err := vcluster.WaitForSlot(ctx, f.MC(), vcluster.MaxConcurrent()); err != nil {
		return nil, fmt.Errorf("failed to wait for a free vcluster slot: %w", err)
	}

	vcluster.LabelOrg(cluster.Organization, cluster.Name, cfg.Keep)
	if err := f.CreateOrg(ctx, cluster.Organization); err != nil {
		return nil, fmt.Errorf("failed to create organization: %w", err)
	}
	if err := f.labelOrgNamespace(ctx, cluster.Organization); err != nil {
		return nil, fmt.Errorf("failed to label organization namespace: %w", err)
	}

	for _, obj := range []cr.Object{resources.ResourceQuota, resources.LimitRange, resources.ClusterValues} {
		if err := f.MC().CreateOrUpdate(ctx, obj); err != nil {
			return nil, fmt.Errorf("failed to apply %s '%s': %w", obj.GetObjectKind().GroupVersionKind().Kind, obj.GetName(), err)
		}
	}
	if err := helmrelease.EnsureSource(ctx, f.MC(), resources.Source); err != nil {
		return nil, err
	}
	logger.Log("Applying vcluster HelmRelease '%s/%s' (chart %s %s)", resources.HelmRelease.Namespace, resources.HelmRelease.Name, resources.HelmRelease.Spec.Chart.Spec.Chart, resources.HelmRelease.Spec.Chart.Spec.Version)
	if err := f.MC().CreateOrUpdate(ctx, resources.HelmRelease); err != nil {
		return nil, fmt.Errorf("failed to apply vcluster HelmRelease: %w", err)
	}

	wcClient, err := f.waitForVClusterReady(ctx, cluster.Name, cluster.GetNamespace())
	if err != nil {
		return nil, fmt.Errorf("failed to wait until vcluster is ready: %w", err)
	}

	if err := f.writeVClusterKubeconfig(ctx, cluster.Name, cluster.GetNamespace()); err != nil {
		return nil, err
	}

	if err := vcluster.InstallBaselineCRDs(ctx, wcClient); err != nil {
		return nil, fmt.Errorf("failed to install baseline CRDs: %w", err)
	}

	return wcClient, nil
}

// labelOrgNamespace copies the vcluster labels and annotations of the Organization onto its
// namespace.
func (f *Framework) labelOrgNamespace(ctx context.Context, org *organization.Org) error {
	patch, err := json.Marshal(map[string]any{
		"metadata": map[string]any{
			"labels":      org.Labels(),
			"annotations": org.Annotations(),
		},
	})
	if err != nil {
		return err
	}

	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: org.GetNamespace()}}
	return f.MC().Patch(ctx, ns, cr.RawPatch(types.MergePatchType, patch))
}

// writeVClusterKubeconfig copies the kubeconfig vcluster writes to `vc-<name>` into
// `<name>-kubeconfig`, under the key `value` and pointing at the in-cluster Service.
func (f *Framework) writeVClusterKubeconfig(ctx context.Context, name, namespace string) error {
	vcSecret := &corev1.Secret{}
	if err := f.MC().Get(ctx, types.NamespacedName{Name: vcluster.VClusterSecretName(name), Namespace: namespace}, vcSecret); err != nil {
		return fmt.Errorf("failed to get vcluster kubeconfig secret: %w", err)
	}

	secret, err := vcluster.KubeconfigSecret(name, namespace, vcSecret)
	if err != nil {
		return err
	}

	logger.Log("Writing kubeconfig secret '%s/%s' (server %s)", namespace, secret.Name, vcluster.ServiceURL(name, namespace))
	return f.MC().CreateOrUpdate(ctx, secret)
}

// waitForVClusterReady waits until the vcluster HelmRelease is Ready, then connects to the
// vcluster through a port-forward and waits until its API answers `/readyz` and CoreDNS is
// Running.
func (f *Framework) waitForVClusterReady(ctx context.Context, name, namespace string) (*client.Client, error) {
	err := wait.For(helmrelease.IsHelmReleaseReady(ctx, f.MC(), name, namespace), wait.WithContext(ctx), wait.WithInterval(10*time.Second))
	if err != nil {
		return nil, err
	}

	var wcClient *client.Client
	err = wait.For(func() (bool, error) {
		c, err := f.connectVCluster(ctx, name, namespace)
		if err != nil {
			logger.Log("Failed to connect to vcluster: %v", err)
			return false, nil
		}
		wcClient = c
		return true, nil
	}, wait.WithContext(ctx), wait.WithInterval(5*time.Second))
	if err != nil {
		return nil, err
	}

	err = wait.For(vcluster.IsAPIReady(ctx, wcClient), wait.WithContext(ctx), wait.WithInterval(5*time.Second))
	if err != nil {
		return nil, err
	}

	return wcClient, nil
}

// connectVCluster opens a port-forward to the vcluster Service through the MC and returns
// an admin client for the vcluster against `https://localhost:<port>`. The test runner
// can't resolve the MC's in-cluster DNS, so it can't use the Service URL Flux uses.
func (f *Framework) connectVCluster(ctx context.Context, name, namespace string) (*client.Client, error) {
	vcSecret := &corev1.Secret{}
	if err := f.MC().Get(ctx, types.NamespacedName{Name: vcluster.VClusterSecretName(name), Namespace: namespace}, vcSecret); err != nil {
		return nil, fmt.Errorf("failed to get vcluster kubeconfig secret: %w", err)
	}

	f.closePortForward(name)
	pf, err := f.MC().PortForwardService(ctx, namespace, name, vcluster.ServicePort)
	if err != nil {
		return nil, err
	}

	kubeconfig, err := vcluster.KubeconfigFromSecret(vcSecret, fmt.Sprintf("https://localhost:%d", pf.LocalPort()))
	if err != nil {
		pf.Close()
		return nil, err
	}

	wcClient, err := client.NewFromRawKubeconfig(string(kubeconfig))
	if err != nil {
		pf.Close()
		return nil, err
	}

	f.portForwards[name] = pf
	return wcClient, nil
}

func (f *Framework) closePortForward(name string) {
	if pf, ok := f.portForwards[name]; ok {
		pf.Close()
		delete(f.portForwards, name)
	}
}

// getVClusterHelmRelease returns the vcluster HelmRelease of the given cluster, or nil if
// the cluster isn't a vcluster.
func (f *Framework) getVClusterHelmRelease(ctx context.Context, name, namespace string) (*helmv2.HelmRelease, error) {
	hr := &helmv2.HelmRelease{}
	err := f.MC().Get(ctx, types.NamespacedName{Name: name, Namespace: namespace}, hr)
	if apierrors.IsNotFound(err) || meta.IsNoMatchError(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	if !vcluster.IsVClusterHelmRelease(hr) {
		return nil, nil
	}
	return hr, nil
}

// loadVCluster connects to an existing vcluster and builds its Cluster from the
// HelmRelease.
func (f *Framework) loadVCluster(ctx context.Context, hr *helmv2.HelmRelease, org *organization.Org) (*application.Cluster, error) {
	logger.Log("Found vcluster HelmRelease '%s/%s', loading the cluster as a vcluster", hr.Namespace, hr.Name)

	wcClient, err := f.connectVCluster(ctx, hr.Name, hr.Namespace)
	if err != nil {
		return nil, err
	}
	f.wcClients[hr.Name] = wcClient

	clusterApp := application.New(hr.Name, vcluster.DefaultChartName).WithOrganization(*org)
	if hr.Spec.Chart != nil {
		clusterApp.AppName = hr.Spec.Chart.Spec.Chart
		clusterApp.Version = hr.Spec.Chart.Spec.Version
	}
	clusterApp.AppLabels = hr.Labels

	return &application.Cluster{
		Name:         hr.Name,
		ClusterApp:   clusterApp,
		Organization: org,
		Provider:     application.ProviderVCluster,
	}, nil
}

// deleteVCluster tears a vcluster down in the same order as the cleanup of leaked
// vclusters: the app HelmReleases first, then the vcluster HelmRelease, so Helm uninstalls
// its cluster-scoped RBAC while its release storage still exists, then the Organization.
func (f *Framework) deleteVCluster(ctx context.Context, cluster *application.Cluster) error {
	name := cluster.Name
	namespace := cluster.GetNamespace()

	f.closePortForward(name)
	delete(f.wcClients, name)

	hrs := &helmv2.HelmReleaseList{}
	if err := f.MC().List(ctx, hrs, cr.InNamespace(namespace)); err != nil {
		return err
	}

	var appHRs []cr.Object
	var vclusterHR *helmv2.HelmRelease
	for i := range hrs.Items {
		if hrs.Items[i].Name == name {
			vclusterHR = &hrs.Items[i]
			continue
		}
		appHRs = append(appHRs, &hrs.Items[i])
	}

	if len(appHRs) > 0 {
		if err := f.deleteAndWait(ctx, appHRs, vclusterAppDeleteTimeout); err != nil {
			logger.Log("App HelmReleases in '%s' weren't uninstalled in time (%v), suspending them so they are removed without an uninstall", namespace, err)
			for _, hr := range appHRs {
				err := f.MC().Patch(ctx, hr, cr.RawPatch(types.MergePatchType, []byte(`{"spec":{"suspend":true}}`)))
				if cr.IgnoreNotFound(err) != nil {
					return err
				}
			}
			if err := f.deleteAndWait(ctx, appHRs, vclusterAppDeleteTimeout); err != nil {
				return err
			}
		}
	}

	if vclusterHR != nil {
		if err := f.deleteAndWait(ctx, []cr.Object{vclusterHR}, vclusterDeleteTimeout); err != nil {
			logger.Log("⚠️ vcluster HelmRelease '%s/%s' wasn't uninstalled in time (%v), its cluster-scoped RBAC may be left behind", namespace, name, err)
		}
	}

	clusterValues := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: vcluster.ClusterValuesName(name), Namespace: namespace}}
	if err := cr.IgnoreNotFound(f.MC().Delete(ctx, clusterValues)); err != nil {
		return err
	}

	return f.DeleteOrg(ctx, cluster.Organization)
}

// deleteAndWait deletes the objects and waits up to timeout for them to be gone.
func (f *Framework) deleteAndWait(ctx context.Context, objs []cr.Object, timeout time.Duration) error {
	for _, obj := range objs {
		logger.Log("Deleting '%s/%s'", obj.GetNamespace(), obj.GetName())
		if err := cr.IgnoreNotFound(f.MC().Delete(ctx, obj)); err != nil {
			return err
		}
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for _, obj := range objs {
		if err := wait.For(wait.IsResourceDeleted(timeoutCtx, f.MC(), obj), wait.WithContext(timeoutCtx), wait.WithInterval(5*time.Second)); err != nil {
			return err
		}
	}
	return nil
}
