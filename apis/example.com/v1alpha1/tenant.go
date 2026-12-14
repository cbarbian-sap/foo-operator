package v1alpha1

import (
	appruntimebtp "github.com/sap/app-operator-runtime/api/btp"
	appruntimebtptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type TenantSpec struct {
	appruntimebtp.TenantSpec `json:",inline"`
}

type TenantStatus struct {
	appruntimebtp.TenantStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:selectablefield:JSONPath=".spec.applicationName"
// +kubebuilder:selectablefield:JSONPath=".status.currentApplicationVersion.name"
// +kubebuilder:printcolumn:name="Application",type=string,JSONPath=`.spec.applicationName`
// +kubebuilder:printcolumn:name="ApplicationVersion",type=string,JSONPath=`.status.currentApplicationVersion.name`
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.status.currentApplicationVersion.version`
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=`.status.conditions[?(@.type=='Ready')].reason`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`
// +genclient

type Tenant struct {
	appruntimebtp.ZZZTenant

	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec TenantSpec `json:"spec"`
	// +kubebuilder:default={"observedGeneration":-1}
	Status TenantStatus `json:"status,omitempty"`
}

var _ appruntimebtptypes.Tenant = &Tenant{}

// +kubebuilder:object:root=true

type TenantList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Tenant `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(scheme *runtime.Scheme) error {
		scheme.AddKnownTypes(SchemeGroupVersion, &Tenant{}, &TenantList{})
		return nil
	})
}
