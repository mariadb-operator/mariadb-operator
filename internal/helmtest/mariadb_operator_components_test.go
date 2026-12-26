package test

import (
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/k8s"
	. "github.com/onsi/gomega"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

// operatorComponent describes one of the workloads rendered by the mariadb-operator chart.
// All of them share most of the values schema, only the values prefix and templates differ.
type operatorComponent struct {
	name string
	// valuesPrefix is the prefix of the component values, e.g. "webhook.".
	valuesPrefix string
	// nameSuffix is appended to the chart fullname to name the component resources.
	nameSuffix            string
	deploymentTemplate    string
	serviceAccountTplPath string
	serviceMonitorTpl     string
	// serviceMonitorValues is the prefix of the ServiceMonitor values, e.g. "metrics.serviceMonitor.".
	serviceMonitorValues string
	containerName        string
	// metricsServiceName is the name of the Service backing the ServiceMonitor.
	metricsServiceName string
}

var operatorComponents = []operatorComponent{
	{
		name:                  "operator",
		valuesPrefix:          "",
		nameSuffix:            "",
		deploymentTemplate:    "templates/operator/deployment.yaml",
		serviceAccountTplPath: "templates/operator/serviceaccount.yaml",
		serviceMonitorTpl:     "templates/operator/metrics-servicemonitor.yaml",
		serviceMonitorValues:  "metrics.serviceMonitor.",
		containerName:         "controller",
		metricsServiceName:    "mariadb-operator-metrics",
	},
	{
		name:                  "webhook",
		valuesPrefix:          "webhook.",
		nameSuffix:            "-webhook",
		deploymentTemplate:    "templates/webhook/deployment.yaml",
		serviceAccountTplPath: "templates/webhook/serviceaccount.yaml",
		serviceMonitorTpl:     "templates/webhook/servicemonitor.yaml",
		serviceMonitorValues:  "webhook.serviceMonitor.",
		containerName:         "webhook",
		metricsServiceName:    "mariadb-operator-webhook-metrics",
	},
	{
		name:                  "cert-controller",
		valuesPrefix:          "certController.",
		nameSuffix:            "-cert-controller",
		deploymentTemplate:    "templates/cert-controller/deployment.yaml",
		serviceAccountTplPath: "templates/cert-controller/serviceaccount.yaml",
		serviceMonitorTpl:     "templates/cert-controller/servicemonitor.yaml",
		serviceMonitorValues:  "certController.serviceMonitor.",
		containerName:         "cert-controller",
		metricsServiceName:    "mariadb-operator-cert-controller-metrics",
	},
}

func operatorOptions(setValues, setJSONValues map[string]string) *helm.Options {
	return &helm.Options{
		SetValues:     setValues,
		SetJSONValues: setJSONValues,
		KubectlOptions: &k8s.KubectlOptions{
			Namespace: operatorTestNamespace,
		},
	}
}

func renderOperatorTemplate(t *testing.T, opts *helm.Options, template string) string {
	t.Helper()
	return helm.RenderTemplateContext(t, t.Context(), opts, operatorHelmChartPath, operatorHelmReleaseName, []string{template})
}

func renderOperatorDeployment(t *testing.T, opts *helm.Options, template string) appsv1.Deployment {
	t.Helper()
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(t, renderOperatorTemplate(t, opts, template), &deployment)
	return deployment
}

// splitYAMLDocuments splits a multi-document helm output into its non-empty documents.
func splitYAMLDocuments(data string) []string {
	var docs []string
	for _, doc := range strings.Split(data, "\n---") {
		hasContent := false
		for _, line := range strings.Split(doc, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
				hasContent = true
				break
			}
		}
		if hasContent {
			docs = append(docs, doc)
		}
	}
	return docs
}

func assertOperatorTemplateNotRendered(t *testing.T, opts *helm.Options, template string) {
	t.Helper()
	_, err := helm.RenderTemplateContextE(t, t.Context(), opts, operatorHelmChartPath, operatorHelmReleaseName, []string{template})
	Expect(err).To(HaveOccurred(), "template %s should not be rendered", template)
}

func TestOperatorHelmPodSettings(t *testing.T) {
	for _, comp := range operatorComponents {
		t.Run(comp.name, func(t *testing.T) {
			RegisterTestingT(t)
			p := comp.valuesPrefix

			opts := operatorOptions(
				map[string]string{
					p + "priorityClassName":                      "high-priority",
					p + "podAnnotations.example\\.com/annotated": "enabled",
					p + "extraArgs[0]":                           "--extra-arg=foo",
					p + "extraArgs[1]":                           "--another-arg",
				},
				map[string]string{
					p + "imagePullSecrets":          `[{"name":"registry-creds"}]`,
					p + "nodeSelector":              `{"disktype":"ssd"}`,
					p + "tolerations":               `[{"key":"dedicated","operator":"Equal","value":"operator","effect":"NoSchedule"}]`,
					p + "topologySpreadConstraints": `[{"maxSkew":1,"topologyKey":"topology.kubernetes.io/zone","whenUnsatisfiable":"DoNotSchedule","labelSelector":{"matchLabels":{"app":"test"}}}]`,
					p + "affinity":                  `{"nodeAffinity":{"requiredDuringSchedulingIgnoredDuringExecution":{"nodeSelectorTerms":[{"matchExpressions":[{"key":"node","operator":"In","values":["a"]}]}]}}}`,
					p + "podSecurityContext":        `{"runAsNonRoot":true,"fsGroup":1000}`,
					p + "securityContext":           `{"allowPrivilegeEscalation":false,"readOnlyRootFilesystem":true}`,
					p + "resources":                 `{"requests":{"cpu":"100m","memory":"128Mi"},"limits":{"memory":"256Mi"}}`,
					p + "extraVolumes":              `[{"name":"extra-volume","emptyDir":{}}]`,
					p + "extraVolumeMounts":         `[{"name":"extra-volume","mountPath":"/extra"}]`,
				},
			)
			deployment := renderOperatorDeployment(t, opts, comp.deploymentTemplate)
			podSpec := deployment.Spec.Template.Spec

			Expect(deployment.Spec.Template.Annotations).To(HaveKeyWithValue("example.com/annotated", "enabled"))
			Expect(podSpec.ImagePullSecrets).To(ConsistOf(corev1.LocalObjectReference{Name: "registry-creds"}))
			Expect(podSpec.NodeSelector).To(Equal(map[string]string{"disktype": "ssd"}))
			Expect(podSpec.Tolerations).To(ConsistOf(corev1.Toleration{
				Key:      "dedicated",
				Operator: corev1.TolerationOpEqual,
				Value:    "operator",
				Effect:   corev1.TaintEffectNoSchedule,
			}))
			Expect(podSpec.TopologySpreadConstraints).To(HaveLen(1))
			Expect(podSpec.TopologySpreadConstraints[0].TopologyKey).To(Equal("topology.kubernetes.io/zone"))
			Expect(podSpec.TopologySpreadConstraints[0].WhenUnsatisfiable).To(Equal(corev1.DoNotSchedule))
			Expect(podSpec.PriorityClassName).To(Equal("high-priority"))
			Expect(podSpec.Affinity).ToNot(BeNil())
			Expect(podSpec.Affinity.NodeAffinity).ToNot(BeNil())
			Expect(podSpec.SecurityContext).ToNot(BeNil())
			Expect(podSpec.SecurityContext.RunAsNonRoot).To(HaveValue(BeTrue()))
			Expect(podSpec.SecurityContext.FSGroup).To(HaveValue(BeEquivalentTo(1000)))

			Expect(podSpec.Volumes).To(ContainElement(HaveField("Name", "extra-volume")))

			container := podSpec.Containers[0]
			Expect(container.Name).To(Equal(comp.containerName))
			Expect(container.Args).To(ContainElements("--extra-arg=foo", "--another-arg"))
			Expect(container.SecurityContext).ToNot(BeNil())
			Expect(container.SecurityContext.AllowPrivilegeEscalation).To(HaveValue(BeFalse()))
			Expect(container.SecurityContext.ReadOnlyRootFilesystem).To(HaveValue(BeTrue()))
			Expect(container.Resources.Requests.Cpu().Cmp(resource.MustParse("100m"))).To(Equal(0))
			Expect(container.Resources.Requests.Memory().Cmp(resource.MustParse("128Mi"))).To(Equal(0))
			Expect(container.Resources.Limits.Memory().Cmp(resource.MustParse("256Mi"))).To(Equal(0))
			Expect(container.VolumeMounts).To(ContainElement(corev1.VolumeMount{
				Name:      "extra-volume",
				MountPath: "/extra",
			}))
		})
	}
}

func TestOperatorHelmPodSettingsDefaults(t *testing.T) {
	for _, comp := range operatorComponents {
		t.Run(comp.name, func(t *testing.T) {
			RegisterTestingT(t)

			deployment := renderOperatorDeployment(t, operatorOptions(nil, nil), comp.deploymentTemplate)
			podSpec := deployment.Spec.Template.Spec

			Expect(podSpec.ImagePullSecrets).To(BeEmpty())
			Expect(podSpec.NodeSelector).To(BeEmpty())
			Expect(podSpec.Tolerations).To(BeEmpty())
			Expect(podSpec.TopologySpreadConstraints).To(BeEmpty())
			Expect(podSpec.PriorityClassName).To(BeEmpty())
			Expect(podSpec.Affinity).To(BeNil())
			Expect(podSpec.SecurityContext).To(BeNil())
			Expect(deployment.Spec.Replicas).To(BeNil())
			Expect(podSpec.Containers).To(HaveLen(1))
			Expect(podSpec.Containers[0].SecurityContext).To(BeNil())
			Expect(podSpec.Containers[0].Resources.Requests).To(BeEmpty())
			Expect(podSpec.Containers[0].Resources.Limits).To(BeEmpty())
		})
	}
}

func TestOperatorHelmServiceAccount(t *testing.T) {
	for _, comp := range operatorComponents {
		t.Run(comp.name, func(t *testing.T) {
			RegisterTestingT(t)
			p := comp.valuesPrefix

			// The Deployment must reference the ServiceAccount that the chart creates.
			var sa corev1.ServiceAccount
			helm.UnmarshalK8SYaml(t, renderOperatorTemplate(t, operatorOptions(nil, nil), comp.serviceAccountTplPath), &sa)
			deployment := renderOperatorDeployment(t, operatorOptions(nil, nil), comp.deploymentTemplate)
			Expect(deployment.Spec.Template.Spec.ServiceAccountName).To(Equal(sa.Name))
			Expect(sa.Annotations).To(BeEmpty())
			Expect(sa.Labels).ToNot(HaveKey("custom-label"))

			opts := operatorOptions(
				map[string]string{
					p + "serviceAccount.name":                        "custom-sa",
					p + "serviceAccount.automount":                   "false",
					p + "serviceAccount.annotations.example\\.com/a": "b",
					p + "serviceAccount.extraLabels.custom-label":    "custom-value",
				},
				nil,
			)
			sa = corev1.ServiceAccount{}
			helm.UnmarshalK8SYaml(t, renderOperatorTemplate(t, opts, comp.serviceAccountTplPath), &sa)
			// The cert-controller template appends a "-cert-controller" suffix to the resolved name.
			if comp.name == "cert-controller" {
				Expect(sa.Name).To(Equal("custom-sa-cert-controller"))
			} else {
				Expect(sa.Name).To(Equal("custom-sa"))
			}
			Expect(sa.Annotations).To(HaveKeyWithValue("example.com/a", "b"))
			Expect(sa.Labels).To(HaveKeyWithValue("custom-label", "custom-value"))

			deployment = renderOperatorDeployment(t, opts, comp.deploymentTemplate)
			Expect(deployment.Spec.Template.Spec.ServiceAccountName).To(Equal(sa.Name))
			Expect(deployment.Spec.Template.Spec.AutomountServiceAccountToken).To(HaveValue(BeFalse()))
		})
	}
}

func TestOperatorHelmServiceAccountDisabled(t *testing.T) {
	RegisterTestingT(t)

	opts := operatorOptions(map[string]string{"serviceAccount.enabled": "false"}, nil)
	assertOperatorTemplateNotRendered(t, opts, "templates/operator/serviceaccount.yaml")
	deployment := renderOperatorDeployment(t, opts, "templates/operator/deployment.yaml")
	Expect(deployment.Spec.Template.Spec.ServiceAccountName).To(Equal("default"))

	opts = operatorOptions(map[string]string{
		"serviceAccount.enabled": "false",
		"serviceAccount.name":    "existing-sa",
	}, nil)
	assertOperatorTemplateNotRendered(t, opts, "templates/operator/serviceaccount.yaml")
	deployment = renderOperatorDeployment(t, opts, "templates/operator/deployment.yaml")
	Expect(deployment.Spec.Template.Spec.ServiceAccountName).To(Equal("existing-sa"))
}

func TestOperatorHelmNameOverrides(t *testing.T) {
	// fullnameOverride takes precedence over the release name.
	opts := operatorOptions(map[string]string{"fullnameOverride": "custom"}, nil)
	for _, comp := range operatorComponents {
		RegisterTestingT(t)
		deployment := renderOperatorDeployment(t, opts, comp.deploymentTemplate)
		Expect(deployment.Name).To(Equal("custom" + comp.nameSuffix))
	}

	// nameOverride changes the selector labels and, unless the release name contains it, the fullname.
	RegisterTestingT(t)
	opts = operatorOptions(map[string]string{"nameOverride": "foo"}, nil)
	for _, comp := range operatorComponents {
		deployment := renderOperatorDeployment(t, opts, comp.deploymentTemplate)
		Expect(deployment.Name).To(Equal("mariadb-operator-foo" + comp.nameSuffix))
		Expect(deployment.Spec.Selector.MatchLabels).To(HaveKeyWithValue("app.kubernetes.io/name", "foo"+comp.nameSuffix))
		Expect(deployment.Spec.Selector.MatchLabels).To(HaveKeyWithValue("app.kubernetes.io/instance", operatorHelmReleaseName))
	}

	// A nameOverride contained in the release name does not duplicate it in the fullname.
	opts = operatorOptions(map[string]string{"nameOverride": "operator"}, nil)
	for _, comp := range operatorComponents {
		deployment := renderOperatorDeployment(t, opts, comp.deploymentTemplate)
		Expect(deployment.Name).To(Equal("mariadb-operator" + comp.nameSuffix))
	}

	// fullnameOverride is truncated to 63 characters and trailing dashes are trimmed.
	long := strings.Repeat("a", 62) + "-b"
	opts = operatorOptions(map[string]string{"fullnameOverride": long}, nil)
	deployment := renderOperatorDeployment(t, opts, "templates/operator/deployment.yaml")
	Expect(deployment.Name).To(Equal(strings.Repeat("a", 62)))
}

func TestOperatorHelmLogLevelAndClusterName(t *testing.T) {
	opts := operatorOptions(map[string]string{
		"logLevel":    "DEBUG",
		"clusterName": "example.local",
	}, nil)

	for _, comp := range operatorComponents {
		t.Run(comp.name, func(t *testing.T) {
			RegisterTestingT(t)
			deployment := renderOperatorDeployment(t, opts, comp.deploymentTemplate)
			container := deployment.Spec.Template.Spec.Containers[0]
			Expect(container.Args).To(ContainElement("--log-level=DEBUG"))
			// The webhook does not need the cluster name.
			if comp.name != "webhook" {
				Expect(container.Env).To(ContainElement(corev1.EnvVar{Name: "CLUSTER_NAME", Value: "example.local"}))
			}
		})
	}
}

func TestOperatorHelmExtraArgsAndEnv(t *testing.T) {
	RegisterTestingT(t)

	opts := operatorOptions(nil, map[string]string{
		"extraEnv": `[{"name":"FOO","value":"bar"}]`,
	})
	deployment := renderOperatorDeployment(t, opts, "templates/operator/deployment.yaml")
	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Env).To(ContainElement(corev1.EnvVar{Name: "FOO", Value: "bar"}))
	// Defaults must be kept when extra env is provided.
	Expect(container.Env).To(ContainElement(corev1.EnvVar{Name: "CLUSTER_NAME", Value: "cluster.local"}))
}

func TestOperatorHelmWebhookNetwork(t *testing.T) {
	RegisterTestingT(t)

	deployment := renderOperatorDeployment(t, operatorOptions(nil, nil), "templates/webhook/deployment.yaml")
	Expect(deployment.Spec.Template.Spec.HostNetwork).To(BeFalse())
	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Args).To(ContainElement("--port=9443"))
	Expect(container.Ports).To(ContainElement(corev1.ContainerPort{Name: "https", ContainerPort: 9443, Protocol: corev1.ProtocolTCP}))

	opts := operatorOptions(map[string]string{
		"webhook.hostNetwork": "true",
		"webhook.port":        "10250",
	}, nil)
	deployment = renderOperatorDeployment(t, opts, "templates/webhook/deployment.yaml")
	Expect(deployment.Spec.Template.Spec.HostNetwork).To(BeTrue())
	container = deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Args).To(ContainElement("--port=10250"))
	Expect(container.Ports).To(ContainElement(corev1.ContainerPort{Name: "https", ContainerPort: 10250, Protocol: corev1.ProtocolTCP}))

	var service corev1.Service
	helm.UnmarshalK8SYaml(t, renderOperatorTemplate(t, opts, "templates/webhook/service.yaml"), &service)
	Expect(service.Spec.Ports).To(HaveLen(1))
	Expect(service.Spec.Ports[0].Port).To(BeEquivalentTo(443))
	Expect(service.Spec.Ports[0].TargetPort.IntValue()).To(Equal(10250))
}

func TestOperatorHelmWebhookCertPaths(t *testing.T) {
	RegisterTestingT(t)

	// cert-controller issued certificates.
	deployment := renderOperatorDeployment(t, operatorOptions(nil, nil), "templates/webhook/deployment.yaml")
	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Args).To(ContainElements(
		"--ca-cert-path=/tmp/k8s-webhook-server/certificate-authority/tls.crt",
		"--cert-dir=/tmp/k8s-webhook-server/serving-certs",
		"--dns-name=mariadb-operator-webhook.test.svc",
	))
	Expect(deployment.Spec.Template.Spec.Volumes).To(ContainElements(
		HaveField("Name", "ca"),
		HaveField("Name", "cert"),
	))

	// cert-manager issued certificates.
	opts := operatorOptions(map[string]string{
		"webhook.cert.certManager.enabled": "true",
		"webhook.cert.path":                "/certs",
	}, nil)
	deployment = renderOperatorDeployment(t, opts, "templates/webhook/deployment.yaml")
	container = deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Args).To(ContainElements(
		"--ca-cert-path=/certs/ca.crt",
		"--cert-dir=/certs",
	))
	Expect(deployment.Spec.Template.Spec.Volumes).To(ConsistOf(HaveField("Name", "cert")))

	// Custom CA path and key.
	opts = operatorOptions(map[string]string{
		"webhook.cert.ca.path": "/ca",
		"webhook.cert.ca.key":  "ca-bundle.crt",
	}, nil)
	deployment = renderOperatorDeployment(t, opts, "templates/webhook/deployment.yaml")
	container = deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Args).To(ContainElement("--ca-cert-path=/ca/ca-bundle.crt"))
}

func TestOperatorHelmCertControllerArgs(t *testing.T) {
	RegisterTestingT(t)

	deployment := renderOperatorDeployment(t, operatorOptions(nil, nil), "templates/cert-controller/deployment.yaml")
	container := deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Args).To(ContainElements(
		"cert-controller",
		"--ca-secret-name=mariadb-operator-webhook-ca",
		"--ca-secret-namespace=test",
		"--ca-lifetime=26280h",
		"--cert-secret-name=mariadb-operator-webhook-cert",
		"--cert-secret-namespace=test",
		"--cert-lifetime=2160h",
		"--renew-before-percentage=33",
		"--service-name=mariadb-operator-webhook",
		"--service-namespace=test",
		"--requeue-duration=5m",
	))
	Expect(container.Args).ToNot(ContainElement("--leader-elect"))

	opts := operatorOptions(map[string]string{
		"certController.caLifetime":            "100h",
		"certController.certLifetime":          "50h",
		"certController.renewBeforePercentage": "10",
		"certController.requeueDuration":       "1m",
		"certController.ha.enabled":            "true",
		"certController.ha.replicas":           "2",
	}, nil)
	deployment = renderOperatorDeployment(t, opts, "templates/cert-controller/deployment.yaml")
	container = deployment.Spec.Template.Spec.Containers[0]
	Expect(container.Args).To(ContainElements(
		"--ca-lifetime=100h",
		"--cert-lifetime=50h",
		"--renew-before-percentage=10",
		"--requeue-duration=1m",
		"--leader-elect",
	))
	Expect(deployment.Spec.Replicas).To(HaveValue(BeEquivalentTo(2)))
}

func TestOperatorHelmHAReplicas(t *testing.T) {
	for _, comp := range operatorComponents {
		t.Run(comp.name, func(t *testing.T) {
			RegisterTestingT(t)
			p := comp.valuesPrefix

			opts := operatorOptions(map[string]string{p + "ha.enabled": "true"}, nil)
			deployment := renderOperatorDeployment(t, opts, comp.deploymentTemplate)
			Expect(deployment.Spec.Replicas).To(HaveValue(BeEquivalentTo(3)))

			opts = operatorOptions(map[string]string{
				p + "ha.enabled":  "true",
				p + "ha.replicas": "5",
			}, nil)
			deployment = renderOperatorDeployment(t, opts, comp.deploymentTemplate)
			Expect(deployment.Spec.Replicas).To(HaveValue(BeEquivalentTo(5)))
		})
	}
}

func TestOperatorHelmRBACDisabled(t *testing.T) {
	RegisterTestingT(t)

	opts := operatorOptions(map[string]string{"rbac.enabled": "false"}, nil)
	for _, tpl := range []string{
		"templates/operator/rbac.yaml",
		"templates/operator/rbac-user.yaml",
		"templates/cert-controller/rbac.yaml",
	} {
		assertOperatorTemplateNotRendered(t, opts, tpl)
	}
	// Non-RBAC resources are still rendered.
	testOperatorHelmTemplates(t, t.Context(), opts, []string{
		"templates/operator/deployment.yaml",
		"templates/operator/serviceaccount.yaml",
	}, nil)

	opts = operatorOptions(map[string]string{
		"rbac.enabled":         "false",
		"currentNamespaceOnly": "true",
	}, nil)
	assertOperatorTemplateNotRendered(t, opts, "templates/operator/rbac-namespace.yaml")
}

func TestOperatorHelmRBACAggregation(t *testing.T) {
	RegisterTestingT(t)

	renderClusterRoles := func(opts *helm.Options) map[string]rbacv1.ClusterRole {
		roles := map[string]rbacv1.ClusterRole{}
		for _, doc := range splitYAMLDocuments(renderOperatorTemplate(t, opts, "templates/operator/rbac-user.yaml")) {
			var role rbacv1.ClusterRole
			helm.UnmarshalK8SYaml(t, doc, &role)
			roles[role.Name] = role
		}
		return roles
	}

	roles := renderClusterRoles(operatorOptions(nil, nil))
	Expect(roles).To(HaveLen(2))
	view := roles["mariadb-operator-view"]
	Expect(view.Labels).To(HaveKeyWithValue("rbac.authorization.k8s.io/aggregate-to-view", "true"))
	Expect(view.Rules).To(ConsistOf(rbacv1.PolicyRule{
		APIGroups: []string{"k8s.mariadb.com"},
		Resources: []string{"*"},
		Verbs:     []string{"get", "list", "watch"},
	}))
	edit := roles["mariadb-operator-edit"]
	Expect(edit.Labels).To(HaveKeyWithValue("rbac.authorization.k8s.io/aggregate-to-edit", "true"))
	Expect(edit.Rules).To(ConsistOf(rbacv1.PolicyRule{
		APIGroups: []string{"k8s.mariadb.com"},
		Resources: []string{"*"},
		Verbs:     []string{"create", "update", "patch", "delete"},
	}))

	roles = renderClusterRoles(operatorOptions(map[string]string{"rbac.aggregation.enabled": "false"}, nil))
	Expect(roles).To(HaveLen(2))
	view = roles["mariadb-operator-view"]
	edit = roles["mariadb-operator-edit"]
	Expect(view.Labels).ToNot(HaveKey("rbac.authorization.k8s.io/aggregate-to-view"))
	Expect(edit.Labels).ToNot(HaveKey("rbac.authorization.k8s.io/aggregate-to-edit"))
	// The roles themselves are still created.
	Expect(view.Rules).To(HaveLen(1))
	Expect(edit.Rules).To(HaveLen(1))
}

func TestOperatorHelmServiceMonitor(t *testing.T) {
	for _, comp := range operatorComponents {
		t.Run(comp.name, func(t *testing.T) {
			RegisterTestingT(t)
			smValues := comp.serviceMonitorValues

			opts := operatorOptions(
				map[string]string{
					"metrics.enabled":                     "true",
					smValues + "additionalLabels.release": "kube-prometheus-stack",
					smValues + "interval":                 "15s",
					smValues + "scrapeTimeout":            "10s",
				},
				map[string]string{
					smValues + "metricRelabelings": `[{"action":"drop","sourceLabels":["__name__"],"regex":"go_.*"}]`,
					smValues + "relabelings":       `[{"action":"replace","sourceLabels":["__meta_kubernetes_pod_node_name"],"targetLabel":"node"}]`,
				},
			)

			docs := splitYAMLDocuments(renderOperatorTemplate(t, opts, comp.serviceMonitorTpl))
			Expect(docs).To(HaveLen(2))

			var service corev1.Service
			helm.UnmarshalK8SYaml(t, docs[0], &service)
			Expect(service.Name).To(Equal(comp.metricsServiceName))
			Expect(service.Spec.Ports).To(HaveLen(1))
			Expect(service.Spec.Ports[0].Name).To(Equal("metrics"))
			Expect(service.Spec.Ports[0].Port).To(BeEquivalentTo(8080))

			var sm monitoringv1.ServiceMonitor
			helm.UnmarshalK8SYaml(t, docs[1], &sm)
			Expect(sm.Name).To(Equal("mariadb-operator" + comp.nameSuffix))
			Expect(sm.Labels).To(HaveKeyWithValue("release", "kube-prometheus-stack"))
			Expect(sm.Spec.Selector.MatchLabels).To(Equal(service.Spec.Selector))
			Expect(sm.Spec.NamespaceSelector.MatchNames).To(ConsistOf(operatorTestNamespace))
			Expect(sm.Spec.Endpoints).To(HaveLen(1))
			endpoint := sm.Spec.Endpoints[0]
			Expect(endpoint.Port).To(Equal("metrics"))
			Expect(string(endpoint.Interval)).To(Equal("15s"))
			Expect(string(endpoint.ScrapeTimeout)).To(Equal("10s"))
			Expect(endpoint.MetricRelabelConfigs).To(HaveLen(1))
			Expect(endpoint.MetricRelabelConfigs[0].Action).To(Equal("drop"))
			Expect(endpoint.MetricRelabelConfigs[0].Regex).To(Equal("go_.*"))
			Expect(endpoint.RelabelConfigs).To(HaveLen(1))
			Expect(endpoint.RelabelConfigs[0].Action).To(Equal("replace"))
			Expect(endpoint.RelabelConfigs[0].TargetLabel).To(Equal("node"))
		})
	}
}

func TestOperatorHelmServiceMonitorDefaults(t *testing.T) {
	for _, comp := range operatorComponents {
		t.Run(comp.name, func(t *testing.T) {
			RegisterTestingT(t)

			docs := splitYAMLDocuments(renderOperatorTemplate(t, operatorOptions(map[string]string{"metrics.enabled": "true"}, nil), comp.serviceMonitorTpl))
			Expect(docs).To(HaveLen(2))
			var sm monitoringv1.ServiceMonitor
			helm.UnmarshalK8SYaml(t, docs[1], &sm)
			Expect(sm.Spec.Endpoints).To(HaveLen(1))
			Expect(string(sm.Spec.Endpoints[0].Interval)).To(Equal("30s"))
			Expect(string(sm.Spec.Endpoints[0].ScrapeTimeout)).To(Equal("25s"))
			Expect(sm.Spec.Endpoints[0].MetricRelabelConfigs).To(BeEmpty())
			Expect(sm.Spec.Endpoints[0].RelabelConfigs).To(BeEmpty())
		})
	}
}

func TestOperatorHelmServiceMonitorDisabled(t *testing.T) {
	for _, comp := range operatorComponents {
		t.Run(comp.name, func(t *testing.T) {
			RegisterTestingT(t)

			// Metrics are disabled by default.
			assertOperatorTemplateNotRendered(t, operatorOptions(nil, nil), comp.serviceMonitorTpl)

			opts := operatorOptions(map[string]string{
				"metrics.enabled":                     "true",
				comp.serviceMonitorValues + "enabled": "false",
			}, nil)
			assertOperatorTemplateNotRendered(t, opts, comp.serviceMonitorTpl)

			// Disabling the ServiceMonitor of a component does not affect the others.
			for _, other := range operatorComponents {
				if other.name == comp.name {
					continue
				}
				_, err := helm.RenderTemplateContextE(t, t.Context(), opts, operatorHelmChartPath, operatorHelmReleaseName, []string{other.serviceMonitorTpl})
				Expect(err).ToNot(HaveOccurred())
			}
		})
	}
}

func TestOperatorHelmCRDs(t *testing.T) {
	RegisterTestingT(t)

	// CRDs are not installed by default.
	crdsTpl := "charts/mariadb-operator-crds/templates/crds.yaml"
	assertOperatorTemplateNotRendered(t, operatorOptions(nil, nil), crdsTpl)

	rendered := renderOperatorTemplate(t, operatorOptions(map[string]string{"crds.enabled": "true"}, nil), crdsTpl)
	Expect(rendered).To(ContainSubstring("kind: CustomResourceDefinition"))
	Expect(rendered).To(ContainSubstring("name: mariadbs.k8s.mariadb.com"))
}
