package generator

import (
	"github.com/cbarbian-sap/foo-operator/apis/example.com/v1alpha1"
	appruntimebaseapplication "github.com/sap/app-operator-runtime/pkg/base/application"
	appruntimecoretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type applicationGenerator struct {
	generator appruntimecoretypes.ApplicationGenerator[*v1alpha1.Application]
}

func NewApplicationGenerator() *applicationGenerator {
	return &applicationGenerator{
		generator: appruntimebaseapplication.NewGenerator[*v1alpha1.Application](),
	}
}

func (g *applicationGenerator) Generate(application *v1alpha1.Application) ([]ctrlclient.Object, error) {
	return g.generator.Generate(application)
}
