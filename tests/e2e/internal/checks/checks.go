// Package checks holds the assertions the hello-world suites share.
package checks

import (
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/gomega"

	"github.com/giantswarm/apptest-framework/v5/pkg/state"
	"github.com/giantswarm/clustertest/v5/pkg/client"
	"github.com/giantswarm/clustertest/v5/pkg/logger"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	cr "sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// Namespace is where the chart is installed in the workload cluster.
	Namespace = "hello-world"
	// ReleaseName is the Helm release name, and so the name of the Deployment and Service.
	ReleaseName = "hello-world"

	chartName  = "hello-world"
	probeImage = "gsoci.azurecr.io/giantswarm/alpine:3.22.2"
	// pageTitle is served by the helloworld image at `/`.
	pageTitle = "<title>Hello World</title>"
)

// WCClient returns the client for the workload cluster under test.
func WCClient() *client.Client {
	wcClient, err := state.GetFramework().WC(state.GetCluster().Name)
	Expect(err).NotTo(HaveOccurred())
	return wcClient
}

// DeploymentReady waits until the Deployment has rolled out and all its replicas are ready.
//
// When chartVersion is set, it also waits for the Deployment to carry that chart version, so
// that an upgrade is only considered done once the new revision is the one serving.
func DeploymentReady(wcClient *client.Client, chartVersion string) {
	key := types.NamespacedName{Namespace: Namespace, Name: ReleaseName}

	Eventually(func() error {
		var dp appsv1.Deployment
		if err := wcClient.Get(state.GetContext(), key, &dp); err != nil {
			return err
		}

		if chartVersion != "" {
			want := chartLabel(chartVersion)
			if got := dp.Labels["helm.sh/chart"]; got != want {
				return fmt.Errorf("deployment has chart label %q, want %q", got, want)
			}
		}

		replicas := ptr.Deref(dp.Spec.Replicas, 1)
		s := dp.Status
		if s.ObservedGeneration < dp.Generation {
			return fmt.Errorf("deployment generation %d not observed yet (observed %d)", dp.Generation, s.ObservedGeneration)
		}
		if s.UpdatedReplicas != replicas || s.ReadyReplicas != replicas || s.Replicas != replicas {
			return fmt.Errorf("deployment not rolled out: %d/%d updated, %d/%d ready, %d total", s.UpdatedReplicas, replicas, s.ReadyReplicas, replicas, s.Replicas)
		}

		logger.Log("Deployment %s is ready with %d replicas", key, replicas)
		return nil
	}).
		WithPolling(5 * time.Second).
		WithTimeout(5 * time.Minute).
		ShouldNot(HaveOccurred())
}

// SiteAnswers runs a Job inside the workload cluster that fetches the site through its
// Service, and waits for it to succeed. The test runner can't reach the cluster's Service
// network itself, so the request has to come from a pod.
func SiteAnswers(wcClient *client.Client, jobName string) {
	url := fmt.Sprintf("http://%s.%s.svc.cluster.local/", ReleaseName, Namespace)
	job := probeJob(jobName, url)

	logger.Log("Fetching %s from inside the workload cluster with Job %s/%s", url, Namespace, jobName)
	Expect(wcClient.Create(state.GetContext(), job)).To(Succeed())
	defer func() {
		err := wcClient.Delete(state.GetContext(), job, cr.PropagationPolicy(metav1.DeletePropagationBackground))
		if err != nil && !apierrors.IsNotFound(err) {
			logger.Log("Failed to delete Job %s/%s: %v", Namespace, jobName, err)
		}
	}()

	Eventually(func() error {
		var j batchv1.Job
		if err := wcClient.Get(state.GetContext(), cr.ObjectKeyFromObject(job), &j); err != nil {
			return err
		}
		for _, c := range j.Status.Conditions {
			if c.Status != corev1.ConditionTrue {
				continue
			}
			switch c.Type {
			case batchv1.JobComplete:
				logger.Log("The site answered through Service %s/%s", Namespace, ReleaseName)
				return nil
			case batchv1.JobFailed:
				return StopTrying(fmt.Sprintf("Job %s/%s failed: %s", Namespace, jobName, c.Message))
			}
		}
		return fmt.Errorf("job %s/%s has not finished yet (%d failed attempts)", Namespace, jobName, j.Status.Failed)
	}).
		WithPolling(5 * time.Second).
		WithTimeout(5 * time.Minute).
		ShouldNot(HaveOccurred())
}

func probeJob(name, url string) *batchv1.Job {
	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: Namespace,
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:          ptr.To[int32](5),
			ActiveDeadlineSeconds: ptr.To[int64](240),
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					RestartPolicy:                corev1.RestartPolicyNever,
					AutomountServiceAccountToken: ptr.To(false),
					SecurityContext: &corev1.PodSecurityContext{
						RunAsNonRoot: ptr.To(true),
						RunAsUser:    ptr.To[int64](1000),
						RunAsGroup:   ptr.To[int64](1000),
						SeccompProfile: &corev1.SeccompProfile{
							Type: corev1.SeccompProfileTypeRuntimeDefault,
						},
					},
					Containers: []corev1.Container{
						{
							Name:  "probe",
							Image: probeImage,
							Command: []string{
								"sh", "-c",
								fmt.Sprintf("wget -q -T 10 -O - %s | grep -qF '%s'", url, pageTitle),
							},
							Resources: corev1.ResourceRequirements{
								Requests: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse("10m"),
									corev1.ResourceMemory: resource.MustParse("16Mi"),
								},
								Limits: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse("100m"),
									corev1.ResourceMemory: resource.MustParse("32Mi"),
								},
							},
							SecurityContext: &corev1.SecurityContext{
								AllowPrivilegeEscalation: ptr.To(false),
								ReadOnlyRootFilesystem:   ptr.To(true),
								Capabilities: &corev1.Capabilities{
									Drop: []corev1.Capability{"ALL"},
								},
							},
						},
					},
				},
			},
		},
	}
}

// chartLabel mirrors the chart's `hello-world.chart` helper.
func chartLabel(chartVersion string) string {
	label := strings.ReplaceAll(fmt.Sprintf("%s-%s", chartName, strings.TrimPrefix(chartVersion, "v")), "+", "_")
	if len(label) > 63 {
		label = label[:63]
	}
	return strings.Trim(label, "-._")
}
