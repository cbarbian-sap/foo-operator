package v1alpha1

import (
	appruntimebase "github.com/sap/app-operator-runtime/api/base"
	appruntimebasetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type ApplicationVersionSpec struct {
	appruntimebase.ApplicationVersionSpec `json:",inline"`
}

type ApplicationVersionStatus struct {
	appruntimebase.ApplicationVersionStatus `json:",inline"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:selectablefield:JSONPath=".spec.applicationName"
// +kubebuilder:printcolumn:name="Application",type=string,JSONPath=`.spec.applicationName`
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.spec.version`
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=`.status.conditions[?(@.type=='Ready')].reason`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`
// +genclient

type ApplicationVersion struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec ApplicationVersionSpec `json:"spec"`
	// +kubebuilder:default={"observedGeneration":-1}
	Status ApplicationVersionStatus `json:"status,omitempty"`
}

var _ appruntimebasetypes.ApplicationVersion = &ApplicationVersion{}

// +kubebuilder:object:root=true

type ApplicationVersionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ApplicationVersion `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(scheme *runtime.Scheme) error {
		scheme.AddKnownTypes(SchemeGroupVersion, &ApplicationVersion{}, &ApplicationVersionList{})
		return nil
	})
}
