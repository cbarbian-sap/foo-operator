package generator

import (
	"github.com/cbarbian-sap/foo-operator/apis/example.com/v1alpha1"
	appruntimebasetenant "github.com/sap/app-operator-runtime/pkg/base/tenant"
	appruntimecoretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type tenantGenerator struct {
	generator appruntimecoretypes.TenantGenerator[*v1alpha1.Application, *v1alpha1.ApplicationVersion, *v1alpha1.Tenant, *v1alpha1.TenantOperation]
}

func NewTenantGenerator() *tenantGenerator {
	return &tenantGenerator{
		generator: appruntimebasetenant.NewGenerator[*v1alpha1.Application, *v1alpha1.ApplicationVersion, *v1alpha1.Tenant, *v1alpha1.TenantOperation](),
	}
}

func (g *tenantGenerator) Generate(application *v1alpha1.Application, applicationVersion *v1alpha1.ApplicationVersion, tenant *v1alpha1.Tenant) ([]ctrlclient.Object, error) {
	return g.generator.Generate(application, applicationVersion, tenant)
}
