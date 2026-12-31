package controller

import (
	"fmt"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/metadata"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/refresolver"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/sql"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

var _ = Describe("User", Label("basic"), func() {
	BeforeEach(func() {
		By("Waiting for MariaDB to be ready")
		expectMariadbReady(testCtx, k8sClient, testMdbkey)
	})

	It("should reconcile", func() {
		userKey := types.NamespacedName{
			Name:      "user-test",
			Namespace: testNamespace,
		}
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userKey.Name,
				Namespace: userKey.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				Require:              testTLSRequirements,
				MaxUserConnections:   20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		})

		By("Expecting User to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, userKey, &user); err != nil {
				return false
			}
			return user.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting User to eventually have finalizer")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, userKey, &user); err != nil {
				return false
			}
			return controllerutil.ContainsFinalizer(&user, userFinalizerName)
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)
	})

	It("should issue a client certificate and authenticate with it", func() {
		userKey := types.NamespacedName{
			Name:      "user-client-cert",
			Namespace: testNamespace,
		}
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userKey.Name,
				Namespace: userKey.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicyDelete),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				MaxUserConnections: 20,
				ClientCertificate: &mariadbv1alpha1.UserClientCertificate{
					Enabled: true,
				},
				Require: &mariadbv1alpha1.TLSRequirements{
					Subject: ptr.To(fmt.Sprintf("/CN=%s-client", userKey.Name)),
				},
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(testCtx, &user))).To(Succeed())
		})

		By("Expecting User to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, userKey, &user); err != nil {
				return false
			}
			return user.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting a client certificate Secret to be issued for the User")
		Eventually(func(g Gomega) {
			var certSecret corev1.Secret
			g.Expect(k8sClient.Get(testCtx, user.TLSClientCertSecretKey(), &certSecret)).To(Succeed())
			g.Expect(certSecret.Type).To(Equal(corev1.SecretTypeTLS))
			g.Expect(certSecret.Data).To(HaveKey("tls.crt"))
			g.Expect(certSecret.Data).To(HaveKey("tls.key"))
		}, testTimeout, testInterval).Should(Succeed())

		By("Expecting to authenticate as the User with the issued client certificate and no password")
		connKey := types.NamespacedName{
			Name:      "conn-user-client-cert",
			Namespace: testNamespace,
		}
		conn := mariadbv1alpha1.Connection{
			ObjectMeta: metav1.ObjectMeta{
				Name:      connKey.Name,
				Namespace: connKey.Namespace,
			},
			Spec: mariadbv1alpha1.ConnectionSpec{
				ConnectionTemplate: mariadbv1alpha1.ConnectionTemplate{
					SecretName: ptr.To(connKey.Name),
				},
				MariaDBRef: &mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				Username: user.UsernameOrDefault(),
				TLSClientCertSecretRef: &mariadbv1alpha1.LocalObjectReference{
					Name: user.TLSClientCertSecretKey().Name,
				},
			},
		}
		Expect(k8sClient.Create(testCtx, &conn)).To(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(testCtx, &conn))).To(Succeed())
		})

		By("Expecting Connection to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, connKey, &conn); err != nil {
				return false
			}
			return conn.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())
	})

	It("should update password", func() {
		key := types.NamespacedName{
			Name:      "user-password-update",
			Namespace: testNamespace,
		}
		secretKey := "password"

		By("Creating Secret")
		secret := corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
				Labels: map[string]string{
					metadata.WatchLabel: "",
				},
			},
			StringData: map[string]string{
				secretKey: "MariaDB11!",
			},
		}
		Expect(k8sClient.Create(testCtx, &secret)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &secret)).To(Succeed())
		})

		By("Creating User")
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				Require:              testTLSRequirements,
				MaxUserConnections:   20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		})

		By("Expecting User to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, &user); err != nil {
				return false
			}
			return user.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)

		By("Updating password Secret")
		Eventually(func(g Gomega) bool {
			g.Expect(k8sClient.Get(testCtx, key, &secret)).To(Succeed())
			secret.Data[secretKey] = []byte("MariaDB12!")
			g.Expect(k8sClient.Update(testCtx, &secret)).To(Succeed())
			return true
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)
	})

	It("should update password hash", func() {
		key := types.NamespacedName{
			Name:      "user-password-hash-update",
			Namespace: testNamespace,
		}
		secretKeyPassword := "password"
		secretKeyHash := "passwordHash"

		By("Creating Secret")
		secret := corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
				Labels: map[string]string{
					metadata.WatchLabel: "",
				},
			},
			StringData: map[string]string{
				secretKeyPassword: "MariaDB11!",
				secretKeyHash:     "*57685B4F0FF9D049082E296E2C39354B7A98774E",
			},
		}
		Expect(k8sClient.Create(testCtx, &secret)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &secret)).To(Succeed())
		})

		By("Creating User")
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				Require:              testTLSRequirements,
				MaxUserConnections:   20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		})

		By("Expecting User to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, &user); err != nil {
				return false
			}
			return user.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)

		By("Updating password Secret")
		Eventually(func(g Gomega) bool {
			g.Expect(k8sClient.Get(testCtx, key, &secret)).To(Succeed())
			secret.Data[secretKeyPassword] = []byte("MariaDB12!")
			secret.Data[secretKeyHash] = []byte("*2951D147E3B9212E57872D4D958C44F4AE9CF0B0")
			g.Expect(k8sClient.Update(testCtx, &secret)).To(Succeed())
			return true
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)
	})

	It("should update password plugin", func() {
		key := types.NamespacedName{
			Name:      "user-password-plugin-update",
			Namespace: testNamespace,
		}
		secretKeyPassword := "password"
		secretKeyPluginName := "pluginName"
		secretKeyPluginArg := "pluginArg"

		By("Creating Secret")
		secret := corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
				Labels: map[string]string{
					metadata.WatchLabel: "",
				},
			},
			StringData: map[string]string{
				secretKeyPassword:   "MariaDB11!",
				secretKeyPluginName: "mysql_native_password",
				secretKeyPluginArg:  "*57685B4F0FF9D049082E296E2C39354B7A98774E",
			},
		}
		Expect(k8sClient.Create(testCtx, &secret)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &secret)).To(Succeed())
		})

		By("Creating User")
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				PasswordPlugin: mariadbv1alpha1.PasswordPlugin{
					PluginNameSecretKeyRef: &mariadbv1alpha1.SecretKeySelector{
						LocalObjectReference: mariadbv1alpha1.LocalObjectReference{
							Name: key.Name,
						},
						Key: secretKeyPluginName,
					},
					PluginArgSecretKeyRef: &mariadbv1alpha1.SecretKeySelector{
						LocalObjectReference: mariadbv1alpha1.LocalObjectReference{
							Name: key.Name,
						},
						Key: secretKeyPluginArg,
					},
				},
				Require:            testTLSRequirements,
				MaxUserConnections: 20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		})

		By("Expecting User to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, &user); err != nil {
				return false
			}
			return user.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)

		By("Updating password Secret")
		Eventually(func(g Gomega) bool {
			g.Expect(k8sClient.Get(testCtx, key, &secret)).To(Succeed())
			secret.Data[secretKeyPassword] = []byte("MariaDB12!")
			secret.Data[secretKeyPluginArg] = []byte("*2951D147E3B9212E57872D4D958C44F4AE9CF0B0")
			g.Expect(k8sClient.Update(testCtx, &secret)).To(Succeed())
			return true
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)
	})

	It("should clean up", Label("flaky"), FlakeAttempts(3), func() {
		By("Creating User")
		userKey := types.NamespacedName{
			Name:      "test-clean-up-user",
			Namespace: testNamespace,
		}
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userKey.Name,
				Namespace: userKey.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicyDelete),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				Require:              testTLSRequirements,
				MaxUserConnections:   20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&user)).To(Succeed())
		})

		By("Creating Database")
		databaseKey := types.NamespacedName{
			Name:      "test-clean-up-database",
			Namespace: testNamespace,
		}
		database := mariadbv1alpha1.Database{
			ObjectMeta: metav1.ObjectMeta{
				Name:      databaseKey.Name,
				Namespace: databaseKey.Namespace,
			},
			Spec: mariadbv1alpha1.DatabaseSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicyDelete),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
			},
		}
		Expect(k8sClient.Create(testCtx, &database)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&database)).To(Succeed())
		})

		By("Creating Grant")
		grantKey := types.NamespacedName{
			Name:      "test-clean-up-grant",
			Namespace: testNamespace,
		}
		grant := mariadbv1alpha1.Grant{
			ObjectMeta: metav1.ObjectMeta{
				Name:      grantKey.Name,
				Namespace: grantKey.Namespace,
			},
			Spec: mariadbv1alpha1.GrantSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicyDelete),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				Privileges: []string{
					"ALL PRIVILEGES",
				},
				Database: databaseKey.Name,
				Table:    "*",
				Username: userKey.Name,
				Host:     ptr.To("%"),
			},
		}
		Expect(k8sClient.Create(testCtx, &grant)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&grant)).To(Succeed())
		})

		By("Expecting credentials to be valid")
		testConnection(userKey.Name, testPasswordSecretRef, testTLSClientCertRef, databaseKey.Name, true)

		By("Deleting Grant")
		Expect(k8sClient.Delete(testCtx, &grant)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &grant)

		By("Deleting Database")
		Expect(k8sClient.Delete(testCtx, &database)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &database)

		By("Deleting User")
		Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &user)

		By("Expecting credentials to be invalid")
		testConnection(userKey.Name, testPasswordSecretRef, testTLSClientCertRef, databaseKey.Name, false)
	})

	It("should skip clean up", func() {
		By("Creating User")
		userKey := types.NamespacedName{
			Name:      "test-skip-clean-up-user",
			Namespace: testNamespace,
		}
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userKey.Name,
				Namespace: userKey.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicySkip),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				Require:              testTLSRequirements,
				MaxUserConnections:   20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&user)).To(Succeed())
		})

		By("Creating Database")
		databaseKey := types.NamespacedName{
			Name:      "test-skip-clean-up-database",
			Namespace: testNamespace,
		}
		database := mariadbv1alpha1.Database{
			ObjectMeta: metav1.ObjectMeta{
				Name:      databaseKey.Name,
				Namespace: databaseKey.Namespace,
			},
			Spec: mariadbv1alpha1.DatabaseSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicySkip),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
			},
		}
		Expect(k8sClient.Create(testCtx, &database)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&database)).To(Succeed())
		})

		By("Creating Grant")
		grantKey := types.NamespacedName{
			Name:      "test-skip-clean-up-grant",
			Namespace: testNamespace,
		}
		grant := mariadbv1alpha1.Grant{
			ObjectMeta: metav1.ObjectMeta{
				Name:      grantKey.Name,
				Namespace: grantKey.Namespace,
			},
			Spec: mariadbv1alpha1.GrantSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicySkip),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				Privileges: []string{
					"ALL PRIVILEGES",
				},
				Database: databaseKey.Name,
				Table:    "*",
				Username: userKey.Name,
				Host:     ptr.To("%"),
			},
		}
		Expect(k8sClient.Create(testCtx, &grant)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&grant)).To(Succeed())
		})

		By("Expecting credentials to be valid")
		testConnection(userKey.Name, testPasswordSecretRef, testTLSClientCertRef, databaseKey.Name, true)

		By("Deleting Grant")
		Expect(k8sClient.Delete(testCtx, &grant)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &grant)

		By("Deleting Database")
		Expect(k8sClient.Delete(testCtx, &database)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &database)

		By("Deleting User")
		Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &user)

		By("Expecting credentials to be valid")
		testConnection(userKey.Name, testPasswordSecretRef, testTLSClientCertRef, databaseKey.Name, true)
	})
})

var _ = Describe("User SQL state", Label("basic"), func() {
	var sqlClient *sql.Client

	BeforeEach(func() {
		By("Waiting for MariaDB to be ready")
		expectMariadbReady(testCtx, k8sClient, testMdbkey)

		var mdb mariadbv1alpha1.MariaDB
		Expect(k8sClient.Get(testCtx, testMdbkey, &mdb)).To(Succeed())
		var err error
		sqlClient, err = sql.NewClientWithMariaDB(testCtx, &mdb, refresolver.New(k8sClient))
		Expect(err).ToNot(HaveOccurred())
		DeferCleanup(func() {
			sqlClient.Close()
		})
	})

	DescribeTable("should not drop User when its existence cannot be determined", func(name, invalidView, wantMessage string) {
		userKey := types.NamespacedName{
			Name:      name,
			Namespace: testNamespace,
		}
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userKey.Name,
				Namespace: userKey.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testMdbkey.Name,
					},
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				MaxUserConnections:   20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		})

		By("Expecting User to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, userKey, &user); err != nil {
				return false
			}
			return user.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		accountName := user.AccountName()
		username := user.UsernameOrDefault()
		hostname := user.HostnameOrDefault()

		By("Granting a privilege not managed by a Grant")
		// DROP USER removes all the privileges of the account, this one is used to detect whether the User has been dropped.
		Expect(sqlClient.Exec(testCtx, "GRANT SELECT ON mysql.global_priv TO "+accountName)).To(Succeed())

		By("Replacing the mysql.user view with an invalid one")
		var viewName, createView, charset, collation string
		Expect(sqlClient.QueryRow(testCtx, "SHOW CREATE VIEW mysql.user").Scan(&viewName, &createView, &charset, &collation)).To(Succeed())
		Expect(createView).To(HavePrefix("CREATE "))
		restoreView := func() {
			Expect(sqlClient.Exec(testCtx, "CREATE OR REPLACE "+createView[len("CREATE "):])).To(Succeed())
		}
		DeferCleanup(restoreView)
		Expect(sqlClient.Exec(testCtx, invalidView)).To(Succeed())

		By("Updating User to trigger a reconciliation")
		Expect(k8sClient.Get(testCtx, userKey, &user)).To(Succeed())
		user.Spec.MaxUserConnections = 21
		Expect(k8sClient.Update(testCtx, &user)).To(Succeed())

		By("Expecting User not to be ready eventually")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(testCtx, userKey, &user)).To(Succeed())
			g.Expect(user.IsReady()).To(BeFalse())
			ready := meta.FindStatusCondition(user.Status.Conditions, mariadbv1alpha1.ConditionTypeReady)
			g.Expect(ready).ToNot(BeNil())
			g.Expect(ready.Message).To(ContainSubstring(wantMessage))
		}, testTimeout, testInterval).Should(Succeed())

		By("Restoring the mysql.user view")
		restoreView()

		By("Expecting User to be reconciled")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(testCtx, userKey, &user)).To(Succeed())
			g.Expect(user.IsReady()).To(BeTrue())
			var maxUserConnections string
			g.Expect(sqlClient.QueryRow(
				testCtx,
				"SELECT JSON_VALUE(Priv, '$.max_user_connections') FROM mysql.global_priv WHERE User=? AND Host=?",
				username,
				hostname,
			).Scan(&maxUserConnections)).To(Succeed())
			g.Expect(maxUserConnections).To(Equal("21"))
		}, testTimeout, testInterval).Should(Succeed())

		By("Expecting User not to have been dropped")
		var count int
		Expect(sqlClient.QueryRow(
			testCtx,
			"SELECT COUNT(*) FROM mysql.tables_priv WHERE User=? AND Host=? AND Db='mysql' AND Table_name='global_priv'",
			username,
			hostname,
		).Scan(&count)).To(Succeed())
		Expect(count).To(Equal(1))
	},
		Entry(
			"when the definer of the mysql.user view does not exist",
			"user-missing-definer-test",
			"CREATE OR REPLACE DEFINER='missing'@'localhost' VIEW mysql.user AS SELECT Host, User FROM mysql.global_priv",
			"error checking if User exists",
		),
		Entry(
			"when the mysql.user view is a mariadb-dump placeholder",
			"user-placeholder-view-test",
			"CREATE OR REPLACE VIEW mysql.user AS SELECT NULL AS Host, NULL AS User",
			"mysql.user view is invalid",
		),
	)
})

var _ = Describe("User on a external MariaDB", func() {
	BeforeEach(func() {
		By("Waiting for External MariaDB to be ready")
		expectExternalMariadbReady(testCtx, k8sClient, testEMdbkey)
	})

	It("should reconcile", func() {
		userKey := types.NamespacedName{
			Name:      "user-test",
			Namespace: testNamespace,
		}
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userKey.Name,
				Namespace: userKey.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testEMdbkey.Name,
					},
					Kind:      mariadbv1alpha1.ExternalMariaDBKind,
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				// Require:              testTLSRequirements,
				MaxUserConnections: 20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		})

		By("Expecting User to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, userKey, &user); err != nil {
				return false
			}
			return user.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting User to eventually have finalizer")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, userKey, &user); err != nil {
				return false
			}
			return controllerutil.ContainsFinalizer(&user, userFinalizerName)
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testExternalConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)
	})

	It("should update password", func() {
		key := types.NamespacedName{
			Name:      "user-password-update",
			Namespace: testNamespace,
		}
		secretKey := "password"

		By("Creating Secret")
		secret := corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
				Labels: map[string]string{
					metadata.WatchLabel: "",
				},
			},
			StringData: map[string]string{
				secretKey: "MariaDB11!",
			},
		}
		Expect(k8sClient.Create(testCtx, &secret)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &secret)).To(Succeed())
		})

		By("Creating User")
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testEMdbkey.Name,
					},
					Kind:      mariadbv1alpha1.ExternalMariaDBKind,
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				// Require:              testTLSRequirements,
				MaxUserConnections: 20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		})

		By("Expecting User to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, &user); err != nil {
				return false
			}
			return user.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testExternalConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)

		By("Updating password Secret")
		Eventually(func(g Gomega) bool {
			g.Expect(k8sClient.Get(testCtx, key, &secret)).To(Succeed())
			secret.Data[secretKey] = []byte("MariaDB12!")
			g.Expect(k8sClient.Update(testCtx, &secret)).To(Succeed())
			return true
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testExternalConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)
	})

	It("should update password hash", func() {
		key := types.NamespacedName{
			Name:      "user-password-hash-update",
			Namespace: testNamespace,
		}
		secretKeyPassword := "password"
		secretKeyHash := "passwordHash"

		By("Creating Secret")
		secret := corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
				Labels: map[string]string{
					metadata.WatchLabel: "",
				},
			},
			StringData: map[string]string{
				secretKeyPassword: "MariaDB11!",
				secretKeyHash:     "*57685B4F0FF9D049082E296E2C39354B7A98774E",
			},
		}
		Expect(k8sClient.Create(testCtx, &secret)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &secret)).To(Succeed())
		})

		By("Creating User")
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testEMdbkey.Name,
					},
					Kind:      mariadbv1alpha1.ExternalMariaDBKind,
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				// Require:              testTLSRequirements,
				MaxUserConnections: 20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		})

		By("Expecting User to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, &user); err != nil {
				return false
			}
			return user.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testExternalConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)

		By("Updating password Secret")
		Eventually(func(g Gomega) bool {
			g.Expect(k8sClient.Get(testCtx, key, &secret)).To(Succeed())
			secret.Data[secretKeyPassword] = []byte("MariaDB12!")
			secret.Data[secretKeyHash] = []byte("*2951D147E3B9212E57872D4D958C44F4AE9CF0B0")
			g.Expect(k8sClient.Update(testCtx, &secret)).To(Succeed())
			return true
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting credentials to be valid")
		testExternalConnection(user.Name, testPasswordSecretRef, testTLSClientCertRef, testDatabase, true)
	})

	It("should clean up", Label("flaky"), FlakeAttempts(3), func() {
		By("Creating User")
		userKey := types.NamespacedName{
			Name:      "test-clean-up-user",
			Namespace: testNamespace,
		}
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userKey.Name,
				Namespace: userKey.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicyDelete),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testEMdbkey.Name,
					},
					Kind:      mariadbv1alpha1.ExternalMariaDBKind,
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				Require:              testTLSRequirements,
				MaxUserConnections:   20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&user)).To(Succeed())
		})

		By("Creating Database")
		databaseKey := types.NamespacedName{
			Name:      "test-clean-up-database",
			Namespace: testNamespace,
		}
		database := mariadbv1alpha1.Database{
			ObjectMeta: metav1.ObjectMeta{
				Name:      databaseKey.Name,
				Namespace: databaseKey.Namespace,
			},
			Spec: mariadbv1alpha1.DatabaseSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicyDelete),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testEMdbkey.Name,
					},
					Kind:      mariadbv1alpha1.ExternalMariaDBKind,
					WaitForIt: true,
				},
			},
		}
		Expect(k8sClient.Create(testCtx, &database)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&database)).To(Succeed())
		})

		By("Creating Grant")
		grantKey := types.NamespacedName{
			Name:      "test-clean-up-grant",
			Namespace: testNamespace,
		}
		grant := mariadbv1alpha1.Grant{
			ObjectMeta: metav1.ObjectMeta{
				Name:      grantKey.Name,
				Namespace: grantKey.Namespace,
			},
			Spec: mariadbv1alpha1.GrantSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicyDelete),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testEMdbkey.Name,
					},
					Kind:      mariadbv1alpha1.ExternalMariaDBKind,
					WaitForIt: true,
				},
				Privileges: []string{
					"ALL PRIVILEGES",
				},
				Database: databaseKey.Name,
				Table:    "*",
				Username: userKey.Name,
				Host:     ptr.To("%"),
			},
		}
		Expect(k8sClient.Create(testCtx, &grant)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&grant)).To(Succeed())
		})

		By("Expecting credentials to be valid")
		testExternalConnection(userKey.Name, testPasswordSecretRef, testTLSClientCertRef, databaseKey.Name, true)

		By("Deleting Grant")
		Expect(k8sClient.Delete(testCtx, &grant)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &grant)

		By("Deleting Database")
		Expect(k8sClient.Delete(testCtx, &database)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &database)

		By("Deleting User")
		Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &user)

		By("Expecting credentials to be invalid")
		testConnection(userKey.Name, testPasswordSecretRef, testTLSClientCertRef, databaseKey.Name, false)
	})

	It("should skip clean up", func() {
		By("Creating User")
		userKey := types.NamespacedName{
			Name:      "test-skip-clean-up-user",
			Namespace: testNamespace,
		}
		user := mariadbv1alpha1.User{
			ObjectMeta: metav1.ObjectMeta{
				Name:      userKey.Name,
				Namespace: userKey.Namespace,
			},
			Spec: mariadbv1alpha1.UserSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicySkip),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testEMdbkey.Name,
					},
					Kind:      mariadbv1alpha1.ExternalMariaDBKind,
					WaitForIt: true,
				},
				PasswordSecretKeyRef: &testPasswordSecretRef,
				// Require:              testTLSRequirements,
				MaxUserConnections: 20,
			},
		}
		Expect(k8sClient.Create(testCtx, &user)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&user)).To(Succeed())
		})

		By("Creating Database")
		databaseKey := types.NamespacedName{
			Name:      "test-skip-clean-up-database",
			Namespace: testNamespace,
		}
		database := mariadbv1alpha1.Database{
			ObjectMeta: metav1.ObjectMeta{
				Name:      databaseKey.Name,
				Namespace: databaseKey.Namespace,
			},
			Spec: mariadbv1alpha1.DatabaseSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicySkip),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testEMdbkey.Name,
					},
					Kind:      mariadbv1alpha1.ExternalMariaDBKind,
					WaitForIt: true,
				},
			},
		}
		Expect(k8sClient.Create(testCtx, &database)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&database)).To(Succeed())
		})

		By("Creating Grant")
		grantKey := types.NamespacedName{
			Name:      "test-skip-clean-up-grant",
			Namespace: testNamespace,
		}
		grant := mariadbv1alpha1.Grant{
			ObjectMeta: metav1.ObjectMeta{
				Name:      grantKey.Name,
				Namespace: grantKey.Namespace,
			},
			Spec: mariadbv1alpha1.GrantSpec{
				SQLTemplate: mariadbv1alpha1.SQLTemplate{
					CleanupPolicy: ptr.To(mariadbv1alpha1.CleanupPolicySkip),
				},
				MariaDBRef: mariadbv1alpha1.MariaDBRef{
					ObjectReference: mariadbv1alpha1.ObjectReference{
						Name: testEMdbkey.Name,
					},
					Kind:      mariadbv1alpha1.ExternalMariaDBKind,
					WaitForIt: true,
				},
				Privileges: []string{
					"ALL PRIVILEGES",
				},
				Database: databaseKey.Name,
				Table:    "*",
				Username: userKey.Name,
				Host:     ptr.To("%"),
			},
		}
		Expect(k8sClient.Create(testCtx, &grant)).To(Succeed())
		DeferCleanup(func() {
			Expect(removeFinalizerAndDelete(&grant)).To(Succeed())
		})

		By("Expecting credentials to be valid")
		testExternalConnection(userKey.Name, testPasswordSecretRef, testTLSClientCertRef, databaseKey.Name, true)

		By("Deleting Grant")
		Expect(k8sClient.Delete(testCtx, &grant)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &grant)

		By("Deleting Database")
		Expect(k8sClient.Delete(testCtx, &database)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &database)

		By("Deleting User")
		Expect(k8sClient.Delete(testCtx, &user)).To(Succeed())
		expectToNotExist(testCtx, k8sClient, &user)

		By("Expecting credentials to be valid")
		testConnection(userKey.Name, testPasswordSecretRef, testTLSClientCertRef, databaseKey.Name, true)
	})
})
