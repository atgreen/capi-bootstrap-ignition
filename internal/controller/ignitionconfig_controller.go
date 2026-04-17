// Copyright 2026 Anthony Green
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	bootstrapv1alpha1 "github.com/atgreen/capi-bootstrap-ignition/api/v1alpha1"
)

const finalizerName = "bootstrap.cluster.x-k8s.io/ignitionconfig"

// IgnitionConfigReconciler reconciles an IgnitionConfig object.
type IgnitionConfigReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=bootstrap.cluster.x-k8s.io,resources=ignitionconfigs,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=bootstrap.cluster.x-k8s.io,resources=ignitionconfigs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=bootstrap.cluster.x-k8s.io,resources=ignitionconfigs/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete

// Reconcile reads the referenced ignition Secret and creates the
// bootstrap data Secret that CAPI expects.
func (r *IgnitionConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Fetch the IgnitionConfig.
	config := &bootstrapv1alpha1.IgnitionConfig{}
	if err := r.Get(ctx, req.NamespacedName, config); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Handle deletion.
	if !config.DeletionTimestamp.IsZero() {
		controllerutil.RemoveFinalizer(config, finalizerName)
		return ctrl.Result{}, r.Update(ctx, config)
	}

	// Add finalizer.
	if !controllerutil.ContainsFinalizer(config, finalizerName) {
		controllerutil.AddFinalizer(config, finalizerName)
		if err := r.Update(ctx, config); err != nil {
			return ctrl.Result{}, err
		}
	}

	// If already ready, nothing to do.
	if config.Status.Ready {
		return ctrl.Result{}, nil
	}

	// Read the source Secret.
	sourceSecret := &corev1.Secret{}
	sourceKey := types.NamespacedName{
		Namespace: config.Namespace,
		Name:      config.Spec.SecretRef.Name,
	}
	if err := r.Get(ctx, sourceKey, sourceSecret); err != nil {
		if apierrors.IsNotFound(err) {
			log.Info("Source secret not found, requeueing", "secret", sourceKey.Name)
			return ctrl.Result{RequeueAfter: 10_000_000_000}, nil // 10s
		}
		return ctrl.Result{}, err
	}

	// Extract the ignition data.
	ignitionData, ok := sourceSecret.Data["value"]
	if !ok {
		return ctrl.Result{}, fmt.Errorf("source secret %q missing 'value' key", sourceKey.Name)
	}

	// Create or update the data Secret that CAPI reads.
	dataSecretName := config.Name + "-bootstrap-data"
	dataSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      dataSecretName,
			Namespace: config.Namespace,
			Labels: map[string]string{
				"cluster.x-k8s.io/watch": "",
			},
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: config.APIVersion,
					Kind:       config.Kind,
					Name:       config.Name,
					UID:        config.UID,
				},
			},
		},
		Data: map[string][]byte{
			"value":  ignitionData,
			"format": []byte("ignition"),
		},
	}

	existing := &corev1.Secret{}
	if err := r.Get(ctx, types.NamespacedName{Namespace: config.Namespace, Name: dataSecretName}, existing); err != nil {
		if apierrors.IsNotFound(err) {
			if err := r.Create(ctx, dataSecret); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to create data secret: %w", err)
			}
			log.Info("Created bootstrap data secret", "secret", dataSecretName)
		} else {
			return ctrl.Result{}, err
		}
	}

	// Update status.
	config.Status.Ready = true
	config.Status.DataSecretName = &dataSecretName
	if err := r.Status().Update(ctx, config); err != nil {
		return ctrl.Result{}, err
	}

	log.Info("IgnitionConfig ready", "dataSecret", dataSecretName)
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *IgnitionConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&bootstrapv1alpha1.IgnitionConfig{}).
		Named("ignitionconfig").
		Complete(r)
}
