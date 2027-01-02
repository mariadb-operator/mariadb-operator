package v1alpha1

import (
	"time"

	"github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var _ = Describe("Backup webhook", func() {
	Context("When creating a Backup", func() {
		DescribeTable(
			"Should validate",
			func(backup *v1alpha1.Backup, wantErr bool) {
				err := k8sClient.Create(testCtx, backup)
				if wantErr {
					Expect(err).To(HaveOccurred())
				} else {
					Expect(err).ToNot(HaveOccurred())
				}
			},
			Entry(
				"No storage",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-invalid-storage",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						JobContainerTemplate: v1alpha1.JobContainerTemplate{
							Resources: &v1alpha1.ResourceRequirements{
								Requests: corev1.ResourceList{
									"cpu": resource.MustParse("100m"),
								},
							},
						},
						Compression: v1alpha1.CompressGzip,
						Storage:     v1alpha1.BackupStorage{},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
					},
				},
				true,
			),
			Entry(
				"Multiple storages",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-multiple-storages",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						JobContainerTemplate: v1alpha1.JobContainerTemplate{
							Resources: &v1alpha1.ResourceRequirements{
								Requests: corev1.ResourceList{
									"cpu": resource.MustParse("100m"),
								},
							},
						},
						Compression: v1alpha1.CompressGzip,
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
							},
							Volume: &v1alpha1.StorageVolumeSource{
								PersistentVolumeClaim: &v1alpha1.PersistentVolumeClaimVolumeSource{
									ClaimName: "TEST",
								},
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
					},
				},
				true,
			),
			Entry(
				"Single storage",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-single-storage",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						JobContainerTemplate: v1alpha1.JobContainerTemplate{
							Resources: &v1alpha1.ResourceRequirements{
								Requests: corev1.ResourceList{
									"cpu": resource.MustParse("100m"),
								},
							},
						},
						Compression: v1alpha1.CompressGzip,
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
					},
				},
				false,
			),
			Entry(
				"S3 with SSE-KMS",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-s3-sse-kms",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						Compression: v1alpha1.CompressGzip,
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
								SSE: &v1alpha1.SSEConfig{
									Type:     v1alpha1.SSETypeKMS,
									KMSKeyID: "alias/backups",
								},
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
					},
				},
				false,
			),
			Entry(
				"S3 with SSE and SSE-C",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-s3-sse-ssec",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						Compression: v1alpha1.CompressGzip,
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
								SSE: &v1alpha1.SSEConfig{
									Type:     v1alpha1.SSETypeKMS,
									KMSKeyID: "alias/backups",
								},
								SSEC: &v1alpha1.SSECConfig{
									CustomerKeySecretKeyRef: v1alpha1.SecretKeySelector{
										LocalObjectReference: v1alpha1.LocalObjectReference{
											Name: "ssec-key",
										},
										Key: "key",
									},
								},
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
					},
				},
				true,
			),
			Entry(
				"S3 with SSE-S3 and KMS key",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-s3-sse-s3-kms-key",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						Compression: v1alpha1.CompressGzip,
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
								SSE: &v1alpha1.SSEConfig{
									Type:     v1alpha1.SSETypeS3,
									KMSKeyID: "alias/backups",
								},
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
					},
				},
				true,
			),
			Entry(
				"Invalid compression",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-invalid-compression",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						JobContainerTemplate: v1alpha1.JobContainerTemplate{
							Resources: &v1alpha1.ResourceRequirements{
								Requests: corev1.ResourceList{
									"cpu": resource.MustParse("100m"),
								},
							},
						},
						Compression: v1alpha1.CompressAlgorithm("foo"),
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
					},
				},
				true,
			),
			Entry(
				"Invalid schedule",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-invalid-schedule",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						JobContainerTemplate: v1alpha1.JobContainerTemplate{
							Resources: &v1alpha1.ResourceRequirements{
								Requests: corev1.ResourceList{
									"cpu": resource.MustParse("100m"),
								},
							},
						},
						Schedule: &v1alpha1.Schedule{
							Cron: "foo",
						},
						Compression: v1alpha1.CompressGzip,
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
					},
				},
				true,
			),
			Entry(
				"Invalid history limits",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-invalid-history-limits",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						JobContainerTemplate: v1alpha1.JobContainerTemplate{
							Resources: &v1alpha1.ResourceRequirements{
								Requests: corev1.ResourceList{
									"cpu": resource.MustParse("100m"),
								},
							},
						},
						Schedule: &v1alpha1.Schedule{
							Cron: "*/1 * * * *",
						},
						Compression: v1alpha1.CompressGzip,
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
						CronJobTemplate: v1alpha1.CronJobTemplate{
							SuccessfulJobsHistoryLimit: ptr.To[int32](-5),
							FailedJobsHistoryLimit:     ptr.To[int32](-5),
						},
					},
				},
				true,
			),
			Entry(
				"Invalid staging storage",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-invalid-staging-storage",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						JobContainerTemplate: v1alpha1.JobContainerTemplate{
							Resources: &v1alpha1.ResourceRequirements{
								Requests: corev1.ResourceList{
									"cpu": resource.MustParse("100m"),
								},
							},
						},
						Schedule: &v1alpha1.Schedule{
							Cron: "*/1 * * * *",
						},
						Compression: v1alpha1.CompressGzip,
						Storage: v1alpha1.BackupStorage{
							Volume: &v1alpha1.StorageVolumeSource{
								EmptyDir: &v1alpha1.EmptyDirVolumeSource{},
							},
						},
						StagingStorage: &v1alpha1.StagingStorage{
							PersistentVolumeClaim: &v1alpha1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{
									corev1.ReadWriteOnce,
								},
								Resources: corev1.VolumeResourceRequirements{
									Requests: corev1.ResourceList{
										"storage": resource.MustParse("300Mi"),
									},
								},
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
					},
				},
				true,
			),
			Entry(
				"S3 and AzureBlob storages",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-s3-abs",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
							},
							AzureBlob: &v1alpha1.AzureBlob{
								ContainerName: "test",
								ServiceURL:    "https://test.blob.core.windows.net/",
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit: 10,
					},
				},
				true,
			),
			Entry(
				"PersistentVolumeClaim and staging storage",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-pvc-staging",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						Storage: v1alpha1.BackupStorage{
							PersistentVolumeClaim: &v1alpha1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{
									corev1.ReadWriteOnce,
								},
								Resources: corev1.VolumeResourceRequirements{
									Requests: corev1.ResourceList{
										"storage": resource.MustParse("300Mi"),
									},
								},
							},
						},
						StagingStorage: &v1alpha1.StagingStorage{
							PersistentVolumeClaim: &v1alpha1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{
									corev1.ReadWriteOnce,
								},
								Resources: corev1.VolumeResourceRequirements{
									Requests: corev1.ResourceList{
										"storage": resource.MustParse("300Mi"),
									},
								},
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit: 10,
					},
				},
				true,
			),
			Entry(
				"AzureBlob storage",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-abs",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						Storage: v1alpha1.BackupStorage{
							AzureBlob: &v1alpha1.AzureBlob{
								ContainerName: "test",
								ServiceURL:    "https://test.blob.core.windows.net/",
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit: 10,
					},
				},
				false,
			),
			Entry(
				"AzureBlob and staging storage",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-abs-staging",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						Storage: v1alpha1.BackupStorage{
							AzureBlob: &v1alpha1.AzureBlob{
								ContainerName: "test",
								ServiceURL:    "https://test.blob.core.windows.net/",
							},
						},
						StagingStorage: &v1alpha1.StagingStorage{
							PersistentVolumeClaim: &v1alpha1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{
									corev1.ReadWriteOnce,
								},
								Resources: corev1.VolumeResourceRequirements{
									Requests: corev1.ResourceList{
										"storage": resource.MustParse("300Mi"),
									},
								},
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit: 10,
					},
				},
				false,
			),
			Entry(
				"Valid",
				&v1alpha1.Backup{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "backup-valid",
						Namespace: testNamespace,
					},
					Spec: v1alpha1.BackupSpec{
						JobContainerTemplate: v1alpha1.JobContainerTemplate{
							Resources: &v1alpha1.ResourceRequirements{
								Requests: corev1.ResourceList{
									"cpu": resource.MustParse("100m"),
								},
							},
						},
						Schedule: &v1alpha1.Schedule{
							Cron: "*/1 * * * *",
						},
						Compression: v1alpha1.CompressGzip,
						Storage: v1alpha1.BackupStorage{
							S3: &v1alpha1.S3{
								Bucket:   "test",
								Endpoint: "test",
							},
						},
						StagingStorage: &v1alpha1.StagingStorage{
							PersistentVolumeClaim: &v1alpha1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{
									corev1.ReadWriteOnce,
								},
								Resources: corev1.VolumeResourceRequirements{
									Requests: corev1.ResourceList{
										"storage": resource.MustParse("300Mi"),
									},
								},
							},
						},
						MariaDBRef: v1alpha1.MariaDBRef{
							ObjectReference: v1alpha1.ObjectReference{
								Name: "mariadb-webhook",
							},
							WaitForIt: true,
						},
						BackoffLimit:  10,
						RestartPolicy: corev1.RestartPolicyOnFailure,
						CronJobTemplate: v1alpha1.CronJobTemplate{
							SuccessfulJobsHistoryLimit: ptr.To[int32](5),
							FailedJobsHistoryLimit:     ptr.To[int32](5),
						},
					},
				},
				false,
			),
		)
	})

	Context("When updating a Backup", Ordered, func() {
		key := types.NamespacedName{
			Name:      "backup-update",
			Namespace: testNamespace,
		}
		BeforeAll(func() {
			backup := v1alpha1.Backup{
				ObjectMeta: metav1.ObjectMeta{
					Name:      key.Name,
					Namespace: key.Namespace,
				},
				Spec: v1alpha1.BackupSpec{
					JobContainerTemplate: v1alpha1.JobContainerTemplate{
						Resources: &v1alpha1.ResourceRequirements{
							Requests: corev1.ResourceList{
								"cpu": resource.MustParse("100m"),
							},
						},
					},
					MaxRetention: metav1.Duration{Duration: 12 * time.Hour},
					Compression:  v1alpha1.CompressNone,
					Storage: v1alpha1.BackupStorage{
						S3: &v1alpha1.S3{
							Bucket:   "test",
							Endpoint: "test",
						},
					},
					StagingStorage: &v1alpha1.StagingStorage{
						PersistentVolumeClaim: &v1alpha1.PersistentVolumeClaimSpec{
							AccessModes: []corev1.PersistentVolumeAccessMode{
								corev1.ReadWriteOnce,
							},
							Resources: corev1.VolumeResourceRequirements{
								Requests: corev1.ResourceList{
									"storage": resource.MustParse("300Mi"),
								},
							},
						},
					},
					MariaDBRef: v1alpha1.MariaDBRef{
						ObjectReference: v1alpha1.ObjectReference{
							Name: "mariadb-webhook",
						},
						WaitForIt: true,
					},
					BackoffLimit:  10,
					RestartPolicy: corev1.RestartPolicyOnFailure,
				},
			}
			Expect(k8sClient.Create(testCtx, &backup)).To(Succeed())
		})

		DescribeTable(
			"Should validate",
			func(patchFn func(backup *v1alpha1.Backup), wantErr bool) {
				var backup v1alpha1.Backup
				Expect(k8sClient.Get(testCtx, key, &backup)).To(Succeed())

				patch := client.MergeFrom(backup.DeepCopy())
				patchFn(&backup)

				err := k8sClient.Patch(testCtx, &backup, patch)
				if wantErr {
					Expect(err).To(HaveOccurred())
				} else {
					Expect(err).ToNot(HaveOccurred())
				}
			},
			Entry(
				"Updating BackoffLimit",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.BackoffLimit = 20
				},
				false,
			),
			Entry(
				"Updating Schedule",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.Schedule = &v1alpha1.Schedule{
						Cron: "*/1 * * * *",
					}
				},
				false,
			),
			Entry(
				"Updating SuccessfulJobsHistoryLimit",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.SuccessfulJobsHistoryLimit = ptr.To[int32](5)
				},
				false,
			),
			Entry(
				"Updating with wrong SuccessfulJobsHistoryLimit",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.SuccessfulJobsHistoryLimit = ptr.To[int32](-5)
				},
				true,
			),
			Entry(
				"Updating FailedJobsHistoryLimit",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.FailedJobsHistoryLimit = ptr.To[int32](5)
				},
				false,
			),
			Entry(
				"Updating with wrong FailedJobsHistoryLimit",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.FailedJobsHistoryLimit = ptr.To[int32](-5)
				},
				true,
			),
			Entry(
				"Updating MaxRetention",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.MaxRetention = metav1.Duration{Duration: 24 * time.Hour}
				},
				true,
			),
			Entry(
				"Updating Compression",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.Compression = v1alpha1.CompressBzip2
				},
				false,
			),
			Entry(
				"Updating Storage",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.Storage.S3.Bucket = "another-bucket"
				},
				true,
			),
			Entry(
				"Updating StagingStorage",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.StagingStorage = nil
				},
				true,
			),
			Entry(
				"Updating MariaDBRef",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.MariaDBRef.Name = "another-mariadb"
				},
				true,
			),
			Entry(
				"Updating RestartPolicy",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.RestartPolicy = corev1.RestartPolicyNever
				},
				true,
			),
			Entry(
				"Updating Resources",
				func(bmdb *v1alpha1.Backup) {
					bmdb.Spec.Resources = &v1alpha1.ResourceRequirements{
						Requests: corev1.ResourceList{
							"cpu": resource.MustParse("200m"),
						},
					}
				},
				false,
			),
		)
	})
})
