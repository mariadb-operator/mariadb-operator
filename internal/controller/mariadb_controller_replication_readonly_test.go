package controller

import (
	"fmt"
	"time"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	stsobj "github.com/mariadb-operator/mariadb-operator/v26/pkg/statefulset"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
)

var _ = Describe("MariaDB replication read_only startup", Ordered, func() {
	var (
		key = types.NamespacedName{Name: "mariadb-repl", Namespace: testNamespace}
		mdb *mariadbv1alpha1.MariaDB
	)

	const (
		primaryIdx      = 0
		replicaIdx      = 1
		suspendSettle   = 5 * time.Second
		readOnlyHold    = 5 * time.Second
		markerDB        = "readonlydb"
		afterRestartTbl = "after_primary_restart"
	)

	updateMariaDB := func(mutate func(mdb *mariadbv1alpha1.MariaDB)) {
		Eventually(func(g Gomega) bool {
			g.Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
			mutate(mdb)
			g.Expect(k8sClient.Update(testCtx, mdb)).To(Succeed())
			return true
		}, testTimeout, testInterval).Should(BeTrue())
	}

	deleteAndWaitRecreated := func(podIndex int) {
		podKey := types.NamespacedName{
			Name:      stsobj.PodName(mdb.ObjectMeta, podIndex),
			Namespace: mdb.Namespace,
		}
		var oldPod corev1.Pod
		Expect(k8sClient.Get(testCtx, podKey, &oldPod)).To(Succeed())
		oldUID := oldPod.UID

		Expect(k8sClient.Delete(testCtx, &oldPod)).To(Succeed())
		Eventually(func() bool {
			var pod corev1.Pod
			if err := k8sClient.Get(testCtx, podKey, &pod); err != nil {
				return false
			}
			return pod.UID != oldUID
		}, testHighTimeout, testInterval).Should(BeTrue())
	}

	BeforeAll(func() {
		mdb = buildTestMariaDBWithRepl(key)
		mdb.Spec.Replicas = 2
		mdb.Spec.Replication.Primary.AutoFailover = ptr.To(false)
		applyMariadbTestConfig(mdb)
		Expect(k8sClient.Create(testCtx, mdb)).To(Succeed())
		DeferCleanup(func() {
			deleteMariadb(key, true)
		})
		Eventually(func() bool {
			return k8sClient.Get(testCtx, key, mdb) == nil && mdb.IsReady()
		}, testHighTimeout, testInterval).Should(BeTrue())
	})

	It("starts a restarted replica read-only before reconciliation", func() {
		By("Expecting initial primary writable and replica read-only")
		Eventually(func() bool {
			ro, err := readOnlyInPodByIndex(mdb, primaryIdx)
			return err == nil && !ro
		}, testTimeout, testInterval).Should(BeTrue())
		Eventually(func() bool {
			ro, err := readOnlyInPodByIndex(mdb, replicaIdx)
			return err == nil && ro
		}, testTimeout, testInterval).Should(BeTrue())

		By("Suspending reconciliation so the operator cannot reconfigure the restarted replica")
		updateMariaDB(func(mdb *mariadbv1alpha1.MariaDB) {
			mdb.Spec.Suspend = true
		})
		DeferCleanup(func() {
			updateMariaDB(func(mdb *mariadbv1alpha1.MariaDB) {
				mdb.Spec.Suspend = false
			})
		})
		time.Sleep(suspendSettle)

		By("Deleting the replica Pod and waiting for it to be recreated")
		deleteAndWaitRecreated(replicaIdx)

		By("Expecting the restarted replica to serve SQL with read_only=ON immediately")
		Eventually(func(g Gomega) bool {
			ro, err := readOnlyInPodByIndex(mdb, replicaIdx)
			g.Expect(err).ToNot(HaveOccurred())
			return ro
		}, testHighTimeout, testInterval).Should(BeTrue())
		Consistently(func(g Gomega) bool {
			ro, err := readOnlyInPodByIndex(mdb, replicaIdx)
			g.Expect(err).ToNot(HaveOccurred())
			return ro
		}, readOnlyHold, testInterval).Should(BeTrue())

		By("Resuming reconciliation and expecting cluster readiness")
		updateMariaDB(func(mdb *mariadbv1alpha1.MariaDB) {
			mdb.Spec.Suspend = false
		})
		Eventually(func() bool {
			return k8sClient.Get(testCtx, key, mdb) == nil && mdb.IsReady()
		}, testHighTimeout, testInterval).Should(BeTrue())
	})

	It("restores writable state on a restarted primary", func() {
		By("Deleting the primary Pod with autoFailover disabled")
		deleteAndWaitRecreated(primaryIdx)

		By("Expecting the operator to clear read_only on the restarted primary")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, mdb); err != nil {
				return false
			}
			if !mdb.IsReady() || ptr.Deref(mdb.Status.CurrentPrimaryPodIndex, -1) != primaryIdx {
				return false
			}
			primaryRO, err := readOnlyInPodByIndex(mdb, primaryIdx)
			if err != nil || primaryRO {
				return false
			}
			replicaRO, err := readOnlyInPodByIndex(mdb, replicaIdx)
			return err == nil && replicaRO
		}, testHighTimeout, testInterval).Should(BeTrue())

		By("Writing on the restarted primary and expecting replication to the replica")
		executeSqlInPodByIndex(mdb, primaryIdx, fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s;", markerDB))
		executeSqlInPodByIndex(mdb, primaryIdx,
			fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s.%s (id INT PRIMARY KEY);", markerDB, afterRestartTbl))
		Eventually(func() bool {
			exists, err := tableExistsInPodByIndex(mdb, replicaIdx, markerDB, afterRestartTbl)
			return err == nil && exists
		}, testTimeout, testInterval).Should(BeTrue())
	})
})
