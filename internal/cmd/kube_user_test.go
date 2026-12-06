package cmd

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/auth/password"
)

var _ = Describe("cosmoctl user with the Kubernetes API", func() {
	var c client.Client

	BeforeEach(func() {
		c = newFakeCluster()
	})

	verified := func(user, pass string) bool {
		ok, _, err := password.VerifyPassword(context.Background(), c, user, []byte(pass))
		Expect(err).ShouldNot(HaveOccurred())
		return ok
	}

	DescribeTable("gets the users",
		func(args ...string) {
			out, err := runKube(c, "", args...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring(testUser))
			Expect(out).Should(ContainSubstring("ws1"))
		},
		Entry(nil, "user", "get"),
		Entry(nil, "get", "user"),
	)

	DescribeTable("gets the user addons",
		func(args ...string) {
			out, err := runKube(c, "", args...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("addon1"))
			Expect(out).ShouldNot(ContainSubstring("tmpl1"))
		},
		Entry(nil, "user", "get-addons"),
		Entry(nil, "get", "useraddon"),
	)

	DescribeTable("gets the events of the user",
		func(args ...string) {
			out, err := runKube(c, "", args...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("the event of the test"))
		},
		Entry(nil, "user", "get-events", testUser),
		Entry(nil, "get", "events", testUser),
	)

	DescribeTable("creates a user after the confirmation",
		func(args ...string) {
			out, err := runKube(c, "y\n", append(args, "bob", "--auth-type", "ldap", "--display-name", "Bob",
				"--role", "team-a", "--addon", "addon1:KEY=val")...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("Confirm? [y/n]"))

			u := getUser(c, "bob")
			Expect(u.Spec).Should(Equal(cosmov1alpha1.UserSpec{
				DisplayName: "Bob",
				AuthType:    cosmov1alpha1.UserAuthTypeLDAP,
				Roles:       []cosmov1alpha1.UserRole{{Name: "team-a"}},
				Addons: []cosmov1alpha1.UserAddon{{
					Template: cosmov1alpha1.UserAddonTemplateRef{Name: "addon1"}, Vars: map[string]string{"KEY": "val"}}},
			}))
		},
		Entry(nil, "user", "create"),
		Entry(nil, "create", "user"),
	)

	It("creates a user of password-secret and shows its default password", func() {
		out, err := runKube(c, "", "user", "create", "bob", "--force")
		Expect(err).ShouldNot(HaveOccurred())

		u := getUser(c, "bob")
		Expect(u.Spec.AuthType).Should(Equal(cosmov1alpha1.UserAuthTypePasswordSecert))
		pass, err := password.GetDefaultPassword(context.Background(), c, "bob")
		Expect(err).ShouldNot(HaveOccurred())
		Expect(out).Should(ContainSubstring("Default password: " + *pass))
	})

	It("waits for the namespace of a new user of ldap", func() {
		c := newFakeClusterWithNamespaceDelay(500 * time.Millisecond)
		_, err := runKube(c, "", "user", "create", "bob", "--auth-type", "ldap", "--force")
		Expect(err).ShouldNot(HaveOccurred())
		Expect(exists(c, client.ObjectKey{Name: "cosmo-user-bob"}, &corev1.Namespace{})).Should(BeTrue())
	})

	It("does not delete the user when the input ends without an answer", func() {
		_, err := runKube(c, "", "user", "delete", testUser)
		Expect(err).Should(HaveOccurred())
		Expect(exists(c, client.ObjectKey{Name: testUser}, &cosmov1alpha1.User{})).Should(BeTrue())
	})

	It("does not create a user with an addon not in the format", func() {
		_, err := runKube(c, "", "user", "create", "bob", "--auth-type", "ldap", "--addon", "addon1,KEY=val", "--force")
		Expect(err).Should(MatchError(ContainSubstring("invalid addon format: addon1,KEY=val")))
		Expect(exists(c, client.ObjectKey{Name: "bob"}, &cosmov1alpha1.User{})).Should(BeFalse())
	})

	It("does not create a user when the confirmation is denied", func() {
		out, err := runKube(c, "n\n", "user", "create", "bob", "--auth-type", "ldap")
		Expect(err).ShouldNot(HaveOccurred())
		Expect(out).Should(ContainSubstring("canceled"))
		Expect(exists(c, client.ObjectKey{Name: "bob"}, &cosmov1alpha1.User{})).Should(BeFalse())
	})

	DescribeTable("deletes the user after the confirmation",
		func(args ...string) {
			out, err := runKube(c, "y\n", append(args, testUser)...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("Confirm? [y/n]"))
			Expect(exists(c, client.ObjectKey{Name: testUser}, &cosmov1alpha1.User{})).Should(BeFalse())
			Expect(exists(c, client.ObjectKey{Name: "ws1"}, &cosmov1alpha1.User{})).Should(BeTrue())
		},
		Entry(nil, "user", "delete"),
		Entry(nil, "delete", "user"),
	)

	DescribeTable("updates the display name of the user",
		func(args ...string) {
			out, err := runKube(c, "y\n", append(args, testUser, "Thomas")...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("Confirm? [y/n]"))
			Expect(getUser(c, testUser).Spec.DisplayName).Should(Equal("Thomas"))
		},
		Entry(nil, "user", "update", "display-name"),
		Entry(nil, "update", "user", "display-name"),
	)

	DescribeTable("updates the roles of the user",
		func(args ...string) {
			out, err := runKube(c, "y\n", append(args, testUser, "--role", "team-b")...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("Confirm? [y/n]"))
			Expect(getUser(c, testUser).Spec.Roles).Should(Equal([]cosmov1alpha1.UserRole{{Name: "team-b"}}))
		},
		Entry(nil, "user", "update", "role"),
		Entry(nil, "update", "user", "role"),
	)

	DescribeTable("updates the addons of the user",
		func(args ...string) {
			out, err := runKube(c, "y\n", append(args, testUser, "--addon", "addon1")...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("Confirm? [y/n]"))
			Expect(getUser(c, testUser).Spec.Addons).Should(Equal([]cosmov1alpha1.UserAddon{{
				Template: cosmov1alpha1.UserAddonTemplateRef{Name: "addon1"}}}))
		},
		Entry(nil, "user", "update", "addon"),
		Entry(nil, "update", "user", "addon"),
	)

	DescribeTable("updates the delete policy of the user",
		func(args ...string) {
			_, err := runKube(c, "", append(args, testUser, "keep")...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(cosmov1alpha1.KeepResourceDeletePolicy(getUser(c, testUser))).Should(BeTrue())
			Expect(cosmov1alpha1.KeepResourceDeletePolicy(getUser(c, "ws1"))).Should(BeFalse())
		},
		Entry(nil, "user", "update", "deletepolicy"),
		Entry(nil, "update", "user", "deletepolicy"),
	)

	It("resets the password of the user after the confirmation", func() {
		out, err := runKube(c, "y\n", "user", "reset-password", testUser)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(out).Should(ContainSubstring("Confirm? [y/n]"))

		pass, err := password.GetDefaultPassword(context.Background(), c, testUser)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(out).Should(ContainSubstring("New password: " + *pass))
		Expect(verified(testUser, oldPassword)).Should(BeFalse())
	})

	It("changes the password of the user from stdin", func() {
		_, err := runKube(c, "new-password\n", "user", "change-password", testUser, "--password-stdin")
		Expect(err).ShouldNot(HaveOccurred())
		Expect(verified(testUser, "new-password")).Should(BeTrue())
	})

	It("changes the password of the user from the prompts", func() {
		out, err := runKube(c, oldPassword+"\nnew-password\n", "user", "change-password", testUser)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(out).Should(ContainSubstring("New password    : "))
		Expect(verified(testUser, "new-password")).Should(BeTrue())
	})
})
