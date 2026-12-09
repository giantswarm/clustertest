package wait

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubectlscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/giantswarm/clustertest/v5/pkg/client"
)

func restartingPod(name string, podLabels map[string]string) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "kube-system", Labels: podLabels},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{{Name: "main", RestartCount: 5}},
		},
	}
}

func TestAreNoPodsCrashLoopingWithFilter(t *testing.T) {
	const (
		notA      = "app notin (a)"
		notSystem = "system notin (true)"
	)

	pods := []*corev1.Pod{
		restartingPod("a", map[string]string{"app": "a"}),
		restartingPod("b", map[string]string{"app": "b", "system": "true"}),
	}

	testCases := []struct {
		name     string
		filters  []string
		expected bool
	}{
		{name: "no filters", filters: nil, expected: false},
		{name: "one filter leaves a restarting pod", filters: []string{notA}, expected: false},
		{name: "all filters are applied", filters: []string{notA, notSystem}, expected: true},
		{name: "all filters are applied in any order", filters: []string{notSystem, notA}, expected: true},
		{name: "invalid filter is skipped", filters: []string{notA, notSystem, "!!invalid"}, expected: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			builder := fake.NewClientBuilder().WithScheme(kubectlscheme.Scheme)
			for _, p := range pods {
				builder = builder.WithObjects(p.DeepCopy())
			}
			kubeClient := &client.Client{Client: builder.Build()}

			ok, err := AreNoPodsCrashLoopingWithFilter(context.Background(), kubeClient, 2, tc.filters)()
			if ok != tc.expected {
				t.Errorf("expected %v, got %v (err: %v)", tc.expected, ok, err)
			}
		})
	}
}
