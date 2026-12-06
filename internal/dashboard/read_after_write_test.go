package dashboard

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	dashv1alpha1 "github.com/cosmo-workspace/cosmo/proto/gen/dashboard/v1alpha1"
	"github.com/cosmo-workspace/cosmo/proto/gen/dashboard/v1alpha1/dashboardv1alpha1connect"
)

// The UI reads the Users and the Workspaces again right after changing them. The cache of the dashboard got
// the changes a little later, so a read right after a change returned the old object a few times in a hundred.
var _ = Describe("Dashboard reads right after changes", func() {
	var (
		session    string
		wsClient   dashboardv1alpha1connect.WorkspaceServiceClient
		userClient dashboardv1alpha1connect.UserServiceClient
	)

	BeforeEach(func() {
		session = test_CreateLoginUserSession("normal-user", "user", nil, "password")
		testUtil.CreateTemplate(cosmov1alpha1.TemplateLabelEnumTypeWorkspace, "template1")
		wsClient = dashboardv1alpha1connect.NewWorkspaceServiceClient(http.DefaultClient, serverURL)
		userClient = dashboardv1alpha1connect.NewUserServiceClient(http.DefaultClient, serverURL)
	})

	AfterEach(func() {
		clientMock.Clear()
		testUtil.DeleteWorkspaceAll()
		testUtil.DeleteTemplateAll()
		testUtil.DeleteCosmoUserAll()
	})

	It("returns the Users and the Workspaces as changed", func() {
		ctx := context.Background()
		listed := func(name string) bool {
			res, err := wsClient.GetWorkspaces(ctx, NewRequestWithSession(&dashv1alpha1.GetWorkspacesRequest{UserName: "normal-user"}, session))
			Expect(err).NotTo(HaveOccurred())
			return slices.ContainsFunc(res.Msg.Items, func(ws *dashv1alpha1.Workspace) bool { return ws.Name == name })
		}

		for i := range 100 {
			By(fmt.Sprintf("changing them, %d", i))
			// written by another client, e.g. the dashboard of another replica
			ws := &cosmov1alpha1.Workspace{}
			ws.SetName(fmt.Sprintf("ws%d", i))
			ws.SetNamespace(cosmov1alpha1.UserNamespace("normal-user"))
			ws.Spec = cosmov1alpha1.WorkspaceSpec{Template: cosmov1alpha1.TemplateRef{Name: "template1"}, Replicas: ptr.To(int64(1))}
			Expect(k8sClient.Create(ctx, ws)).To(Succeed())
			_, err := wsClient.GetWorkspace(ctx, NewRequestWithSession(&dashv1alpha1.GetWorkspaceRequest{UserName: "normal-user", WsName: ws.Name}, session))
			Expect(err).NotTo(HaveOccurred(), "the created Workspace is not found")

			Expect(k8sClient.Delete(ctx, ws)).To(Succeed())
			Expect(listed(ws.Name)).To(BeFalse(), "the deleted Workspace is listed")

			var user cosmov1alpha1.User
			Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "normal-user"}, &user)).To(Succeed())
			user.Spec.DisplayName = fmt.Sprintf("name%d", i)
			Expect(k8sClient.Update(ctx, &user)).To(Succeed())
			res, err := userClient.GetUser(ctx, NewRequestWithSession(&dashv1alpha1.GetUserRequest{UserName: "normal-user"}, session))
			Expect(err).NotTo(HaveOccurred())
			Expect(res.Msg.User.DisplayName).To(Equal(user.Spec.DisplayName), "the old display name")
		}
	})
})
