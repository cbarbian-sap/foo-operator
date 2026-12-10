package generator

import (
	"github.com/cbarbian-sap/foo-operator/apis/example.com/v1alpha1"
	appruntimebaseapplicationversion "github.com/sap/app-operator-runtime/pkg/base/applicationversion"
	appruntimecoretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type applicationVersionGenerator struct {
	generator appruntimecoretypes.ApplicationVersionGenerator[*v1alpha1.Application, *v1alpha1.ApplicationVersion]
}

func NewApplicationVersionGenerator() *applicationVersionGenerator {
	return &applicationVersionGenerator{
		generator: appruntimebaseapplicationversion.NewGenerator[*v1alpha1.Application, *v1alpha1.ApplicationVersion](),
	}
}

func (g *applicationVersionGenerator) Generate(application *v1alpha1.Application, applicationVersion *v1alpha1.ApplicationVersion) ([]ctrlclient.Object, error) {
	return g.generator.Generate(application, applicationVersion)
}
