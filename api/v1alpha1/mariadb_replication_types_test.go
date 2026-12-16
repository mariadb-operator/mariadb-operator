package v1alpha1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("MariaDB replication types", func() {
	Context("When formatting a semi-sync WaitPoint", func() {
		DescribeTable("Should format for MariaDB config files",
			func(waitPoint WaitPoint, expected string) {
				formatted, err := waitPoint.MariaDBFormat()
				Expect(err).ToNot(HaveOccurred())
				Expect(formatted).To(Equal(expected))
			},
			Entry("AfterSync", WaitPointAfterSync, "AFTER_SYNC"),
			Entry("AfterCommit", WaitPointAfterCommit, "AFTER_COMMIT"),
		)

		It("Should fail with an invalid WaitPoint", func() {
			_, err := WaitPoint("AfterFlush").MariaDBFormat()
			Expect(err).To(HaveOccurred())
		})
	})
})
