package rbac

import (
	"context"
	"fmt"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/builder"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type RBACReconciler struct {
	client.Client
	builder *builder.Builder
}

func NewRBACReconciler(client client.Client, builder *builder.Builder) *RBACReconciler {
	return &RBACReconciler{
		Client:  client,
		builder: builder,
	}
}

func (r *RBACReconciler) ReconcileServiceAccount(ctx context.Context, key types.NamespacedName, owner metav1.Object,
	meta *mariadbv1alpha1.Metadata) (*corev1.ServiceAccount, error) {
	var existingSA corev1.ServiceAccount
	err := r.Get(ctx, key, &existingSA)
	if err == nil {
		return &existingSA, nil
	}
	if !apierrors.IsNotFound(err) {
		return nil, fmt.Errorf("error getting ServiceAccount: %v", err)
	}

	sa, err := r.builder.BuildServiceAccount(key, owner, meta)
	if err != nil {
		return nil, fmt.Errorf("error building ServiceAccount: %v", err)
	}
	if err := r.Create(ctx, sa); err != nil {
		return nil, fmt.Errorf("error creating ServiceAccount: %v", err)
	}
	return sa, nil
}

func (r *RBACReconciler) ReconcileRole(ctx context.Context, key types.NamespacedName, owner metav1.Object,
	meta *mariadbv1alpha1.Metadata, rules []rbacv1.PolicyRule) (*rbacv1.Role, error) {
	role, err := r.builder.BuildRole(key, owner, meta, rules)
	if err != nil {
		return nil, fmt.Errorf("error building Role: %v", err)
	}

	var existingRole rbacv1.Role
	if err := r.Get(ctx, key, &existingRole); err != nil {
		if !apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("error getting Role: %v", err)
		}
		if err := r.Create(ctx, role); err != nil {
			return nil, fmt.Errorf("error creating Role: %v", err)
		}
		return role, nil
	}

	patch := client.MergeFrom(existingRole.DeepCopy())
	existingRole.Rules = rules
	if err := r.Patch(ctx, &existingRole, patch); err != nil {
		return nil, err
	}
	return &existingRole, nil
}

func (r *RBACReconciler) ReconcileRoleBinding(ctx context.Context, key types.NamespacedName, owner metav1.Object,
	meta *mariadbv1alpha1.Metadata, sa *corev1.ServiceAccount, roleRef rbacv1.RoleRef) error {
	rb, err := r.builder.BuildRoleBinding(key, owner, meta, sa, roleRef)
	if err != nil {
		return fmt.Errorf("error building RoleBinding: %v", err)
	}

	var existingRB rbacv1.RoleBinding
	if err := r.Get(ctx, key, &existingRB); err != nil {
		if !apierrors.IsNotFound(err) {
			return fmt.Errorf("error getting RoleBinding: %v", err)
		}
		return r.Create(ctx, rb)
	}

	patch := client.MergeFrom(existingRB.DeepCopy())
	existingRB.RoleRef = roleRef
	return r.Patch(ctx, &existingRB, patch)
}

func (r *RBACReconciler) ReconcileMariadbRBAC(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB) error {
	key := mariadb.Spec.ServiceAccountKey(mariadb.ObjectMeta)
	sa, err := r.ReconcileServiceAccount(ctx, key, mariadb, mariadb.Spec.InheritMetadata)
	if err != nil {
		return fmt.Errorf("error reconciling ServiceAccount: %v", err)
	}

	rules := []rbacv1.PolicyRule{
		{
			APIGroups: []string{
				mariadbv1alpha1.GroupVersion.Group,
			},
			Resources: []string{
				"mariadbs",
				"pointintimerecoveries",
				"physicalbackups",
			},
			Verbs: []string{
				"get",
			},
		},
		{
			APIGroups: []string{
				mariadbv1alpha1.GroupVersion.Group,
			},
			Resources: []string{
				"mariadbs/status",
				"pointintimerecoveries/status",
			},
			Verbs: []string{
				"get",
				"patch",
				"update",
			},
		},
		{
			APIGroups: []string{
				corev1.GroupName,
			},
			Resources: []string{
				"pods",
			},
			Verbs: []string{
				"get",
			},
		},
		{
			APIGroups: []string{
				"events.k8s.io",
			},
			Resources: []string{
				"events",
			},
			Verbs: []string{
				"create",
				"patch",
			},
		},
	}
	role, err := r.ReconcileRole(ctx, key, mariadb, mariadb.Spec.InheritMetadata, rules)
	if err != nil {
		return fmt.Errorf("error reconciling Role: %v", err)
	}

	roleRef := rbacv1.RoleRef{
		APIGroup: rbacv1.GroupName,
		Kind:     "Role",
		Name:     role.Name,
	}
	if err := r.ReconcileRoleBinding(ctx, key, mariadb, mariadb.Spec.InheritMetadata, sa, roleRef); err != nil {
		return fmt.Errorf("error reconciling RoleBinding: %v", err)
	}

	_, agent, err := mariadb.GetDataPlaneAgent()
	if err != nil {
		return fmt.Errorf("error getting data-plane agent: %v", err)
	}

	k8sAuth := ptr.Deref(agent.KubernetesAuth, mariadbv1alpha1.KubernetesAuth{})
	if k8sAuth.Enabled {
		authDelegatorRoleRef := rbacv1.RoleRef{
			APIGroup: rbacv1.GroupName,
			Kind:     "ClusterRole",
			Name:     "system:auth-delegator",
		}
		key := types.NamespacedName{
			Name:      fmt.Sprintf("%s:auth-delegator", k8sAuth.AuthDelegatorRoleNameOrDefault(mariadb)),
			Namespace: mariadb.Namespace,
		}
		if err := r.reconcileClusterRoleBinding(ctx, key, mariadb, sa, authDelegatorRoleRef); err != nil {
			return fmt.Errorf("error reconciling system:auth-delegator ClusterRoleBinding: %v", err)
		}
	}
	return nil
}

func (r *RBACReconciler) reconcileClusterRoleBinding(ctx context.Context, key types.NamespacedName, mariadb *mariadbv1alpha1.MariaDB,
	sa *corev1.ServiceAccount, roleRef rbacv1.RoleRef) error {
	var existingCRB rbacv1.ClusterRoleBinding
	err := r.Get(ctx, key, &existingCRB)
	if err == nil {
		if !isOwnedBy(mariadb, &existingCRB) {
			return fmt.Errorf(
				"ClusterRoleBinding '%s' already exists. Specify a different one via 'spec.galera.agent.kubernetesAuth.authDelegatorRoleName'",
				existingCRB.Name,
			)
		}
		// Existing CRBs carry an invalid namespaced ownerReference; strip it and
		// move ownership to the annotation so the GC stops warning.
		if len(existingCRB.OwnerReferences) > 0 ||
			existingCRB.Annotations[builder.ClusterRoleBindingOwnerUIDAnnotation] != string(mariadb.GetUID()) {
			patch := client.MergeFrom(existingCRB.DeepCopy())
			existingCRB.OwnerReferences = nil
			if existingCRB.Annotations == nil {
				existingCRB.Annotations = map[string]string{}
			}
			existingCRB.Annotations[builder.ClusterRoleBindingOwnerUIDAnnotation] = string(mariadb.GetUID())
			if err := r.Patch(ctx, &existingCRB, patch); err != nil {
				return fmt.Errorf("error patching ClusterRoleBinding: %v", err)
			}
		}
		return nil
	}
	if !apierrors.IsNotFound(err) {
		return fmt.Errorf("error getting ClusterRoleBinding: %v", err)
	}

	crdb, err := r.builder.BuildClusterRoleBinding(key, mariadb, mariadb.Spec.InheritMetadata, sa, roleRef)
	if err != nil {
		return fmt.Errorf("error building ClusterRoleBinding: %v", err)
	}
	if err := r.Create(ctx, crdb); err != nil {
		return fmt.Errorf("error creating ClusterRoleBinding: %v", err)
	}
	return nil
}

func isOwnedBy(owner client.Object, child client.Object) bool {
	ownerReferences := child.GetOwnerReferences()
	for _, ownerRef := range ownerReferences {
		if ownerRef.UID == owner.GetUID() {
			return true
		}
	}
	if crb, ok := child.(*rbacv1.ClusterRoleBinding); ok {
		return crb.Annotations[builder.ClusterRoleBindingOwnerUIDAnnotation] == string(owner.GetUID())
	}
	return false
}
