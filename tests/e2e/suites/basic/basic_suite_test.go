package basic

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
	isUpgrade = false
)

func TestBasic(t *testing.T) {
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

			It("should not have run the before upgrade", func() {
				Fail("Shouldn't perform pre-upgrade tests if not an upgrade test suite")
			})

		}).
		Tests(func() {

			It("has the deployment ready", func() {
				checks.DeploymentReady(checks.WCClient(), state.GetApplication().Version)
			})

			It("answers through its service from inside the cluster", func() {
				checks.SiteAnswers(checks.WCClient(), "hello-world-probe")
			})

		}).
		AfterSuite(func() {

			logger.Log("Cleaning up after tests have completed")

		}).
		Run(t, "Basic Test")
}
