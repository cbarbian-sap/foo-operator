package v1alpha1

import (
	appruntimebtp "github.com/sap/app-operator-runtime/api/btp"
	appruntimebtptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type DomainSpec struct {
	appruntimebtp.DomainSpec `json:",inline"`
}

type DomainStatus struct {
	appruntimebtp.DomainStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=`.status.conditions[?(@.type=='Ready')].reason`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`
// +genclient

type Domain struct {
	appruntimebtp.ZZZDomain

	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec DomainSpec `json:"spec"`
	// +kubebuilder:default={"observedGeneration":-1}
	Status DomainStatus `json:"status,omitempty"`
}

var _ appruntimebtptypes.Domain = &Domain{}

// +kubebuilder:object:root=true

type DomainList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Domain `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(scheme *runtime.Scheme) error {
		scheme.AddKnownTypes(SchemeGroupVersion, &Domain{}, &DomainList{})
		return nil
	})
}
