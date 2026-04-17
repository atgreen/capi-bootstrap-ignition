// Copyright 2026 Anthony Green
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// IgnitionConfigSpec defines the desired state of IgnitionConfig.
type IgnitionConfigSpec struct {
	// SecretRef is a reference to a Secret containing the ignition
	// config in a key named "value". The Secret must exist in the
	// same namespace as the IgnitionConfig.
	SecretRef SecretReference `json:"secretRef"`
}

// SecretReference identifies a Secret by name.
type SecretReference struct {
	// Name of the Secret.
	Name string `json:"name"`
}

// IgnitionConfigStatus defines the observed state of IgnitionConfig.
type IgnitionConfigStatus struct {
	// Ready indicates the bootstrap data secret has been created.
	Ready bool `json:"ready,omitempty"`

	// DataSecretName is the name of the Secret containing the
	// bootstrap data in the format CAPI expects.
	DataSecretName *string `json:"dataSecretName,omitempty"`

	// Conditions defines current state of the IgnitionConfig.
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=cluster-api
// +kubebuilder:printcolumn:name="Ready",type="boolean",JSONPath=".status.ready"
// +kubebuilder:printcolumn:name="DataSecret",type="string",JSONPath=".status.dataSecretName"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"

// IgnitionConfig is a CAPI bootstrap provider that references a
// pre-existing Secret containing an ignition config. It satisfies
// the CAPI bootstrap contract by copying the referenced Secret's
// data into the format CAPI expects and reporting ready.
type IgnitionConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   IgnitionConfigSpec   `json:"spec,omitempty"`
	Status IgnitionConfigStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// IgnitionConfigList contains a list of IgnitionConfig.
type IgnitionConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []IgnitionConfig `json:"items"`
}

func init() {
	SchemeBuilder.Register(&IgnitionConfig{}, &IgnitionConfigList{})
}
