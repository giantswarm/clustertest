package vcluster

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	cr "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/giantswarm/clustertest/v5/pkg/client"
	"github.com/giantswarm/clustertest/v5/pkg/logger"
	"github.com/giantswarm/clustertest/v5/pkg/wait"
)

// CRDSource is a manifest of CustomResourceDefinitions installed into every test vcluster.
type CRDSource struct {
	Name string
	URL  string
}

// BaselineCRDs is the fixed set of CRDs installed into every test vcluster, so apps that ship
// a ServiceMonitor, a Certificate or a VPA install without their own CRDs. Extend it when a
// suite needs more.
var BaselineCRDs = []CRDSource{
	{
		Name: "prometheus-operator",
		URL:  "https://github.com/prometheus-operator/prometheus-operator/releases/download/v0.94.1/stripped-down-crds.yaml",
	},
	{
		Name: "cert-manager",
		URL:  "https://github.com/cert-manager/cert-manager/releases/download/v1.21.2/cert-manager.crds.yaml",
	},
	{
		Name: "vertical-pod-autoscaler",
		URL:  "https://raw.githubusercontent.com/kubernetes/autoscaler/vertical-pod-autoscaler-1.8.0/vertical-pod-autoscaler/deploy/vpa-v1-crd-gen.yaml",
	},
}

const fieldOwner = "clustertest"

// InstallBaselineCRDs installs [BaselineCRDs] into the vcluster and waits until they are
// Established.
func InstallBaselineCRDs(ctx context.Context, wcClient *client.Client) error {
	var names []string
	for _, source := range BaselineCRDs {
		logger.Log("Installing %s CRDs from %s", source.Name, source.URL)
		installed, err := applyManifest(ctx, wcClient, source.URL)
		if err != nil {
			return fmt.Errorf("installing %s CRDs: %w", source.Name, err)
		}
		names = append(names, installed...)
	}

	return wait.For(areCRDsEstablished(ctx, wcClient, names), wait.WithContext(ctx), wait.WithInterval(2*time.Second))
}

// applyManifest server-side applies every object in the manifest at url and returns the
// names of the objects applied. Server-side apply is needed as some CRDs are too large for
// the last-applied annotation of a client-side apply.
func applyManifest(ctx context.Context, c *client.Client, url string) ([]string, error) {
	data, err := fetch(ctx, url)
	if err != nil {
		return nil, err
	}

	var names []string
	decoder := utilyaml.NewYAMLOrJSONDecoder(bytes.NewReader(data), 4096)
	for {
		obj := &unstructured.Unstructured{}
		err := decoder.Decode(&obj.Object)
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decoding %s: %w", url, err)
		}
		if len(obj.Object) == 0 {
			continue
		}

		if err := c.Apply(ctx, cr.ApplyConfigurationFromUnstructured(obj), cr.FieldOwner(fieldOwner), cr.ForceOwnership); err != nil {
			return nil, fmt.Errorf("applying %s '%s': %w", obj.GetKind(), obj.GetName(), err)
		}
		names = append(names, obj.GetName())
	}

	return names, nil
}

func fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func areCRDsEstablished(ctx context.Context, c *client.Client, names []string) wait.WaitCondition {
	return func() (bool, error) {
		for _, name := range names {
			crd := &apiextensionsv1.CustomResourceDefinition{}
			if err := c.Get(ctx, types.NamespacedName{Name: name}, crd); err != nil {
				logger.Log("CRD '%s' not found yet: %v", name, err)
				return false, nil
			}
			established := false
			for _, cond := range crd.Status.Conditions {
				if cond.Type == apiextensionsv1.Established && cond.Status == apiextensionsv1.ConditionTrue {
					established = true
				}
			}
			if !established {
				logger.Log("CRD '%s' not Established yet", name)
				return false, nil
			}
		}
		return true, nil
	}
}
