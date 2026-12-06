package controllers

import (
	"context"
	"errors"
	"fmt"
	"slices"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrs "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/auth/password"
	"github.com/cosmo-workspace/cosmo/pkg/clog"
	"github.com/cosmo-workspace/cosmo/pkg/instance"
	"github.com/cosmo-workspace/cosmo/pkg/kosmo"
	"github.com/cosmo-workspace/cosmo/pkg/useraddon"
)

// DashboardRoleBindingName is the name of the RoleBinding of the dashboard in the namespace of each user
const DashboardRoleBindingName = "cosmo-dashboard"

// DashboardRoleBinding is the RoleBinding which the controller creates in the namespace of each user, so that the
// dashboard can read and write the Secrets of the user (the password and the credentials of WebAuthn) only there.
type DashboardRoleBinding struct {
	// ClusterRole is the name of the ClusterRole to bind. Empty not to create the RoleBinding.
	ClusterRole string
	// ServiceAccount is the service account of the dashboard.
	ServiceAccount types.NamespacedName
}

// UserReconciler reconciles a User object
type UserReconciler struct {
	client.Client
	Recorder record.EventRecorder
	Scheme   *runtime.Scheme

	DashboardRoleBinding DashboardRoleBinding
}

func (r *UserReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := clog.FromContext(ctx).WithName("UserReconciler").WithValues("req", req)

	log.Debug().Info("start reconcile")

	var user cosmov1alpha1.User
	if err := r.Get(ctx, req.NamespacedName, &user); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	log = log.WithValues("UID", user.UID)
	ctx = clog.IntoContext(ctx, log)
	currentUser := user.DeepCopy()

	// reconcile namespace
	ns := corev1.Namespace{}
	ns.SetName(cosmov1alpha1.UserNamespace(user.Name))

	op, err := ctrl.CreateOrUpdate(ctx, r.Client, &ns, func() error {
		return r.patchNamespaceToUserDesired(&ns, user)
	})
	if err != nil {
		if apierrs.IsConflict(err) {
			return ctrl.Result{Requeue: true}, nil
		}
		kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeWarning, "SyncFailed", "Failed to sync namespace %s: %v", ns.Name, err)
		return ctrl.Result{}, fmt.Errorf("failed to sync namespace: %w", err)
	}
	if op != controllerutil.OperationResultNone {
		log.Info("namespace synced", "namespace", ns.Name)
		kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeNormal, "Synced", "Successfully reconciled. Namespace %s is %s", ns.Name, op)
	}

	user.Status.Phase = ns.Status.Phase

	gvk, err := apiutil.GVKForObject(&ns, r.Scheme)
	if err != nil {
		return ctrl.Result{}, err
	}

	user.Status.Namespace = cosmov1alpha1.ObjectRef{
		ObjectReference: corev1.ObjectReference{
			APIVersion: gvk.GroupVersion().String(),
			Kind:       gvk.Kind,
			Name:       ns.GetName(),
			UID:        ns.GetUID(),
		},
		CreationTimestamp: &ns.CreationTimestamp,
	}

	// bind the role of the dashboard before creating the password secret, which the dashboard waits for
	if r.DashboardRoleBinding.ClusterRole != "" {
		requeue, err := r.syncDashboardRoleBinding(ctx, user)
		if requeue {
			return ctrl.Result{Requeue: true}, nil
		}
		if err != nil {
			if apierrs.IsConflict(err) || apierrs.IsAlreadyExists(err) {
				return ctrl.Result{Requeue: true}, nil
			}
			kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeWarning, "SyncFailed", "Failed to sync rolebinding %s: %v", DashboardRoleBindingName, err)
			return ctrl.Result{}, fmt.Errorf("failed to sync rolebinding of the dashboard: %w", err)
		}
	}

	if user.Spec.AuthType == cosmov1alpha1.UserAuthTypePasswordSecert {
		// generate default password if password secret is not found
		if _, err := password.GetDefaultPassword(ctx, r.Client, user.Name); err != nil && apierrs.IsNotFound(err) {
			if err := password.ResetPassword(ctx, r.Client, user.Name); err != nil {
				if apierrs.IsConflict(err) {
					return ctrl.Result{Requeue: true}, nil
				}
				kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeWarning, "PasswordInitFailed", "Failed to reset password: %v", err)
				log.Error(err, "failed to reset password")
				return ctrl.Result{}, err
			}
			log.Info("password secret initialized")
			kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeNormal, "PasswordInitialized", "Successfully reset password secret")
		}
	}

	// reconcile user addon
	addonErrs := make([]error, 0)

	lastAddons := make([]cosmov1alpha1.ObjectRef, len(user.Status.Addons))
	copy(lastAddons, user.Status.Addons)

	currAddonsMap := make(map[types.UID]cosmov1alpha1.ObjectRef)
	for _, addon := range user.Spec.Addons {
		log.Debug().Info("syncing user addon", "addon", addon)

		inst := useraddon.EmptyInstanceObject(addon, user.GetName())
		if inst == nil {
			log.Error(errors.New("instance is nil"), "addon has no Template or ClusterTemplate", "addon", addon)
			continue
		}
		tmpl := useraddon.EmptyTemplateObject(addon)
		if err := r.Get(ctx, types.NamespacedName{Name: tmpl.GetName()}, tmpl); err != nil {
			addonErrs = append(addonErrs, fmt.Errorf("failed to create or update addon %s: failed to fetch template: %w", tmpl.GetName(), err))
			continue
		}

		op, err := controllerutil.CreateOrUpdate(ctx, r.Client, inst, func() error {
			if err := useraddon.PatchUserAddonInstanceAsDesired(inst, addon, user, r.Scheme); err != nil {
				return err
			}
			instance.Mutate(inst, tmpl)
			return nil
		})
		if err != nil {
			if apierrs.IsConflict(err) {
				// if conflict, retry
				return ctrl.Result{Requeue: true}, nil
			}
			addonErrs = append(addonErrs, fmt.Errorf("failed to create or update addon %s :%w", inst.GetSpec().Template.Name, err))
			continue
		}

		if op != controllerutil.OperationResultNone {
			log.Info("addon synced", "addon", addon)
			kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeNormal, "AddonSynced", "Addon %s is %s", addon.Template.Name, op)
		} else {
			log.Debug().Info("the result of update addon instance operation is None", "addon", addon)
		}

		ct := inst.GetCreationTimestamp()
		gvk, err := apiutil.GVKForObject(inst, r.Scheme)
		if err != nil {
			addonErrs = append(addonErrs, fmt.Errorf("failed to recognize addon instance GVK %s :%w", inst.GetSpec().Template.Name, err))
			continue
		}
		currAddonsMap[inst.GetUID()] = cosmov1alpha1.ObjectRef{
			ObjectReference: corev1.ObjectReference{
				APIVersion: gvk.GroupVersion().String(),
				Kind:       gvk.Kind,
				Name:       inst.GetName(),
				Namespace:  inst.GetNamespace(),
				UID:        inst.GetUID(),
			},
			CreationTimestamp: &ct,
		}
	}
	user.Status.Addons = objectRefMapToSlice(currAddonsMap)

	if len(addonErrs) > 0 {
		for _, e := range addonErrs {
			kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeWarning, "AddonFailed", "Failed to sync addon: %v", e)
			log.Error(e, "failed to sync user addon")
		}
		user.Status.Phase = "AddonFailed"
		err = addonErrs[0]
	}

	log.Debug().Info("checking shared workspace garbage collection", "sharedWorkspaces", user.Status.SharedWorkspaces)
	shouldRemoveSharedRef := make([]cosmov1alpha1.ObjectRef, 0)
	for _, sharedRef := range user.Status.SharedWorkspaces {
		var ws cosmov1alpha1.Workspace
		err := r.Get(ctx, client.ObjectKey{Name: sharedRef.Name, Namespace: sharedRef.Namespace}, &ws)
		if err != nil {
			log.Debug().Info("remove shared workspace in user status", "workspace", sharedRef, "error", err)
			shouldRemoveSharedRef = append(shouldRemoveSharedRef, sharedRef)
			continue
		}
		if !slices.ContainsFunc(ws.Spec.Network, func(r cosmov1alpha1.NetworkRule) bool {
			return slices.Contains(r.AllowedUsers, user.Name)
		}) {
			log.Debug().Info("remove shared workspace in user status", "workspace", sharedRef, "error", "not contained in allowed users")
			shouldRemoveSharedRef = append(shouldRemoveSharedRef, sharedRef)
			continue
		}
	}
	if len(shouldRemoveSharedRef) > 0 {
		log.Info("shared workspace removed from user status", "removed", shouldRemoveSharedRef)
		user.Status.SharedWorkspaces = slices.DeleteFunc(user.Status.SharedWorkspaces, func(r cosmov1alpha1.ObjectRef) bool {
			return slices.Contains(shouldRemoveSharedRef, r)
		})
	}

	// update user status
	if !equality.Semantic.DeepEqual(currentUser, &user) {
		log.Debug().PrintObjectDiff(currentUser, &user)
		if err := r.Status().Update(ctx, &user); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("status updated")
	}

	if user.Status.Phase != "AddonFailed" && !cosmov1alpha1.KeepResourceDeletePolicy(&user) {
		log.Debug().Info("checking useraddon garbage collection")
		shouldDeletes := objectRefNotExistsInMap(lastAddons, currAddonsMap)
		for _, d := range shouldDeletes {
			if skip, err := prune(ctx, r.Client, d); err != nil {
				log.Error(err, "failed to delete unused addon", "pruneAPIVersion", d.APIVersion, "pruneKind", d.Kind, "pruneName", d.Name, "pruneNamespace", d.Namespace)
				kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeWarning, "GCFailed", "Failed to delete unused addon: kind=%s name=%s namespace=%s", d.Kind, d.Name, d.Namespace)
			} else if !skip {
				log.Info("deleted unmanaged addon", "apiVersion", d.APIVersion, "kind", d.Kind, "name", d.Name, "namespace", d.Namespace)
				kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeNormal, "GC", "Deleted unmanaged addon: kind=%s name=%s namespace=%s", d.Kind, d.Name, d.Namespace)
			}
		}
	}

	log.Debug().Info("finish reconcile")
	return ctrl.Result{}, err
}

func (r *UserReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&cosmov1alpha1.User{}).
		Owns(&corev1.Namespace{}).
		Owns(&rbacv1.RoleBinding{}).
		Complete(r)
}

// syncDashboardRoleBinding creates or updates the RoleBinding of the dashboard in the namespace of the user.
// It returns true after it deletes the RoleBinding with another role, to create it again in the next reconcile,
// as the cache may still have the deleted one.
func (r *UserReconciler) syncDashboardRoleBinding(ctx context.Context, user cosmov1alpha1.User) (bool, error) {
	log := clog.FromContext(ctx)

	roleRef := rbacv1.RoleRef{
		APIGroup: rbacv1.GroupName,
		Kind:     "ClusterRole",
		Name:     r.DashboardRoleBinding.ClusterRole,
	}

	rb := rbacv1.RoleBinding{}
	rb.SetName(DashboardRoleBindingName)
	rb.SetNamespace(cosmov1alpha1.UserNamespace(user.Name))

	// roleRef cannot be changed: delete the RoleBinding with another role, and create it again
	if err := r.Get(ctx, client.ObjectKeyFromObject(&rb), &rb); err == nil {
		if rb.RoleRef != roleRef {
			if err := r.Delete(ctx, &rb, client.Preconditions{UID: &rb.UID}); err != nil && !apierrs.IsNotFound(err) {
				return false, err
			}
			log.Info("deleted rolebinding of the dashboard with another role", "namespace", rb.Namespace, "name", rb.Name)
			return true, nil
		}
	} else if !apierrs.IsNotFound(err) {
		return false, err
	}

	op, err := ctrl.CreateOrUpdate(ctx, r.Client, &rb, func() error {
		cosmov1alpha1.SetControllerManaged(&rb)
		rb.RoleRef = roleRef
		rb.Subjects = []rbacv1.Subject{{
			Kind:      rbacv1.ServiceAccountKind,
			Name:      r.DashboardRoleBinding.ServiceAccount.Name,
			Namespace: r.DashboardRoleBinding.ServiceAccount.Namespace,
		}}
		return cosmov1alpha1.SetOwnerReferenceIfNotKeepPolicy(&user, &rb, r.Scheme)
	})
	if err != nil {
		return false, err
	}
	if op != controllerutil.OperationResultNone {
		log.Info("rolebinding of the dashboard synced", "namespace", rb.Namespace, "name", rb.Name)
		kosmo.UserEventf(r.Recorder, &user, corev1.EventTypeNormal, "Synced", "RoleBinding %s is %s", rb.Name, op)
	}
	return false, nil
}

func (r *UserReconciler) patchNamespaceToUserDesired(ns *corev1.Namespace, user cosmov1alpha1.User) error {
	label := ns.GetLabels()
	if label == nil {
		label = make(map[string]string)
	}
	label[cosmov1alpha1.NamespaceLabelKeyUserName] = user.Name
	ns.SetLabels(label)

	if err := cosmov1alpha1.SetOwnerReferenceIfNotKeepPolicy(&user, ns, r.Scheme); err != nil {
		return fmt.Errorf("failed to set owner reference: %w", err)
	}

	return nil
}
