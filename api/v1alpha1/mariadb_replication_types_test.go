package v1alpha1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/utils/ptr"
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

	Context("When comparing replica errors", func() {
		DescribeTable("Should compare IO and SQL thread error codes",
			func(current, other *ReplicaStatusVars, expected bool) {
				Expect(current.EqualErrors(other)).To(Equal(expected))
			},
			Entry("Both nil", (*ReplicaStatusVars)(nil), (*ReplicaStatusVars)(nil), true),
			Entry("One nil", &ReplicaStatusVars{}, (*ReplicaStatusVars)(nil), false),
			Entry("No errors",
				&ReplicaStatusVars{},
				&ReplicaStatusVars{},
				true,
			),
			Entry("Same IO and SQL errors",
				&ReplicaStatusVars{LastIOErrno: ptr.To(2003), LastSQLErrno: ptr.To(1062)},
				&ReplicaStatusVars{LastIOErrno: ptr.To(2003), LastSQLErrno: ptr.To(1062)},
				true,
			),
			Entry("IO error changed",
				&ReplicaStatusVars{LastIOErrno: ptr.To(2003)},
				&ReplicaStatusVars{LastIOErrno: ptr.To(1236)},
				false,
			),
			Entry("SQL error appeared",
				&ReplicaStatusVars{},
				&ReplicaStatusVars{LastSQLErrno: ptr.To(1062)},
				false,
			),
			Entry("SQL error changed",
				&ReplicaStatusVars{LastSQLErrno: ptr.To(1062)},
				&ReplicaStatusVars{LastSQLErrno: ptr.To(1032)},
				false,
			),
		)
	})
})
