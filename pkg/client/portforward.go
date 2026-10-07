package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/transport/spdy"
	streamhttp "k8s.io/streaming/pkg/httpstream"
	cr "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/giantswarm/clustertest/v5/pkg/logger"
)

const (
	portForwardMinBackoff = 1 * time.Second
	portForwardMaxBackoff = 30 * time.Second
)

// PortForward is a port-forward from localhost to a Service on the cluster, opened with
// [Client.PortForwardService]. It keeps the same local port for its whole life and
// reconnects on its own when the stream drops, so a client built against
// `https://localhost:<LocalPort>` keeps working across reconnects.
type PortForward struct {
	localPort uint16
	cancel    context.CancelFunc
	done      chan struct{}
	closeOnce sync.Once
}

// LocalPort returns the port on localhost that forwards to the Service.
func (p *PortForward) LocalPort() uint16 {
	return p.localPort
}

// Close stops the port-forward and waits until it has shut down.
func (p *PortForward) Close() {
	p.closeOnce.Do(func() {
		p.cancel()
		<-p.done
	})
}

// PortForwardService opens a port-forward from a free port on localhost to the given port
// of a Service, through this client's API server. Like `kubectl port-forward svc/...`, it
// forwards to one Ready pod backing the Service. When the stream drops, it picks a Ready
// pod again and reconnects on the same local port, until Close is called.
//
// It returns once the first connection is established. ctx only bounds that first
// connection.
func (c *Client) PortForwardService(ctx context.Context, namespace, serviceName string, servicePort int32) (*PortForward, error) {
	fwdCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))

	localPort, ended, err := c.startPortForward(ctx, fwdCtx, namespace, serviceName, servicePort, 0)
	if err != nil {
		cancel()
		return nil, err
	}

	pf := &PortForward{localPort: localPort, cancel: cancel, done: make(chan struct{})}

	go func() {
		defer close(pf.done)
		backoff := portForwardMinBackoff
		for {
			select {
			case <-fwdCtx.Done():
				return
			case err := <-ended:
				logger.Log("Port-forward to Service '%s/%s' dropped: %v", namespace, serviceName, err)
			}

			for {
				select {
				case <-fwdCtx.Done():
					return
				case <-time.After(backoff):
				}
				_, ended, err = c.startPortForward(fwdCtx, fwdCtx, namespace, serviceName, servicePort, localPort)
				if err == nil {
					backoff = portForwardMinBackoff
					break
				}
				backoff = min(backoff*2, portForwardMaxBackoff)
				logger.Log("Port-forward to Service '%s/%s' failed to reconnect, retrying in %s: %v", namespace, serviceName, backoff, err)
			}
		}
	}()

	return pf, nil
}

// startPortForward opens one port-forward session to a Ready pod behind the Service and
// returns once it is ready. The session runs until sessionParent is done or the stream
// drops; ended then receives why. ctx only bounds the setup. localPort 0 picks a free
// port.
func (c *Client) startPortForward(ctx, sessionParent context.Context, namespace, serviceName string, servicePort int32, localPort uint16) (uint16, <-chan error, error) {
	podName, targetPort, err := c.resolveServicePod(ctx, namespace, serviceName, servicePort)
	if err != nil {
		return 0, nil, err
	}

	dialer, err := c.portForwardDialer(namespace, podName)
	if err != nil {
		return 0, nil, err
	}

	sessionCtx, cancelSession := context.WithCancel(sessionParent)
	readyCh := make(chan struct{})
	fw, err := portforward.NewOnAddressesForStreamingWithContext(sessionCtx, dialer, []string{"localhost"}, []string{fmt.Sprintf("%d:%d", localPort, targetPort)}, readyCh, io.Discard, io.Discard)
	if err != nil {
		cancelSession()
		return 0, nil, err
	}

	ended := make(chan error, 1)
	go func() {
		err := fw.ForwardPorts()
		if err == nil {
			err = errors.New("stream closed")
		}
		cancelSession()
		ended <- err
	}()

	select {
	case <-readyCh:
	case err := <-ended:
		return 0, nil, fmt.Errorf("port-forward to pod '%s/%s': %w", namespace, podName, err)
	case <-ctx.Done():
		cancelSession()
		return 0, nil, ctx.Err()
	}

	ports, err := fw.GetPorts()
	if err != nil || len(ports) == 0 {
		cancelSession()
		return 0, nil, fmt.Errorf("port-forward to pod '%s/%s' has no local port: %v", namespace, podName, err)
	}
	logger.Log("Port-forward localhost:%d -> pod '%s/%s':%d (Service '%s')", ports[0].Local, namespace, podName, targetPort, serviceName)

	return ports[0].Local, ended, nil
}

// resolveServicePod returns a Ready pod selected by the Service and the container port
// that the given Service port targets on it.
func (c *Client) resolveServicePod(ctx context.Context, namespace, serviceName string, servicePort int32) (string, int32, error) {
	svc := &corev1.Service{}
	if err := c.Get(ctx, types.NamespacedName{Name: serviceName, Namespace: namespace}, svc); err != nil {
		return "", 0, fmt.Errorf("getting Service '%s/%s': %w", namespace, serviceName, err)
	}
	if len(svc.Spec.Selector) == 0 {
		return "", 0, fmt.Errorf("service '%s/%s' has no selector", namespace, serviceName)
	}

	var target *intstr.IntOrString
	for _, p := range svc.Spec.Ports {
		if p.Port == servicePort {
			target = &p.TargetPort
			break
		}
	}
	if target == nil {
		return "", 0, fmt.Errorf("service '%s/%s' has no port %d", namespace, serviceName, servicePort)
	}

	pods := &corev1.PodList{}
	if err := c.List(ctx, pods, cr.InNamespace(namespace), cr.MatchingLabels(svc.Spec.Selector)); err != nil {
		return "", 0, fmt.Errorf("listing pods for Service '%s/%s': %w", namespace, serviceName, err)
	}

	for i := range pods.Items {
		pod := &pods.Items[i]
		if pod.DeletionTimestamp != nil || !isPodReady(pod) {
			continue
		}
		port, err := containerPort(pod, *target, servicePort)
		if err != nil {
			return "", 0, err
		}
		return pod.Name, port, nil
	}

	return "", 0, fmt.Errorf("no Ready pod found for Service '%s/%s'", namespace, serviceName)
}

func isPodReady(pod *corev1.Pod) bool {
	if pod.Status.Phase != corev1.PodRunning {
		return false
	}
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodReady {
			return cond.Status == corev1.ConditionTrue
		}
	}
	return false
}

func containerPort(pod *corev1.Pod, target intstr.IntOrString, servicePort int32) (int32, error) {
	switch {
	case target.Type == intstr.Int && target.IntVal == 0:
		return servicePort, nil
	case target.Type == intstr.Int:
		return target.IntVal, nil
	}
	for _, container := range pod.Spec.Containers {
		for _, port := range container.Ports {
			if port.Name == target.StrVal {
				return port.ContainerPort, nil
			}
		}
	}
	return 0, fmt.Errorf("pod '%s/%s' has no container port named '%s'", pod.Namespace, pod.Name, target.StrVal)
}

// portForwardDialer mirrors `kubectl port-forward`: it tries the WebSocket tunnel first
// and falls back to SPDY when the API server or a proxy in between refuses the upgrade.
func (c *Client) portForwardDialer(namespace, podName string) (streamhttp.Dialer, error) {
	clientset, err := kubernetes.NewForConfig(c.config)
	if err != nil {
		return nil, err
	}
	reqURL := clientset.CoreV1().RESTClient().Post().
		Resource("pods").Namespace(namespace).Name(podName).
		SubResource("portforward").URL()

	transport, upgrader, err := spdy.RoundTripperFor(c.config)
	if err != nil {
		return nil, err
	}
	spdyDialer := spdy.NewDialerForStreaming(upgrader, &http.Client{Transport: transport}, http.MethodPost, reqURL)

	tunnelingDialer, err := portforward.NewSPDYOverWebsocketDialerForStreaming(reqURL, c.config)
	if err != nil {
		return nil, err
	}

	return portforward.NewFallbackDialerForStreaming(tunnelingDialer, spdyDialer, func(err error) bool {
		return streamhttp.IsUpgradeFailure(err) || streamhttp.IsHTTPSProxyError(err)
	}), nil
}
