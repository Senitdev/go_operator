/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	moncrdsv2beta2 "github.com/devgalsen/goOperator/api/v2beta2"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	meta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// GoApiReconciler reconciles a GoApi object
type GoApiReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=moncrds.senitdev.com,resources=goapis,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=moncrds.senitdev.com,resources=goapis/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=moncrds.senitdev.com,resources=goapis/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop
func (r *GoApiReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)
	var app moncrdsv2beta2.GoApi
	if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	labels := map[string]string{
		"app.kubernetes.io/name": app.Name,
	}

	// [CORRECTION] Lecture sécurisée : Uniquement si un nom de ConfigMap est fourni
	if app.Spec.ConfigMapName != "" {
		configMap := &corev1.ConfigMap{}
		errConfig := r.Get(ctx, client.ObjectKey{
			Name:      app.Spec.ConfigMapName,
			Namespace: app.Namespace,
		}, configMap)

		if errConfig != nil {
			if client.IgnoreNotFound(errConfig) != nil {
				log.Error(errConfig, "Erreur lors de la récupération de la ConfigMap")
				return ctrl.Result{}, errConfig
			}
			log.Info("⚠️ ConfigMap spécifiée introuvable (Normal en Test Unitaire)", "name", app.Spec.ConfigMapName)
		} else {
			log.Info("ConfigMap data chargée avec succès", "data", configMap.Data)
		}
	}

	// construire le deploiement souhaité
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
		},
	}

	//on surveille le déploiement
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, deployment, func() error {
		if err := ctrl.SetControllerReference(
			&app, deployment, r.Scheme,
		); err != nil {
			return err
		}

		replicas := app.Spec.Replicas
		deployment.Labels = labels

		// [CORRECTION] Construction dynamique et conditionnelle de la section EnvFrom
		var envFromSources []corev1.EnvFromSource
		if app.Spec.ConfigMapName != "" {
			envFromSources = []corev1.EnvFromSource{
				{
					ConfigMapRef: &corev1.ConfigMapEnvSource{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: app.Spec.ConfigMapName,
						},
					},
				},
			}
		}

		deployment.Spec = appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					//1.Declaration du volume au niveau du pod
					Volumes: []corev1.Volume{
						{
							Name: "shared-data",
							VolumeSource: corev1.VolumeSource{
								EmptyDir: &corev1.EmptyDirVolumeSource{},
							},
						},
					},
					Containers: []corev1.Container{
						{
							Name:  "app",
							Image: app.Spec.Image,
							Ports: []corev1.ContainerPort{
								{
									Name:          "http",
									ContainerPort: app.Spec.Port,
								},
							},
							// Injection des variables d'environnement (dynamique ou vide)
							EnvFrom: envFromSources,
							//2.Montage du volume
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "shared-data",
									MountPath: "/app/uploads",
								},
							},
						},
					},
				},
			},
		}
		return nil
	})
	if err != nil {
		log.Error(err, "Unable to reconcile Deployment")
		return ctrl.Result{}, err
	}
	log.Info("Goapi reconciled",
		"name", app.Name,
		"namespace", app.Namespace,
	)
	//on construit le service souhaiter
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
		},
	}
	//on surveille le service
	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, service, func() error {
		if err := ctrl.SetControllerReference(
			&app, service, r.Scheme,
		); err != nil {
			return err
		}
		service.Spec = corev1.ServiceSpec{
			Type:     corev1.ServiceTypeClusterIP,
			Selector: labels,
			Ports: []corev1.ServicePort{
				{
					Name: "http",
					Port: app.Spec.Port,
				},
			},
		}
		return nil
	})
	if err != nil {
		log.Error(err, "Unable to reconcile Service")
		return ctrl.Result{}, err
	}
	log.Info("Service reconciled",
		"name", app.Name,
		"namespace", app.Namespace,
	)
	//Read the last deployment
	if err := r.Get(ctx, client.ObjectKey{
		Name:      app.Name,
		Namespace: app.Namespace,
	}, deployment); err != nil {
		return ctrl.Result{}, err
	}

	// keep the current status on the patch base
	base := app.DeepCopy()

	//synchronize observed replicas counts
	app.Status.Replicas = deployment.Status.Replicas
	app.Status.ReadyReplicas = deployment.Status.ReadyReplicas

	reason := "Progressing"
	message := "Waiting for all replicas become ready"
	conditionStatus := metav1.ConditionFalse
	desiredReplicas := int32(1)
	if deployment.Spec.Replicas != nil {
		desiredReplicas = *deployment.Spec.Replicas
	}

	// Inspect the Pods managed by this GoApp.
	pods := &corev1.PodList{}
	if err := r.List(
		ctx,
		pods,
		client.InNamespace(app.Namespace),
		client.MatchingLabels{
			"app.kubernetes.io/name": app.Name,
		},
	); err != nil {
		return ctrl.Result{}, err
	}

	// Look for container startup errors.
	for _, pod := range pods.Items {
		containerStatuses := append(
			[]corev1.ContainerStatus{},
			pod.Status.ContainerStatuses...,
		)

		containerStatuses = append(
			containerStatuses,
			pod.Status.InitContainerStatuses...,
		)

		for _, containerStatus := range containerStatuses {
			waiting := containerStatus.State.Waiting
			if waiting == nil {
				continue
			}

			switch waiting.Reason {
			case "ImagePullBackOff", "ErrImagePull":
				reason = waiting.Reason
				message = waiting.Message
			case "CrashLoopBackOff":
				reason = waiting.Reason
				message = waiting.Message
			}

			if reason == "ImagePullBackOff" ||
				reason == "ErrImagePull" ||
				reason == "CrashLoopBackOff" {
				break
			}
		}

		if reason == "ImagePullBackOff" ||
			reason == "ErrImagePull" ||
			reason == "CrashLoopBackOff" {
			break
		}
	}

	// Mark Ready only when all desired replicas are ready.
	if desiredReplicas > 0 &&
		deployment.Status.ReadyReplicas >= desiredReplicas {
		conditionStatus = metav1.ConditionTrue
		reason = "Available"
		message = "All desired replicas are ready"
	}

	meta.SetStatusCondition(&app.Status.Conditions, metav1.Condition{
		Type:               "Ready",
		Status:             conditionStatus,
		ObservedGeneration: app.Generation,
		Reason:             reason,
		Message:            message,
	})
	if err := r.Status().Patch(ctx, &app, client.MergeFrom(base)); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *GoApiReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&moncrdsv2beta2.GoApi{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Named("goapi").
		Complete(r)
}
