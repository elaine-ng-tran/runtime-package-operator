/*
Copyright 2026.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// RuntimePackageSpec defines the desired state of RuntimePackage
type RuntimePackageSpec struct {
	PackageName      string   `json:"packageName"`
	ChartRepo        string   `json:"chartRepo"`
	ChartName        string   `json:"chartName"`
	TargetVersion    string   `json:"targetVersion"`
	ReleaseNamespace string   `json:"releaseNamespace"`
	ReleaseName      string   `json:"releaseName"`
	CloudProvider    string   `json:"cloudProvider,omitempty"`
	GPUArchitectures []string `json:"gpuArchitectures,omitempty"`
}

type RuntimePackagePhase string

const (
	PhasePending     RuntimePackagePhase = "Pending"
	PhaseValidating  RuntimePackagePhase = "Validating"
	PhaseInstalling  RuntimePackagePhase = "Installing"
	PhaseUpgrading   RuntimePackagePhase = "Upgrading"
	PhaseReady       RuntimePackagePhase = "Ready"
	PhaseFailed      RuntimePackagePhase = "Failed"
	PhaseRollingBack RuntimePackagePhase = "RollingBack"
)

type RuntimePackageStatus struct {
	Phase                 RuntimePackagePhase `json:"phase,omitempty"`
	InstalledVersion      string              `json:"installedVersion,omitempty"`
	Message               string              `json:"message,omitempty"`
	LastReconcileTime     metav1.Time         `json:"lastReconcileTime,omitempty"`
	LastSuccessfulRelease string              `json:"lastSuccessfulRelease,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="Version",type="string",JSONPath=".status.installedVersion"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
type RuntimePackage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RuntimePackageSpec   `json:"spec,omitempty"`
	Status RuntimePackageStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type RuntimePackageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []RuntimePackage `json:"items"`
}

func init() {
	SchemeBuilder.Register(&RuntimePackage{}, &RuntimePackageList{})
}
