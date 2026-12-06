package cmd

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
)

var _ = Describe("cosmoctl workspace with the Kubernetes API", func() {
	var c client.Client

	BeforeEach(func() {
		c = newFakeCluster()
	})

	ws1Key := client.ObjectKey{Namespace: testUserNamespace, Name: "ws1"}

	DescribeTable("gets the workspaces of the user",
		func(args ...string) {
			out, err := runKube(c, "", append(args, "--user", testUser)...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("ws1"))
			Expect(out).Should(ContainSubstring("ws0"))
		},
		Entry(nil, "workspace", "get"),
		Entry(nil, "get", "workspace"),
	)

	It("gets the workspaces of all the users", func() {
		out, err := runKube(c, "", "workspace", "get", "--all-users")
		Expect(err).ShouldNot(HaveOccurred())
		Expect(out).Should(MatchRegexp(`(?m)^` + testUser + `\s+ws1\s`))
		Expect(out).Should(MatchRegexp(`(?m)^ws1\s+` + testUser + `\s`))
	})

	DescribeTable("gets the workspace templates",
		func(args ...string) {
			out, err := runKube(c, "", args...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("tmpl1"))
			Expect(out).ShouldNot(ContainSubstring("addon1"))
		},
		Entry(nil, "workspace", "get-templates"),
		Entry(nil, "get", "template"),
	)

	DescribeTable("gets the network of the workspace",
		func(args ...string) {
			out, err := runKube(c, "", append(args, "ws1", "--user", testUser)...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("8081"))
			Expect(out).ShouldNot(ContainSubstring("8082"))
		},
		Entry(nil, "workspace", "get-network"),
		Entry(nil, "get", "network"),
	)

	DescribeTable("creates a workspace after the confirmation",
		func(args ...string) {
			out, err := runKube(c, "y\n", append(args, "ws2", "--user", testUser, "--template", "tmpl1", "--set", "VAR1=b")...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("Confirm? [y/n]"))

			ws := getWorkspace(c, testUser, "ws2")
			Expect(ws.Spec.Template.Name).Should(Equal("tmpl1"))
			Expect(ws.Spec.Vars).Should(Equal(map[string]string{"VAR1": "b"}))
		},
		Entry(nil, "workspace", "create"),
		Entry(nil, "create", "workspace"),
	)

	It("does not create a workspace when the confirmation is denied", func() {
		out, err := runKube(c, "n\n",
			"workspace", "create", "ws2", "--user", testUser, "--template", "tmpl1", "--set", "VAR1=b")
		Expect(err).ShouldNot(HaveOccurred())
		Expect(out).Should(ContainSubstring("canceled"))
		ws2Key := client.ObjectKey{Namespace: testUserNamespace, Name: "ws2"}
		Expect(exists(c, ws2Key, &cosmov1alpha1.Workspace{})).Should(BeFalse())
	})

	DescribeTable("deletes the workspace after the confirmation",
		func(args ...string) {
			out, err := runKube(c, "y\n", append(args, "ws1", "--user", testUser)...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("Confirm? [y/n]"))
			Expect(exists(c, ws1Key, &cosmov1alpha1.Workspace{})).Should(BeFalse())
			ws0Key := client.ObjectKey{Namespace: testUserNamespace, Name: "ws0"}
			Expect(exists(c, ws0Key, &cosmov1alpha1.Workspace{})).Should(BeTrue())
		},
		Entry(nil, "workspace", "delete"),
		Entry(nil, "delete", "workspace"),
	)

	DescribeTable("suspends the workspace after the confirmation",
		func(args ...string) {
			out, err := runKube(c, "y\n", append(args, "ws1", "--user", testUser)...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("Confirm? [y/n]"))
			Expect(*getWorkspace(c, testUser, "ws1").Spec.Replicas).Should(BeNumerically("==", 0))
			Expect(*getWorkspace(c, "ws1", testUser).Spec.Replicas).Should(BeNumerically("==", 1))
		},
		Entry(nil, "workspace", "suspend"),
		Entry(nil, "suspend", "workspace"),
	)

	DescribeTable("resumes the workspace",
		func(args ...string) {
			_, err := runKube(c, "", append(args, "ws0", "--user", testUser)...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(*getWorkspace(c, testUser, "ws0").Spec.Replicas).Should(BeNumerically("==", 1))
		},
		Entry(nil, "workspace", "resume"),
		Entry(nil, "resume", "workspace"),
	)

	DescribeTable("adds a network rule to the workspace",
		func(args ...string) {
			_, err := runKube(c, "", append(args, "ws1", "--user", testUser, "--port", "9000", "--public")...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(getWorkspace(c, testUser, "ws1").Spec.Network).Should(ContainElement(SatisfyAll(
				HaveField("PortNumber", BeNumerically("==", 9000)),
				HaveField("Public", BeTrue()),
			)))
			Expect(getWorkspace(c, "ws1", testUser).Spec.Network).Should(HaveLen(1))
		},
		Entry(nil, "workspace", "upsert-network"),
		Entry(nil, "create", "network"),
		Entry(nil, "update", "network"),
	)

	DescribeTable("removes the network rule from the workspace",
		func(args ...string) {
			_, err := runKube(c, "", append(args, "ws1", "--user", testUser, "--port", "8081")...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(getWorkspace(c, testUser, "ws1").Spec.Network).Should(BeEmpty())
			Expect(getWorkspace(c, "ws1", testUser).Spec.Network).Should(HaveLen(1))
		},
		Entry(nil, "workspace", "remove-network"),
		Entry(nil, "delete", "network"),
	)

	DescribeTable("updates the vars of the workspace after the confirmation",
		func(args ...string) {
			out, err := runKube(c, "y\n", append(args, "ws1", "--user", testUser, "--set", "VAR1=c")...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(out).Should(ContainSubstring("Confirm? [y/n]"))
			Expect(getWorkspace(c, testUser, "ws1").Spec.Vars).Should(Equal(map[string]string{"VAR1": "c"}))
			Expect(getWorkspace(c, "ws1", testUser).Spec.Vars).Should(Equal(map[string]string{"VAR1": "a"}))
		},
		Entry(nil, "workspace", "update", "vars"),
		Entry(nil, "update", "workspace", "vars"),
	)

	DescribeTable("updates the delete policy of the workspace",
		func(args ...string) {
			_, err := runKube(c, "", append(args, "ws1", "keep", "--user", testUser)...)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(cosmov1alpha1.KeepResourceDeletePolicy(getWorkspace(c, testUser, "ws1"))).Should(BeTrue())
			Expect(cosmov1alpha1.KeepResourceDeletePolicy(getWorkspace(c, "ws1", testUser))).Should(BeFalse())
		},
		Entry(nil, "workspace", "update", "deletepolicy"),
		Entry(nil, "update", "workspace", "deletepolicy"),
	)
})
