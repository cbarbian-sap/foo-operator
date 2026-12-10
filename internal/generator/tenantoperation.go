package generator

import (
	"github.com/cbarbian-sap/foo-operator/apis/example.com/v1alpha1"
	appruntimebasetenantoperation "github.com/sap/app-operator-runtime/pkg/base/tenantoperation"
	appruntimecoretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type tenantOperationGenerator struct {
	generator appruntimecoretypes.TenantOperationGenerator[*v1alpha1.Application, *v1alpha1.ApplicationVersion, *v1alpha1.Tenant, *v1alpha1.TenantOperation]
}

func NewTenantOperationGenerator() *tenantOperationGenerator {
	return &tenantOperationGenerator{
		generator: appruntimebasetenantoperation.NewGenerator[*v1alpha1.Application, *v1alpha1.ApplicationVersion, *v1alpha1.Tenant, *v1alpha1.TenantOperation](),
	}
}

func (g *tenantOperationGenerator) Generate(application *v1alpha1.Application, applicationVersion *v1alpha1.ApplicationVersion, tenant *v1alpha1.Tenant, tenantOperation *v1alpha1.TenantOperation) ([]ctrlclient.Object, error) {
	return g.generator.Generate(application, applicationVersion, tenant, tenantOperation)
}
