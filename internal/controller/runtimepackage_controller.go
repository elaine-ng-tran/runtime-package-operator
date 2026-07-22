/*
Copyright 2026.
*/

package controller

import (
	"context"
	"os/exec"
	"strings"
	"time"

	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	runtimev1alpha1 "github.com/elaine-ng-tran/runtime-package-operator/api/v1alpha1"
)

type RuntimePackageReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=runtime.elainelab.dev,resources=runtimepackages,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=runtime.elainelab.dev,resources=runtimepackages/status,verbs=get;update;patch

func runHelm(args ...string) (string, error) {
	cmd := exec.Command("helm", args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func releaseExists(releaseName, namespace string) bool {
	out, _ := runHelm("status", releaseName, "-n", namespace)
	return !strings.Contains(out, "not found") && out != ""
}

func (r *RuntimePackageReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := ctrl.LoggerFrom(ctx)

	var rp runtimev1alpha1.RuntimePackage
	if err := r.Get(ctx, req.NamespacedName, &rp); err != nil {
		if k8serrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	if rp.Status.Phase == "" {
		rp.Status.Phase = runtimev1alpha1.PhasePending
	}

	switch rp.Status.Phase {

	case runtimev1alpha1.PhasePending:
		if rp.Spec.PackageName == "" || rp.Spec.ChartRepo == "" || rp.Spec.ChartName == "" || rp.Spec.TargetVersion == "" {
			rp.Status.Phase = runtimev1alpha1.PhaseFailed
			rp.Status.Message = "missing required spec fields"
		} else {
			rp.Status.Phase = runtimev1alpha1.PhaseValidating
			rp.Status.Message = "spec validated"
		}

	case runtimev1alpha1.PhaseValidating:
		rp.Status.Phase = runtimev1alpha1.PhaseInstalling
		rp.Status.Message = "beginning install"

	case runtimev1alpha1.PhaseInstalling, runtimev1alpha1.PhaseUpgrading:
		var out string
		var err error

		if !releaseExists(rp.Spec.ReleaseName, rp.Spec.ReleaseNamespace) {
			out, err = runHelm("install", rp.Spec.ReleaseName, rp.Spec.ChartName,
				"--repo", rp.Spec.ChartRepo,
				"--version", rp.Spec.TargetVersion,
				"--namespace", rp.Spec.ReleaseNamespace,
				"--create-namespace")
		} else {
			out, err = runHelm("upgrade", rp.Spec.ReleaseName, rp.Spec.ChartName,
				"--repo", rp.Spec.ChartRepo,
				"--version", rp.Spec.TargetVersion,
				"--namespace", rp.Spec.ReleaseNamespace)
		}

		if err != nil {
			if rp.Status.LastSuccessfulRelease != "" && rp.Status.LastSuccessfulRelease != rp.Spec.TargetVersion {
				rp.Status.Phase = runtimev1alpha1.PhaseRollingBack
				rp.Status.Message = "install/upgrade failed, rolling back: " + out
			} else {
				rp.Status.Phase = runtimev1alpha1.PhaseFailed
				rp.Status.Message = "install/upgrade failed, no prior good release to roll back to: " + out
			}
			break
		}

		rp.Status.Phase = runtimev1alpha1.PhaseReady
		rp.Status.InstalledVersion = rp.Spec.TargetVersion
		rp.Status.LastSuccessfulRelease = rp.Spec.TargetVersion
		rp.Status.Message = "release reconciled successfully"

	case runtimev1alpha1.PhaseRollingBack:
		out, err := runHelm("rollback", rp.Spec.ReleaseName, "0", "-n", rp.Spec.ReleaseNamespace)
		if err != nil {
			rp.Status.Phase = runtimev1alpha1.PhaseFailed
			rp.Status.Message = "rollback itself failed: " + out
			break
		}
		rp.Status.Phase = runtimev1alpha1.PhaseFailed
		rp.Status.InstalledVersion = rp.Status.LastSuccessfulRelease
		rp.Status.Message = "rolled back successfully to last known-good release after failed reconcile"

	case runtimev1alpha1.PhaseReady:
		if rp.Status.InstalledVersion != rp.Spec.TargetVersion {
			rp.Status.Phase = runtimev1alpha1.PhaseUpgrading
			rp.Status.Message = "target version changed, upgrading"
		}

	case runtimev1alpha1.PhaseFailed:
		logger.Info("runtime package in failed state", "message", rp.Status.Message)
	}

	rp.Status.LastReconcileTime = metav1.Now()
	if err := r.Status().Update(ctx, &rp); err != nil {
		return ctrl.Result{}, err
	}

	if rp.Status.Phase == runtimev1alpha1.PhaseFailed || rp.Status.Phase == runtimev1alpha1.PhaseReady {
		return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
	}
	return ctrl.Result{RequeueAfter: 2 * time.Second}, nil
}

func (r *RuntimePackageReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&runtimev1alpha1.RuntimePackage{}).
		Complete(r)
}
