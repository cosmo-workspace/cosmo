package kosmo

import (
	"context"
	"fmt"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrs "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/wait"

	cosmov1alpha1 "github.com/cosmo-workspace/cosmo/api/v1alpha1"
	"github.com/cosmo-workspace/cosmo/pkg/clog"
	"github.com/cosmo-workspace/cosmo/pkg/kubeutil"
	"github.com/cosmo-workspace/cosmo/pkg/useraddon"
)

func (c *Client) GetUser(ctx context.Context, name string) (*cosmov1alpha1.User, error) {
	log := clog.FromContext(ctx).WithCaller()
	user := cosmov1alpha1.User{}

	key := types.NamespacedName{Name: name}
	if err := c.Get(ctx, key, &user); err != nil {
		log.Error(err, "failed to get user", "username", name)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

func (c *Client) ListUsers(ctx context.Context) ([]cosmov1alpha1.User, error) {
	log := clog.FromContext(ctx).WithCaller()
	userList := cosmov1alpha1.UserList{}
	if err := c.List(ctx, &userList); err != nil {
		log.Error(err, "failed to list users")
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	users := userList.Items
	sort.Slice(users, func(i, j int) bool { return users[i].Name < users[j].Name })

	return users, nil
}

func (c *Client) CreateUser(ctx context.Context, username string, displayName string,
	roles []string, authType string, addons []cosmov1alpha1.UserAddon) (*cosmov1alpha1.User, error) {

	log := clog.FromContext(ctx).WithCaller()
	log.Info("creating user", "username", username, "displayName", displayName, "role", roles, "authType", authType, "addons", addons)

	if displayName == "" {
		displayName = username
	}

	userrole := make([]cosmov1alpha1.UserRole, 0)
	for _, v := range roles {
		if v != "" {
			userrole = append(userrole, cosmov1alpha1.UserRole{Name: v})
		}
	}

	authtype := cosmov1alpha1.UserAuthType(authType)
	if authtype != "" && !authtype.IsValid() {
		log.Info("invalid request", "username", username, "authtype", authtype)
		return nil, apierrs.NewBadRequest(fmt.Sprintf("invalid authtype: %s", authType))
	}

	user := &cosmov1alpha1.User{}
	user.SetName(username)
	user.Spec = cosmov1alpha1.UserSpec{
		DisplayName: displayName,
		Roles:       userrole,
		AuthType:    authtype,
		Addons:      addons,
	}

	if err := c.validateAddonVars(ctx, username, addons, nil); err != nil {
		return nil, err
	}

	log.Debug().Info("creating user object", "user", user)

	err := c.Create(ctx, user)
	if err != nil {
		log.Error(err, "failed to create user", "user", username)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (c *Client) GetDefaultPasswordAwait(ctx context.Context, username string) (*string, error) {
	log := clog.FromContext(ctx).WithCaller()

	tk := time.NewTicker(time.Second)
	defer tk.Stop()
	log.Debug().Info("wait for default password creation", "user", username)

	for {
		defaultPassword, err := c.GetDefaultPassword(ctx, username)
		if err == nil {
			tk.Stop()
			return defaultPassword, nil
		}

		select {
		case <-ctx.Done():
			tk.Stop()
			log.Error(err, "reached to timeout in user creation", "user", username)
			return nil, fmt.Errorf("reached to timeout in user creation")
		default:
			<-tk.C
		}
	}
}

// userNamespaceInterval is the interval to check whether the namespace of a new user exists
var userNamespaceInterval = 200 * time.Millisecond

// WaitUserNamespace waits until the namespace of the user exists, or until ctx is done. The controller-manager
// creates the namespace after the user is created, and the workspaces of the user are created in it.
func (c *Client) WaitUserNamespace(ctx context.Context, username string) error {
	log := clog.FromContext(ctx).WithCaller()

	key := types.NamespacedName{Name: cosmov1alpha1.UserNamespace(username)}
	log.Debug().Info("wait for namespace creation", "user", username, "namespace", key.Name)

	var lastErr error
	err := wait.PollUntilContextCancel(ctx, userNamespaceInterval, true, func(ctx context.Context) (bool, error) {
		ns := corev1.Namespace{}
		if lastErr = c.Get(ctx, key, &ns); lastErr != nil {
			// without the permission to get the namespace, waiting does not help
			if apierrs.IsForbidden(lastErr) || apierrs.IsUnauthorized(lastErr) {
				return false, lastErr
			}
			return false, nil
		}
		// a namespace being deleted (e.g. of a deleted user of the same name) is not the namespace of the new user
		return ns.DeletionTimestamp == nil, nil
	})
	if err == nil {
		return nil
	}
	if apierrs.IsForbidden(lastErr) || apierrs.IsUnauthorized(lastErr) {
		log.Error(lastErr, "failed to get namespace", "user", username, "namespace", key.Name)
		return fmt.Errorf("failed to get namespace %s: %w", key.Name, lastErr)
	}
	log.Error(err, "reached to timeout in user creation", "user", username, "namespace", key.Name, "lastError", lastErr)
	if lastErr != nil && !apierrs.IsNotFound(lastErr) {
		return fmt.Errorf("reached to timeout in user creation: namespace %s is not created: %w", key.Name, lastErr)
	}
	return fmt.Errorf("reached to timeout in user creation: namespace %s is not created", key.Name)
}

func (c *Client) DeleteUser(ctx context.Context, username string) (*cosmov1alpha1.User, error) {
	log := clog.FromContext(ctx).WithCaller()
	user, err := c.GetUser(ctx, username)
	if err != nil {
		return nil, err
	}

	if cosmov1alpha1.KeepResourceDeletePolicy(user) {
		return nil, fmt.Errorf("protected: keep resource policy is set")
	}

	if err := c.Delete(ctx, user); err != nil {
		log.Error(err, "failed to delete user")
		return nil, fmt.Errorf("failed to delete user: %w", err)
	}

	return user, nil
}

type UpdateUserOpts struct {
	DisplayName  *string
	UserRoles    []cosmov1alpha1.UserRole
	UserAddons   []cosmov1alpha1.UserAddon
	DeletePolicy *string
}

func (c *Client) UpdateUser(ctx context.Context, username string, opts UpdateUserOpts) (*cosmov1alpha1.User, error) {
	logr := clog.FromContext(ctx).WithCaller()

	user, err := c.GetUser(ctx, username)
	if err != nil {
		return nil, err
	}

	before := user.DeepCopy()

	if opts.DisplayName != nil {
		user.Spec.DisplayName = *opts.DisplayName
	}

	// `nil` means caller would not like to change roles.
	if opts.UserRoles != nil {
		user.Spec.Roles = opts.UserRoles
	}

	if opts.UserAddons != nil {
		user.Spec.Addons = opts.UserAddons
	}

	if opts.DeletePolicy != nil {
		kubeutil.SetAnnotation(user, cosmov1alpha1.ResourceAnnKeyDeletePolicy, *opts.DeletePolicy)
	}

	if equality.Semantic.DeepEqual(before, user) {
		logr.Debug().Info("no change", "user", before)
		return nil, apierrs.NewBadRequest("no change")
	}
	if before.Spec.DisplayName != user.Spec.DisplayName {
		logr.Debug().Info("name changed", "name", *opts.DisplayName)
	}
	if !equality.Semantic.DeepEqual(before.Spec.Roles, user.Spec.Roles) {
		logr.Debug().Info("role changed", "role", opts.UserRoles)
	}
	if !equality.Semantic.DeepEqual(before.Spec.Addons, user.Spec.Addons) {
		logr.Debug().Info("addons changed", "addons", opts.UserAddons)
		if err := c.validateAddonVars(ctx, username, user.Spec.Addons, before.Spec.Addons); err != nil {
			return nil, err
		}
	}

	if err := c.Update(ctx, user); err != nil {
		logr.Error(err, "failed to update user", "user", user)
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

// validateAddonVars returns a BadRequest error when the vars of an addon which is added or whose vars change are
// invalid. The same check is done in the webhook.
func (c *Client) validateAddonVars(ctx context.Context, username string, addons, oldAddons []cosmov1alpha1.UserAddon) error {
	if len(addons) == 0 {
		return nil
	}
	addonTmpls, err := c.ListUserAddonTemplates(ctx)
	if err != nil {
		return err
	}
	for _, a := range changedAddons(addonTmpls, addons, oldAddons) {
		if err := useraddon.ValidateVars(a.addon, username, a.tmpl); err != nil {
			return apierrs.NewBadRequest(fmt.Sprintf("vars check failed for addon '%s': %v", a.addon.Template.Name, err))
		}
	}
	return nil
}

type addonWithTemplate struct {
	addon cosmov1alpha1.UserAddon
	tmpl  cosmov1alpha1.TemplateObject
}

// changedAddons returns the addons which are added or whose template or vars change, with their templates and the
// scope of them, which the webhook sets: a request may not have it, e.g. from cosmoctl, while the addons of the stored
// user have it. An addon without its template is not returned (the webhook reports it).
func changedAddons(tmpls []cosmov1alpha1.TemplateObject, addons, oldAddons []cosmov1alpha1.UserAddon) []addonWithTemplate {
	var changed []addonWithTemplate
	for _, addon := range addons {
		tmpl := findAddonTemplate(tmpls, addon)
		if tmpl == nil {
			continue
		}
		addon.Template.ClusterScoped = tmpl.GetScope() == meta.RESTScopeRoot
		if useraddon.VarsChanged(addon, oldAddons) {
			changed = append(changed, addonWithTemplate{addon: addon, tmpl: tmpl})
		}
	}
	return changed
}

// findAddonTemplate returns the template of the addon. The scope of the template may not be set yet in a request (the
// webhook sets it), so a Template is used before a ClusterTemplate of the name, as the webhook does.
func findAddonTemplate(tmpls []cosmov1alpha1.TemplateObject, addon cosmov1alpha1.UserAddon) cosmov1alpha1.TemplateObject {
	var found cosmov1alpha1.TemplateObject
	for _, t := range tmpls {
		if t.GetName() != addon.Template.Name {
			continue
		}
		clusterScoped := t.GetScope() == meta.RESTScopeRoot
		if clusterScoped == addon.Template.ClusterScoped {
			return t
		}
		if !addon.Template.ClusterScoped && found == nil {
			found = t
		}
	}
	return found
}
