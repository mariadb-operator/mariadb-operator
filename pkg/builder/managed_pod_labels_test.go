package builder

import (
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func TestOperatorManagedPodLabels(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	key := types.NamespacedName{Name: "example", Namespace: "test"}
	const managedBy = "app.kubernetes.io/managed-by"

	mdb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
		Spec: mariadbv1alpha1.MariaDBSpec{
			UpdateStrategy: mariadbv1alpha1.UpdateStrategy{Type: mariadbv1alpha1.ReplicasFirstPrimaryLastUpdateType},
			InheritMetadata: &mariadbv1alpha1.Metadata{Labels: map[string]string{
				managedBy: "helm",
			}},
			MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
				PodMetadata: &mariadbv1alpha1.Metadata{Labels: map[string]string{
					managedBy: "my-application",
					"custom":  "preserved",
				}},
			},
			Metrics: &mariadbv1alpha1.MariadbMetrics{
				Enabled: true,
				Exporter: mariadbv1alpha1.Exporter{
					PodMetadata: &mariadbv1alpha1.Metadata{Labels: map[string]string{
						managedBy: "my-application",
					}},
				},
			},
		},
	}
	sts, err := builder.BuildMariadbStatefulSet(mdb, key, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkManagedPodLabels(t, &sts.Spec.Template, sts.Spec.Selector, sts.Labels)
	if got := sts.Labels[managedBy]; got != "helm" {
		t.Errorf("inherited StatefulSet managed-by label: got %q, want helm", got)
	}
	if got := sts.Spec.Template.Labels["custom"]; got != "preserved" {
		t.Errorf("MariaDB Pod custom label: got %q, want preserved", got)
	}
	deploy, err := builder.BuildExporterDeployment(mdb, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkManagedPodLabels(t, &deploy.Spec.Template, deploy.Spec.Selector, deploy.Labels)

	mxs := &mariadbv1alpha1.MaxScale{
		ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
		Spec: mariadbv1alpha1.MaxScaleSpec{
			MaxScalePodTemplate: mariadbv1alpha1.MaxScalePodTemplate{
				PodMetadata: &mariadbv1alpha1.Metadata{Labels: map[string]string{
					managedBy: "my-application",
				}},
			},
			Metrics: &mariadbv1alpha1.MaxScaleMetrics{
				Enabled: true,
				Exporter: mariadbv1alpha1.Exporter{
					PodMetadata: &mariadbv1alpha1.Metadata{Labels: map[string]string{
						managedBy: "my-application",
					}},
				},
			},
		},
	}
	maxscaleSTS, err := builder.BuildMaxscaleStatefulSet(mxs, key, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkManagedPodLabels(t, &maxscaleSTS.Spec.Template, maxscaleSTS.Spec.Selector, maxscaleSTS.Labels)
	maxscaleDeploy, err := builder.BuildMaxScaleExporterDeployment(mxs, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkManagedPodLabels(t, &maxscaleDeploy.Spec.Template, maxscaleDeploy.Spec.Selector, maxscaleDeploy.Labels)

	backup := &mariadbv1alpha1.Backup{
		ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
		Spec: mariadbv1alpha1.BackupSpec{
			Schedule: &mariadbv1alpha1.Schedule{Cron: "0 0 * * *"},
			JobPodTemplate: mariadbv1alpha1.JobPodTemplate{
				PodMetadata: &mariadbv1alpha1.Metadata{Labels: map[string]string{
					managedBy: "my-application",
				}},
			},
			Storage: mariadbv1alpha1.BackupStorage{S3: &mariadbv1alpha1.S3{}},
		},
	}
	job, err := builder.BuildBackupJob(key, backup, mdb)
	if err != nil {
		t.Fatal(err)
	}
	if got := job.Spec.Template.Labels[managedBy]; got != "mariadb-operator" {
		t.Errorf("Backup Pod managed-by label: got %q, want mariadb-operator", got)
	}
	if _, ok := job.Labels[managedBy]; ok {
		t.Errorf("Backup Job unexpectedly has Pod-only managed-by label: %v", job.Labels)
	}
	cronJob, err := builder.BuildBackupCronJob(key, backup, mdb)
	if err != nil {
		t.Fatal(err)
	}
	if got := cronJob.Spec.JobTemplate.Spec.Template.Labels[managedBy]; got != "mariadb-operator" {
		t.Errorf("scheduled Backup Pod managed-by label: got %q, want mariadb-operator", got)
	}

	sqlJob := &mariadbv1alpha1.SqlJob{
		ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
		Spec: mariadbv1alpha1.SqlJobSpec{
			SqlConfigMapKeyRef: &mariadbv1alpha1.ConfigMapKeySelector{},
			Schedule:           &mariadbv1alpha1.Schedule{Cron: "0 0 * * *"},
		},
	}
	sqlCronJob, err := builder.BuildSqlCronJob(key, sqlJob, mdb)
	if err != nil {
		t.Fatal(err)
	}
	if got := sqlCronJob.Spec.JobTemplate.Spec.Template.Labels[managedBy]; got != "mariadb-operator" {
		t.Errorf("scheduled SQL Pod managed-by label: got %q, want mariadb-operator", got)
	}
}

func checkManagedPodLabels(t *testing.T, pod *corev1.PodTemplateSpec, selector *metav1.LabelSelector, parentLabels map[string]string) {
	t.Helper()
	const key = "app.kubernetes.io/managed-by"
	if got := pod.Labels[key]; got != "mariadb-operator" {
		t.Errorf("Pod managed-by label: got %q, want mariadb-operator", got)
	}
	if _, ok := selector.MatchLabels[key]; ok {
		t.Errorf("immutable workload selector includes Pod-only label: %v", selector.MatchLabels)
	}
	// Parent metadata may inherit a user-supplied value; this feature only enforces Pod metadata.
	if parentLabels[key] == "mariadb-operator" {
		t.Errorf("parent object unexpectedly has operator Pod label: %v", parentLabels)
	}
	for k, v := range selector.MatchLabels {
		if pod.Labels[k] != v {
			t.Errorf("Pod label %q = %q, selector requires %q", k, pod.Labels[k], v)
		}
	}
}
