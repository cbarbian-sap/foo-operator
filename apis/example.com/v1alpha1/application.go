package v1alpha1

import (
	appruntimebtp "github.com/sap/app-operator-runtime/api/btp"
	appruntimebtptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type ApplicationSpec struct {
	appruntimebtp.ApplicationSpec `json:",inline"`
}

type ApplicationStatus struct {
	appruntimebtp.ApplicationStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=`.status.conditions[?(@.type=='Ready')].reason`
// +kubebuilder:printcolumn:name="ApplicationVersion",type=string,JSONPath=`.status.conditions[?(@.type=='ApplicationVersionReady')].reason`
// +kubebuilder:printcolumn:name="Tenants",type=string,JSONPath=`.status.conditions[?(@.type=='AllTenantsReady')].reason`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`
// +genclient

type Application struct {
	appruntimebtp.ZZZApplication `json:",inline"`

	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec ApplicationSpec `json:"spec"`
	// +kubebuilder:default={"observedGeneration":-1}
	Status ApplicationStatus `json:"status,omitempty"`
}

var _ appruntimebtptypes.Application = &Application{}

// +kubebuilder:object:root=true

type ApplicationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Application `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(scheme *runtime.Scheme) error {
		scheme.AddKnownTypes(SchemeGroupVersion, &Application{}, &ApplicationList{})
		return nil
	})
}
