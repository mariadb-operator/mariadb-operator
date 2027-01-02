package test

import (
	"context"
	"strings"
	"testing"

	. "github.com/onsi/gomega"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/k8s"
	admissionregv1 "k8s.io/api/admissionregistration/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	rbacv1 "k8s.io/api/rbac/v1"
)

var (
	operatorHelmReleaseName = "mariadb-operator"
	operatorHelmChartPath   = "../../deploy/charts/mariadb-operator"
	operatorTestNamespace   = "test"
)

func TestOperatorHelmExtraEnvFrom(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		// see https://helm.sh/docs/intro/using_helm/#the-format-and-limitations-of---set
		SetValues: map[string]string{
			"extraEnvFrom[0].configMapRef.name": `env-extra-configmap`,
			"extraEnvFrom[1].secretRef.name":    `env-extra-secret`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Name).To(Equal("controller"))

	configMapEnvFrom := corev1.EnvFromSource{
		ConfigMapRef: &corev1.ConfigMapEnvSource{
			LocalObjectReference: corev1.LocalObjectReference{
				Name: "env-extra-configmap",
			},
		},
	}
	Expect(container.EnvFrom).To(ContainElement(configMapEnvFrom))

	secretEnvFrom := corev1.EnvFromSource{
		SecretRef: &corev1.SecretEnvSource{
			LocalObjectReference: corev1.LocalObjectReference{
				Name: "env-extra-secret",
			},
		},
	}
	Expect(container.EnvFrom).To(ContainElement(secretEnvFrom))
}

func TestOperatorHelmCurrentNamespaceOnly(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"currentNamespaceOnly": `true`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Name).To(Equal("controller"))

	env := corev1.EnvVar{
		Name:  "WATCH_NAMESPACE",
		Value: operatorTestNamespace,
	}
	Expect(container.Env).To(ContainElement(env))

	expectedTemplates := []string{
		"templates/operator/rbac-namespace.yaml",
	}
	unexpectedTemplates := []string{
		"templates/cert-controller/deployment.yaml",
		"templates/cert-controller/rbac.yaml",
		"templates/cert-controller/serviceaccount.yaml",
		"templates/cert-controller/servicemonitor.yaml",
		"templates/operator/rbac-user.yaml",
		"templates/operator/rbac.yaml",
		"templates/webhook/certificate.yaml",
		"templates/webhook/config.yaml",
		"templates/webhook/deployment.yaml",
		"templates/webhook/service.yaml",
		"templates/webhook/serviceaccount.yaml",
		"templates/webhook/servicemonitor.yaml",
	}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, unexpectedTemplates)
}

func TestOperatorHelmClusterWide(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"webhook.cert.certManager.enabled": `true`,
			"metrics.enabled":                  `true`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Name).To(Equal("controller"))

	env := corev1.EnvVar{
		Name:  "WATCH_NAMESPACE",
		Value: operatorTestNamespace,
	}
	Expect(container.Env).ToNot(ContainElement(env))

	expectedTemplates := []string{
		"templates/operator/rbac-user.yaml",
		"templates/operator/rbac.yaml",
		"templates/webhook/certificate.yaml",
		"templates/webhook/config.yaml",
		"templates/webhook/deployment.yaml",
		"templates/webhook/service.yaml",
		"templates/webhook/serviceaccount.yaml",
	}
	unexpectedTemplates := []string{
		"templates/operator/rbac-namespace.yaml",
	}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, unexpectedTemplates)
}

func TestOperatorHelmCertManager(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"webhook.cert.certManager.enabled": `true`,
		},
	}

	expectedTemplates := []string{
		"templates/webhook/certificate.yaml",
	}
	unexpectedTemplates := []string{
		"templates/cert-controller/deployment.yaml",
		"templates/cert-controller/rbac.yaml",
		"templates/cert-controller/serviceaccount.yaml",
	}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, unexpectedTemplates)
}

func TestOperatorHelmMetrics(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"metrics.enabled": `true`,
		},
	}

	expectedTemplates := []string{
		"templates/cert-controller/servicemonitor.yaml",
		"templates/webhook/servicemonitor.yaml",
	}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, nil)
}

func TestOperatorHelmWebhook(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"webhook.enabled": `true`,
		},
	}
	expectedTemplates := []string{
		"templates/webhook/config.yaml",
		"templates/webhook/deployment.yaml",
		"templates/webhook/service.yaml",
		"templates/webhook/serviceaccount.yaml",
	}
	unexpectedTemplates := []string{}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, unexpectedTemplates)

	opts = &helm.Options{
		SetValues: map[string]string{
			"webhook.enabled": `false`,
		},
	}
	expectedTemplates = []string{}
	unexpectedTemplates = []string{
		"templates/webhook/config.yaml",
		"templates/webhook/deployment.yaml",
		"templates/webhook/service.yaml",
		"templates/webhook/serviceaccount.yaml",
		"templates/webhook/pdb.yaml",
	}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, unexpectedTemplates)
}

func TestOperatorHelmWebhookAnnotations(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"webhook.annotations.a": `b`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	configData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/webhook/config.yaml"})
	var webhookConfig admissionregv1.ValidatingWebhookConfiguration
	helm.UnmarshalK8SYaml(t, configData, &webhookConfig)

	Expect(webhookConfig.Annotations).To(HaveKeyWithValue("k8s.mariadb.com/webhook", ""))
	Expect(webhookConfig.Annotations).To(HaveKeyWithValue("a", "b"))

	opts = &helm.Options{
		SetValues: map[string]string{
			"webhook.cert.certManager.enabled": `true`,
			"webhook.annotations.a":            `b`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	configData = helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/webhook/config.yaml"})
	helm.UnmarshalK8SYaml(t, configData, &webhookConfig)

	Expect(webhookConfig.Annotations).To(HaveKeyWithValue("cert-manager.io/inject-ca-from",
		operatorTestNamespace+"/"+operatorHelmReleaseName+"-webhook-cert"))
	Expect(webhookConfig.Annotations).To(HaveKeyWithValue("a", "b"))
}

func TestOperatorHelmCertController(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"certController.enabled": `true`,
		},
	}
	expectedTemplates := []string{
		"templates/cert-controller/deployment.yaml",
		"templates/cert-controller/rbac.yaml",
		"templates/cert-controller/serviceaccount.yaml",
	}
	unexpectedTemplates := []string{}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, unexpectedTemplates)

	opts = &helm.Options{
		SetValues: map[string]string{
			"certController.enabled": `false`,
		},
	}
	expectedTemplates = []string{}
	unexpectedTemplates = []string{
		"templates/cert-controller/deployment.yaml",
		"templates/cert-controller/rbac.yaml",
		"templates/cert-controller/serviceaccount.yaml",
		"templates/cert-controller/pdb.yaml",
	}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, unexpectedTemplates)
}

func TestOperatorHelmHaEnabled(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"ha.enabled": `true`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Name).To(Equal("controller"))

	replicas := int(*deployment.Spec.Replicas)
	Expect(replicas).To(Equal(3))
	Expect(container.Args).To(ContainElement("--leader-elect"))
}

func TestOperatorHelmPDBEnabled(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"pdb.enabled": `true`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}
	pdbData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/pdb.yaml"})
	var pdb policyv1.PodDisruptionBudget
	helm.UnmarshalK8SYaml(t, pdbData, &pdb)
	maxUnavailable := pdb.Spec.MaxUnavailable.IntValue()
	Expect(maxUnavailable).To(Equal(1))

	opts = &helm.Options{
		SetValues: map[string]string{
			"pdb.enabled":        `true`,
			"pdb.maxUnavailable": "50%",
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}
	pdbData = helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/pdb.yaml"})
	helm.UnmarshalK8SYaml(t, pdbData, &pdb)
	maxUnavailablePercent := pdb.Spec.MaxUnavailable.String()
	Expect(maxUnavailablePercent).To(Equal("50%"))

	expectedTemplates := []string{
		"templates/operator/pdb.yaml",
	}
	unexpectedTemplates := []string{}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, unexpectedTemplates)

	opts = &helm.Options{
		SetValues: map[string]string{
			"pdb.enabled": `false`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}
	expectedTemplates = []string{}
	unexpectedTemplates = []string{
		"templates/operator/pdb.yaml",
	}
	testOperatorHelmTemplates(t, testCtx, opts, expectedTemplates, unexpectedTemplates)
}

func testOperatorHelmTemplates(t *testing.T, testCtx context.Context, opts *helm.Options, expectedTemplates, unexpectedTemplates []string) {
	for _, tpl := range expectedTemplates {
		_, err := helm.RenderTemplateContextE(t, testCtx, opts, operatorHelmChartPath, operatorHelmReleaseName, []string{tpl})
		Expect(err).ToNot(HaveOccurred())
	}

	for _, tpl := range unexpectedTemplates {
		_, err := helm.RenderTemplateContextE(t, testCtx, opts, operatorHelmChartPath, operatorHelmReleaseName, []string{tpl})
		Expect(err).To(HaveOccurred())
	}
}

func TestOperatorHelmImageTagAndDigest(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()

	repository := "ghcr.io/mariadb-operator/mariadb-operator"
	tag := "v1.0.0"
	digest := "sha256:abc123def456"

	opts := &helm.Options{
		SetValues: map[string]string{
			"image.repository": repository,
			"image.tag":        tag,
			"image.digest":     digest,
		},
	}

	renderedData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, renderedData, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Name).To(Equal("controller"))
	Expect(container.Image).To(ContainSubstring(repository + "@" + digest))

	opts = &helm.Options{
		SetValues: map[string]string{
			"image.repository": repository,
			"image.tag":        tag,
		},
	}

	renderedData = helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	helm.UnmarshalK8SYaml(t, renderedData, &deployment)

	container = deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Name).To(Equal("controller"))
	Expect(container.Image).To(ContainSubstring(repository + ":" + tag))
}

func TestOperatorHelmConfigMap(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	repository := "ghcr.io/mariadb-operator/mariadb-operator"
	tag := "v1.0.0"
	opts := &helm.Options{
		SetValues: map[string]string{
			"image.repository":                        repository,
			"image.tag":                               tag,
			"config.galeraLibPath":                    "/path/to/libgalera.so",
			"config.mariadbDefaultVersion":            "11.4",
			"config.mariadbImage.repository":          "mariadb",
			"config.mariadbImage.tag":                 "10.5",
			"config.mariadbImageName":                 "mariadb",
			"config.maxscaleImage.repository":         "maxscale",
			"config.maxscaleImage.tag":                "2.5",
			"config.exporterImage.repository":         "exporter",
			"config.exporterImage.tag":                "1.0",
			"config.exporterMaxscaleImage.repository": "exporter-maxscale",
			"config.exporterMaxscaleImage.tag":        "1.0",
		},
	}
	configMapData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/configmap.yaml"})
	var configMap corev1.ConfigMap
	helm.UnmarshalK8SYaml(t, configMapData, &configMap)
	Expect(configMap.Name).To(Equal("mariadb-operator-env"))
	Expect(configMap.Data["MARIADB_OPERATOR_IMAGE"]).To(Equal(repository + ":" + tag))
	Expect(configMap.Data["MARIADB_GALERA_LIB_PATH"]).To(Equal("/path/to/libgalera.so"))
	Expect(configMap.Data["MARIADB_DEFAULT_VERSION"]).To(Equal("11.4"))
	Expect(configMap.Data["RELATED_IMAGE_MARIADB"]).To(Equal("mariadb:10.5"))
	Expect(configMap.Data["RELATED_IMAGE_MARIADB_NAME"]).To(Equal("mariadb"))
	Expect(configMap.Data["RELATED_IMAGE_MAXSCALE"]).To(Equal("maxscale:2.5"))
	Expect(configMap.Data["RELATED_IMAGE_EXPORTER"]).To(Equal("exporter:1.0"))
	Expect(configMap.Data["RELATED_IMAGE_EXPORTER_MAXSCALE"]).To(Equal("exporter-maxscale:1.0"))
}

func TestOperatorHelmConfigMapDefaultExporterImage(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{}
	configMapData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/configmap.yaml"})
	var configMap corev1.ConfigMap
	helm.UnmarshalK8SYaml(t, configMapData, &configMap)
	Expect(configMap.Data["RELATED_IMAGE_EXPORTER"]).To(Equal("prom/mysqld-exporter:v0.21.0"))
}

func TestOperatorHelmPprof(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"pprof.enabled": `true`,
			"pprof.port":    `6060`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Name).To(Equal("controller"))
	Expect(container.Args).To(ContainElement("--pprof"))
	Expect(container.Args).To(ContainElement("--pprof-addr=:6060"))
	Expect(container.Ports).To(ContainElement(corev1.ContainerPort{
		Name:          "pprof",
		Protocol:      "TCP",
		ContainerPort: 6060,
	}))
}

func TestOperatorHelmRevisionHistoryLimit(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	// Check default revision history limit
	Expect(deployment.Spec.RevisionHistoryLimit).ToNot(BeNil())
	Expect(*deployment.Spec.RevisionHistoryLimit).To(Equal(int32(10)))

	// Test with custom revision history limit
	opts = &helm.Options{
		SetValues: map[string]string{
			"revisionHistoryLimit": "5",
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData = helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	Expect(deployment.Spec.RevisionHistoryLimit).ToNot(BeNil())
	Expect(*deployment.Spec.RevisionHistoryLimit).To(Equal(int32(5)))
}

func TestOperatorHelmStrategy(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"strategy.type":                         "RollingUpdate",
			"strategy.rollingUpdate.maxSurge":       "1",
			"strategy.rollingUpdate.maxUnavailable": "0",
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	Expect(deployment.Spec.Strategy.Type).To(Equal(appsv1.RollingUpdateDeploymentStrategyType))
	Expect(deployment.Spec.Strategy.RollingUpdate).ToNot(BeNil())
	Expect(deployment.Spec.Strategy.RollingUpdate.MaxSurge.String()).To(Equal("1"))
	Expect(deployment.Spec.Strategy.RollingUpdate.MaxUnavailable.String()).To(Equal("0"))
}

func TestOperatorHelmPodLabels(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	selectorLabels := map[string]string{
		"app.kubernetes.io/name":     "mariadb-operator",
		"app.kubernetes.io/instance": operatorHelmReleaseName,
	}

	opts := &helm.Options{
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	// Check default Pod labels
	Expect(deployment.Spec.Template.Labels).To(Equal(selectorLabels))

	// Test with extra Pod labels
	opts = &helm.Options{
		// see https://helm.sh/docs/intro/using_helm/#the-format-and-limitations-of---set
		SetStrValues: map[string]string{
			`podLabels.example\.com/enabled`: "true",
			"podLabels.foo":                  "bar",
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData = helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/operator/deployment.yaml"})
	deployment = appsv1.Deployment{}
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	Expect(deployment.Spec.Template.Labels).To(HaveKeyWithValue("example.com/enabled", "true"))
	Expect(deployment.Spec.Template.Labels).To(HaveKeyWithValue("foo", "bar"))
	for k, v := range selectorLabels {
		Expect(deployment.Spec.Template.Labels).To(HaveKeyWithValue(k, v))
	}
	Expect(deployment.Spec.Selector.MatchLabels).To(Equal(selectorLabels))
	Expect(deployment.Labels).ToNot(HaveKey("example.com/enabled"))
	Expect(deployment.Labels).ToNot(HaveKey("foo"))
}

func TestWebhookHelmRevisionHistoryLimit(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"webhook.enabled": `true`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/webhook/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	// Check default revision history limit
	Expect(deployment.Spec.RevisionHistoryLimit).ToNot(BeNil())
	Expect(*deployment.Spec.RevisionHistoryLimit).To(Equal(int32(10)))

	// Test with custom revision history limit
	opts = &helm.Options{
		SetValues: map[string]string{
			"webhook.enabled":              `true`,
			"webhook.revisionHistoryLimit": "3",
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData = helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/webhook/deployment.yaml"})
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	Expect(deployment.Spec.RevisionHistoryLimit).ToNot(BeNil())
	Expect(*deployment.Spec.RevisionHistoryLimit).To(Equal(int32(3)))
}

func TestWebhookHelmStrategy(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"webhook.enabled":       `true`,
			"webhook.strategy.type": "Recreate",
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/webhook/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	Expect(deployment.Spec.Strategy.Type).To(Equal(appsv1.RecreateDeploymentStrategyType))
}

func TestCertControllerHelmRevisionHistoryLimit(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"certController.enabled": `true`,
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/cert-controller/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	// Check default revision history limit
	Expect(deployment.Spec.RevisionHistoryLimit).ToNot(BeNil())
	Expect(*deployment.Spec.RevisionHistoryLimit).To(Equal(int32(10)))

	// Test with custom revision history limit
	opts = &helm.Options{
		SetValues: map[string]string{
			"certController.enabled":              `true`,
			"certController.revisionHistoryLimit": "7",
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData = helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/cert-controller/deployment.yaml"})
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	Expect(deployment.Spec.RevisionHistoryLimit).ToNot(BeNil())
	Expect(*deployment.Spec.RevisionHistoryLimit).To(Equal(int32(7)))
}

func TestCertControllerHelmStrategy(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()
	opts := &helm.Options{
		SetValues: map[string]string{
			"certController.enabled":                               `true`,
			"certController.strategy.type":                         "RollingUpdate",
			"certController.strategy.rollingUpdate.maxSurge":       "25%",
			"certController.strategy.rollingUpdate.maxUnavailable": "25%",
		},
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}

	deploymentData := helm.RenderTemplateContext(t, testCtx, opts,
		operatorHelmChartPath, operatorHelmReleaseName,
		[]string{"templates/cert-controller/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, deploymentData, &deployment)

	Expect(deployment.Spec.Strategy.Type).To(Equal(appsv1.RollingUpdateDeploymentStrategyType))
	Expect(deployment.Spec.Strategy.RollingUpdate).ToNot(BeNil())
	Expect(deployment.Spec.Strategy.RollingUpdate.MaxSurge.String()).To(Equal("25%"))
	Expect(deployment.Spec.Strategy.RollingUpdate.MaxUnavailable.String()).To(Equal("25%"))
}

func TestCertControllerHelmServiceAccount(t *testing.T) {
	RegisterTestingT(t)
	testCtx := t.Context()

	render := func(opts *helm.Options, template string, out any) {
		data := helm.RenderTemplateContext(t, testCtx, opts,
			operatorHelmChartPath, operatorHelmReleaseName, []string{template})
		helm.UnmarshalK8SYaml(t, data, out)
	}
	rbacSubjects := func(opts *helm.Options) []string {
		data := helm.RenderTemplateContext(t, testCtx, opts,
			operatorHelmChartPath, operatorHelmReleaseName, []string{"templates/cert-controller/rbac.yaml"})
		var names []string
		for _, doc := range strings.Split(data, "\n---") {
			if !strings.Contains(doc, "kind: RoleBinding") && !strings.Contains(doc, "kind: ClusterRoleBinding") {
				continue
			}
			var binding rbacv1.RoleBinding
			helm.UnmarshalK8SYaml(t, doc, &binding)
			for _, subject := range binding.Subjects {
				names = append(names, subject.Name)
			}
		}
		return names
	}
	newOpts := func(values map[string]string) *helm.Options {
		return &helm.Options{
			SetValues: values,
			KubectlOptions: &k8s.KubectlOptions{
				Namespace: operatorTestNamespace,
			},
		}
	}

	// Default name: the ServiceAccount, the Deployment and the bindings must agree.
	opts := newOpts(nil)
	var sa corev1.ServiceAccount
	render(opts, "templates/cert-controller/serviceaccount.yaml", &sa)
	Expect(sa.Name).To(Equal("mariadb-operator-cert-controller"))
	var deployment appsv1.Deployment
	render(opts, "templates/cert-controller/deployment.yaml", &deployment)
	Expect(deployment.Spec.Template.Spec.ServiceAccountName).To(Equal(sa.Name))
	Expect(rbacSubjects(opts)).To(Equal([]string{sa.Name, sa.Name}))

	// Custom name is used as is.
	opts = newOpts(map[string]string{"certController.serviceAccount.name": "custom-cert-controller-sa"})
	sa = corev1.ServiceAccount{}
	render(opts, "templates/cert-controller/serviceaccount.yaml", &sa)
	Expect(sa.Name).To(Equal("custom-cert-controller-sa"))
	deployment = appsv1.Deployment{}
	render(opts, "templates/cert-controller/deployment.yaml", &deployment)
	Expect(deployment.Spec.Template.Spec.ServiceAccountName).To(Equal("custom-cert-controller-sa"))
	Expect(rbacSubjects(opts)).To(Equal([]string{"custom-cert-controller-sa", "custom-cert-controller-sa"}))

	// When disabled, no ServiceAccount is rendered and the provided one is used.
	opts = newOpts(map[string]string{
		"certController.serviceAccount.enabled": `false`,
		"certController.serviceAccount.name":    "existing-sa",
	})
	testOperatorHelmTemplates(t, testCtx, opts, nil, []string{"templates/cert-controller/serviceaccount.yaml"})
	deployment = appsv1.Deployment{}
	render(opts, "templates/cert-controller/deployment.yaml", &deployment)
	Expect(deployment.Spec.Template.Spec.ServiceAccountName).To(Equal("existing-sa"))
	Expect(rbacSubjects(opts)).To(Equal([]string{"existing-sa", "existing-sa"}))

	opts = newOpts(map[string]string{"certController.serviceAccount.enabled": `false`})
	deployment = appsv1.Deployment{}
	render(opts, "templates/cert-controller/deployment.yaml", &deployment)
	Expect(deployment.Spec.Template.Spec.ServiceAccountName).To(Equal("default"))
}
