package organization

import (
	"fmt"
	"maps"
	"strings"

	templateorg "github.com/giantswarm/kubectl-gs/v2/pkg/template/organization"
	orgv1alpha1 "github.com/giantswarm/organization-operator/api/v1alpha1"
	"k8s.io/client-go/kubernetes/scheme"

	"github.com/giantswarm/clustertest/v5/pkg/utils"
)

func init() {
	_ = orgv1alpha1.AddToScheme(scheme.Scheme)
}

// Org contains details about an Organization
type Org struct {
	Name string

	namespace   string
	labels      map[string]string
	annotations map[string]string
}

// NewRandomOrg returns an Org with a randomly generated name
func NewRandomOrg() *Org {
	return New(utils.GenerateRandomName("t"))
}

// New returns a new Org with the provided name
func New(name string) *Org {
	return &Org{
		Name:      name,
		namespace: fmt.Sprintf("org-%s", name),
	}
}

// NewFromNamespace returns a new Org, taking the name from the passed namespace.
func NewFromNamespace(namespace string) *Org {
	return &Org{
		Name:      strings.TrimPrefix(namespace, "org-"),
		namespace: namespace,
	}
}

// GetNamespace returns the associated namespace for the Organization
func (o *Org) GetNamespace() string {
	return o.namespace
}

// WithLabel adds a label to the Organization CR. Labels set this way take precedence over
// the base labels Build adds.
func (o *Org) WithLabel(key, value string) *Org {
	if o.labels == nil {
		o.labels = map[string]string{}
	}
	o.labels[key] = value
	return o
}

// WithAnnotation adds an annotation to the Organization CR.
func (o *Org) WithAnnotation(key, value string) *Org {
	if o.annotations == nil {
		o.annotations = map[string]string{}
	}
	o.annotations[key] = value
	return o
}

// Labels returns the labels added with WithLabel.
func (o *Org) Labels() map[string]string {
	return maps.Clone(o.labels)
}

// Annotations returns the annotations added with WithAnnotation.
func (o *Org) Annotations() map[string]string {
	return maps.Clone(o.annotations)
}

// Build generates the Organization CR for applying to the cluster
func (o *Org) Build() (*orgv1alpha1.Organization, error) {
	orgCR, err := templateorg.NewOrganizationCR(templateorg.Config{
		Name: o.Name,
	})
	if err != nil {
		return nil, err
	}

	// We want to add an annotation to track if we should be removing the org when done or not
	// This check will allow us to re-use existing orgs too without accidentally deleting the org when done
	orgCR.Annotations = map[string]string{
		utils.DeleteAnnotation: "true",
	}
	maps.Copy(orgCR.Annotations, o.annotations)

	// If found, populate details about Tekton run as labels
	orgCR.Labels = utils.GetBaseLabels()
	maps.Copy(orgCR.Labels, o.labels)

	orgCR.Status.Namespace = o.GetNamespace()

	return orgCR, err
}
