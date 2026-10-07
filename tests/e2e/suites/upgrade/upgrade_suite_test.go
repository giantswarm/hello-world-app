package upgrade

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/giantswarm/apptest-framework/v5/pkg/state"
	"github.com/giantswarm/apptest-framework/v5/pkg/suite"
	"github.com/giantswarm/clustertest/v5/pkg/logger"

	"e2e/internal/checks"
)

const (
	isUpgrade = true
)

// TestUpgrade installs the latest release of the chart, then upgrades the HelmRelease to the
// version under test.
func TestUpgrade(t *testing.T) {
	suite.New().
		WithIsUpgrade(isUpgrade).
		WithValuesFile("./values.yaml").
		WithHelmRelease(true).
		WithHelmReleaseName(checks.ReleaseName).
		WithHelmTargetNamespace(checks.Namespace).
		AfterClusterReady(func() {

			It("should connect to the workload cluster", func() {
				Expect(checks.WCClient().CheckConnection()).To(Succeed())
			})

		}).
		BeforeUpgrade(func() {

			It("has the deployment of the latest release ready", func() {
				// The framework has already waited for the HelmRelease at the latest release.
				checks.DeploymentReady(checks.WCClient(), "")
			})

			It("answers through its service before the upgrade", func() {
				checks.SiteAnswers(checks.WCClient(), "hello-world-probe-before")
			})

		}).
		Tests(func() {

			It("has the deployment of the version under test ready", func() {
				checks.DeploymentReady(checks.WCClient(), state.GetApplication().Version)
			})

			It("answers through its service after the upgrade", func() {
				checks.SiteAnswers(checks.WCClient(), "hello-world-probe-after")
			})

		}).
		AfterSuite(func() {

			logger.Log("Cleaning up after tests have completed")

		}).
		Run(t, "Upgrade Test")
}
