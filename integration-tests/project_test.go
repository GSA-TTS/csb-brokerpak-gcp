package integration_test

import (
	testframework "github.com/cloudfoundry/cloud-service-broker/v2/brokerpaktestframework"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Project vending configuration", func() {
	BeforeEach(func() {
		Expect(mockTerraform.SetTFState([]testframework.TFStateValue{})).To(Succeed())
	})
	AfterEach(func() {
		Expect(mockTerraform.Reset()).To(Succeed())
	})
	It("passes operator configuration and the disabled gate to HCL", func() {
		_, err := broker.Provision("csb-google-project", "governed-sandbox", map[string]any{"project_id": "sandbox-project"})
		Expect(err).NotTo(HaveOccurred())
		Expect(mockTerraform.FirstTerraformInvocationVars()).To(SatisfyAll(
			HaveKeyWithValue("project_id", "sandbox-project"),
			HaveKeyWithValue("parent", "none"),
			HaveKeyWithValue("billing_account", "billingAccounts/ABCDEF-123456-ABCDEF"),
			HaveKeyWithValue("live_enabled", "false"),
			HaveKeyWithValue("owner", "team:test"),
		))
	})
})
