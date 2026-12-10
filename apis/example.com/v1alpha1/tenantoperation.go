package v1alpha1

import (
	appruntimebase "github.com/sap/app-operator-runtime/api/base"
	appruntimebasetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type TenantOperationSpec struct {
	appruntimebase.TenantOperationSpec `json:",inline"`
}

type TenantOperationStatus struct {
	appruntimebase.TenantOperationStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:selectablefield:JSONPath=".spec.tenantName"
// +kubebuilder:selectablefield:JSONPath=".spec.applicationVersionName"
// +kubebuilder:printcolumn:name="Tenant",type=string,JSONPath=`.spec.tenantName`
// +kubebuilder:printcolumn:name="ApplicationVersion",type=string,JSONPath=`.spec.applicationVersionName`
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=`.status.conditions[?(@.type=='Ready')].reason`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`
// +genclient

type TenantOperation struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec TenantOperationSpec `json:"spec"`
	// +kubebuilder:default={"observedGeneration":-1}
	Status TenantOperationStatus `json:"status,omitempty"`
}

var _ appruntimebasetypes.TenantOperation = &TenantOperation{}

// +kubebuilder:object:root=true

type TenantOperationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TenantOperation `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(scheme *runtime.Scheme) error {
		scheme.AddKnownTypes(SchemeGroupVersion, &TenantOperation{}, &TenantOperationList{})
		return nil
	})
}
