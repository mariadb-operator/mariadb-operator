package builder

import (
	"fmt"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	metadata "github.com/mariadb-operator/mariadb-operator/v27/pkg/builder/metadata"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

// ClusterRoleBindingOwnerUIDAnnotation tracks the MariaDB owner without an
// ownerReference: a cluster-scoped object cannot be owned by a namespaced one.
const ClusterRoleBindingOwnerUIDAnnotation = "k8s.mariadb.com/owner-uid"

func (b *Builder) BuildServiceAccount(key types.NamespacedName, owner metav1.Object,
	meta *mariadbv1alpha1.Metadata) (*corev1.ServiceAccount, error) {
	objMeta :=
		metadata.NewMetadataBuilder(key).
			WithMetadata(meta).
			Build()
	sa := &corev1.ServiceAccount{
		ObjectMeta: objMeta,
	}
	if err := controllerutil.SetControllerReference(owner, sa, b.scheme); err != nil {
		return nil, fmt.Errorf("error setting controller reference to ServiceAccount: %v", err)
	}
	return sa, nil
}

func (b *Builder) BuildRole(key types.NamespacedName, owner metav1.Object, meta *mariadbv1alpha1.Metadata,
	rules []rbacv1.PolicyRule) (*rbacv1.Role, error) {
	objMeta :=
		metadata.NewMetadataBuilder(key).
			WithMetadata(meta).
			Build()
	r := &rbacv1.Role{
		ObjectMeta: objMeta,
		Rules:      rules,
	}
	if err := controllerutil.SetControllerReference(owner, r, b.scheme); err != nil {
		return nil, fmt.Errorf("error setting controller reference to Role: %v", err)
	}
	return r, nil
}

func (b *Builder) BuildRoleBinding(key types.NamespacedName, owner metav1.Object, meta *mariadbv1alpha1.Metadata,
	sa *corev1.ServiceAccount, roleRef rbacv1.RoleRef) (*rbacv1.RoleBinding, error) {
	objMeta :=
		metadata.NewMetadataBuilder(key).
			WithMetadata(meta).
			Build()
	rb := &rbacv1.RoleBinding{
		ObjectMeta: objMeta,
		Subjects: []rbacv1.Subject{
			{
				APIGroup:  corev1.GroupName,
				Kind:      "ServiceAccount",
				Name:      sa.Name,
				Namespace: sa.Namespace,
			},
		},
		RoleRef: roleRef,
	}
	if err := controllerutil.SetControllerReference(owner, rb, b.scheme); err != nil {
		return nil, fmt.Errorf("error setting controller reference to RoleBinding: %v", err)
	}
	return rb, nil
}

func (b *Builder) BuildClusterRoleBinding(key types.NamespacedName, owner metav1.Object, meta *mariadbv1alpha1.Metadata,
	sa *corev1.ServiceAccount, roleRef rbacv1.RoleRef) (*rbacv1.ClusterRoleBinding, error) {
	objMeta :=
		metadata.NewMetadataBuilder(key).
			WithMetadata(meta).
			Build()
	if objMeta.Annotations == nil {
		objMeta.Annotations = map[string]string{}
	}
	objMeta.Annotations[ClusterRoleBindingOwnerUIDAnnotation] = string(owner.GetUID())
	rb := &rbacv1.ClusterRoleBinding{
		ObjectMeta: objMeta,
		Subjects: []rbacv1.Subject{
			{
				APIGroup:  corev1.GroupName,
				Kind:      "ServiceAccount",
				Name:      sa.Name,
				Namespace: sa.Namespace,
			},
		},
		RoleRef: roleRef,
	}
	return rb, nil
}
