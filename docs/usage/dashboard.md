# Dashboard

The dashboard is the web UI of COSMO. You create, open, start, stop and share your workspaces with it.

This guide is for the users of the dashboard. The last section, [For admins](#for-admins), is for the users who manage
other users.

To install COSMO and create the first user, see [GETTING-STARTED.md](../GETTING-STARTED.md). For the resources behind
the screens (`Workspace`, `User`, roles and UserAddons), see [WORKSPACE.md](../guides/WORKSPACE.md) and
[USER.md](../guides/USER.md).

- [Sign in](#sign-in)
- [The header](#the-header)
- [Your account](#your-account)
- [Workspaces](#workspaces)
- [Network rules](#network-rules)
- [Events](#events)
- [Templates](#templates)
- [For admins](#for-admins)

## Sign in

Open the URL of the dashboard, `https://dashboard.<domain>/#/signin`. Ask your admin for the URL and your user ID.

### With a password

Enter your "User ID" and "Password", and click "Sign In".

If the user ID or the password is wrong, "incorrect user or password" is shown. The message is the same when the user
does not exist.

After you sign in, the dashboard opens the workspaces page, or the page you opened before signing in.

### The first password change

A new user gets a default password from the admin. When you sign in with it, the dialog "Change Password" opens.

1. Enter the "Current password" (the default password).
2. Enter the "New password", and again in "Confirm password". It needs at least 6 characters, and no spaces.
3. Click "Change Password".

From now on, sign in with the new password. You can change it later from the [account menu](#password).

### LDAP users

If your user has the auth type `ldap`, sign in with the password of your LDAP server. The LDAP server manages the
password, so the dashboard has no "Change Password..." for you.

A user who is only in the LDAP server cannot sign in: the admin must create the user in COSMO too.

### WebAuthn

You can sign in without a password, with an authenticator of your device such as a fingerprint reader. First register a
credential with [WebAuthn credentials](#webauthn-credentials) in the account menu.

After that, the sign in page of that browser asks only for the "User ID". Enter it, and click the fingerprint button.
To sign in with the password instead, click "Use password".

### Workspace URLs and sessions

When you open the URL of a workspace without signing in, the browser goes to the sign in page. After you sign in, it
returns to the workspace.

The sign in page goes back only to URLs in the domain of COSMO. With a redirect URL of another domain, it shows "The
redirect URL is not allowed", and opens the workspaces page.

When your session expires, the dashboard and the workspace URLs send you to the sign in page again. Reloading the page
keeps the session while it is valid.

## The header

The header is on every page:

- The menu button on the left opens the pages: "Workspaces", "Users" (only for admins), "Events" and "Templates".
- The bell shows the latest events of your workspaces. A red dot on it means new events. See [Events](#events).
- The account button on the right opens the [account menu](#your-account).

The results of your actions, and the errors, are shown as notifications at the bottom of the page.

## Your account

Click the account button on the right of the header. The menu shows your display name, your user ID and your roles.
Click your avatar in it to see the information of your user, such as the manifest of your `User`.

### Display name

1. Click "Change DisplayName...".
2. Enter the new name in "User Name" (up to 32 characters).
3. Click "Update".

### Password

Click "Change Password...", and change the password as in [The first password change](#the-first-password-change).
LDAP users do not have this item.

### WebAuthn credentials

Click "Manage WebAuthn Credentials...". The dialog "WebAuthn Credentials" lists your credentials, with the time they
were created, their ID and their name. On wide screens, a check mark shows the credential of the device you are using.

- **Register**: click "Register", and follow your browser and your device. The button is shown only when the browser
  supports a platform authenticator, and the browser has no credential of yours yet.
- **Rename**: point to the name of a credential, click the pencil button, enter the name, and click the check button
  to save it.
- **Remove**: click the delete button of the credential. The confirmation "Remove Credential" shows its name. Check the
  checkbox, and click "Remove". You can no longer sign in with that credential.

The server keeps the credentials, so the list is the same in all your browsers.

### Sign out

Click "Sign out". The workspace URLs also need you to sign in again.

## Workspaces

The workspaces page ("Workspaces" in the menu) shows a card for each of your workspaces, and for the workspaces shared
with you.

A card shows:

- the name of the workspace, which links to its main URL;
- the template under the name;
- the status: "Running", "Stopped", "Starting", "Stopping", "Error" and so on;
- a red dot on the status when the workspace, since it last started, had warning events in the last 5 minutes;
- the menu button (three dots) of the workspace;
- "Network Rules" and "Events", which open and close the lists below.

On a wide screen, "Collapse all" and "Expand all" close and open the lists of all the cards.

### Create a workspace

1. Click the "+" button ("Create Workspace") at the top of the page.
2. Enter the "Workspace Name". Use lowercase letters, numbers and "-", and start and end with a letter or a number.
3. Select the "Template". Point to a template to see its description.
4. If the template has variables, a field for each of them is shown with its default value. Change them if you need.
5. Click "Create".

The card of the new workspace is shown, and its status becomes "Running" when it is ready.

The list of templates has only the templates that you can use: some templates are only for some roles, or need a
UserAddon on your user. If no template is available, ask your admin.

The name of a workspace is unique for your user. A name that is already used shows the error `"<name>" already exists`.

### Open a workspace

Click the name of the workspace on its card. Its main URL, the URL of the IDE or the app of the workspace, opens in a
new tab. The template defines the main URL.

The other URLs of the workspace are in its [network rules](#network-rules).

Only you, and the users you share the URL with, can open it. Other users are denied (403), and users who are not
signed in go to the sign in page.

### Start and stop

Open the menu of the workspace:

- "Start workspace...", then "Start" in the dialog "Run Workspace".
- "Stop workspace...", then "Stop" in the dialog "Stop Workspace".

The page follows the status until the workspace is "Running" or "Stopped". While it waits, the refresh button turns.
Point to it, and click it ("Cancel polling") to stop waiting.

The URLs of a stopped workspace do not work until you start it again.

### Delete

1. Open the menu of the workspace, and click "Remove workspace...".
2. In the dialog "Delete Workspace", check the checkbox, and click "Delete".

The deletion cannot be undone.

### Delete policy

The delete policy protects a workspace from deletion by mistake.

1. Open the menu of the workspace, and click "Manage Delete Policy...".
2. In the dialog "Change Delete Policy", select "Keep" or "Delete".
3. Click "Update".

With "Keep", "Remove workspace..." is disabled, and the lock in the menu is closed. To delete the workspace, change the
policy back to "Delete" first.

"Keep" blocks the deletion in the dashboard and with `cosmoctl`. It does not stop the deletion of your user: when the
admin deletes your user, your workspaces are deleted too, even the ones with "Keep".

### Information

Click the header of a card (not the name). The information dialog of the workspace shows its manifests in the tabs
"Live Manifest" (the `Workspace`), "Instance" and "IngressRoute".

### Events of a workspace

Click "Events" on the card to list the events of the workspace, the newest first. Click an event to see its details.
See [Events](#events).

### Search and refresh

Type in "Search" to show only the workspaces whose names (or owners) have the text. The search ignores the case.
Clear it with the "x" button.

The page shows the changes made in the dashboard. Changes made in other ways, for example with `cosmoctl`, are shown
after you click the refresh button ("Refresh").

## Network rules

A network rule publishes a port of a workspace on a URL. Click "Network Rules" on the card to see them.

The list shows for each rule:

- "Mode": a lock for a private URL, a globe for a public URL, and a shield for a URL shared with users ("Limited
  Access");
- "URL": click it to open it in a new tab, or click the copy button next to it;
- the users the rule is shared with (on wide screens);
- "Port #": the port of the workspace;
- the edit and delete buttons.

### Add a rule

1. Click the "+" button in the header of the list.
2. Enter the "Port Number" (1 - 65535) of the workspace.
3. Optionally, open "HTTP Options", and enter:
   - "Custom Host Prefix": the start of the host name of the URL. Use lowercase letters, numbers and "-".
   - "HTTP Path": the path of the URL. The default is `/`.
4. Select the "Access Mode": "Private" or "Public". See below.
5. Click "ADD".

With the default URL format of the chart, the URL of the rule starts with the host prefix and the name of the
workspace, for example `https://myprefix-myworkspace-...`. Without a custom host prefix, it starts with
`port<number>-`, for example `https://port8081-...`.

With an HTTP path, only the requests under the path go to the port. For example, with `/sub`, `.../sub/foo` goes to
the workspace, and `/` of the same host does not.

Two rules of a workspace cannot have the same host prefix and path.

### Public and private

- **Private**: only you, and the users the rule is shared with, can open the URL. They must sign in to the dashboard.
- **Public**: anyone who knows the URL can open it, without signing in.

Use "Public" only for what anyone may see.

### Share with users

To share a private URL with other users of COSMO:

1. Add or edit the rule, with the access mode "Private".
2. Click the "+" next to "Allowed users".
3. Enter the user ID in "User name", and click the "+" at the end of the field. Repeat for each user.
4. Click "ADD" or "UPDATE".

To stop sharing with a user, click the "x" of the user, and click "UPDATE".

### What shared users can do

A workspace shared with a user is on the workspaces page of that user, with "shared by `<owner>`" on its card. Its
events are not shown to the user.

If only other rules are shared, not the main rule, the card is also "readonly":

- The user sees only the rules shared with them, and can open their URLs.
- The menu and the information dialog of the workspace are not available.

If the main rule is shared, the user can also open the main URL, start and stop the workspace, and change its
network rules. The edit dialog of the main rule says "Users who can access a main URL can update this workspace".

Shared users can never delete the workspace or change its delete policy.

### Edit and delete a rule

- To change a rule, click its edit button, change the fields, and click "UPDATE".
- To delete a rule, click its delete button, and click "DELETE" in the dialog. Its URL stops working.

The main rule comes from the template. Its port, host prefix and path cannot be changed ("Main Network Rule values
cannot be changed"), and it cannot be deleted. You can change its access mode and share it.

## Events

The events are the Kubernetes events of your workspaces, for example of the `Workspace`, its `Deployment` and its
`Pod`. They help to find why a workspace does not start, for example when its image cannot be pulled.

### The bell

The bell in the header shows a red dot for new events. Click it to see the latest 10 events. Click an event to see its
details, or "View all events..." to open the events page.

### The events page

Open "Events" in the menu. The list has the newest events first, with the columns:

- "LastSeen": how long ago the event was last seen, such as `30m0s` or `1d1h` (`-` when the event has no time);
- "Reason";
- "Workspace": the workspace of the event (on wide screens);
- "Object": the kind and the name of the object of the event;
- "Message" (on wide screens).

Type in "Search" to filter the events by their reason, message, workspace, object and so on. Click the refresh button
("Refresh") to load new events.

Click an event to open its details: "Event ID", "Type", "FirstTimestamp", "LastTimestamp", "Count", "Object.Kind",
"Object.Name", "Object.Namespace", "Reporter", "Reason" and "Message".

## Templates

Open "Templates" in the menu. The page lists the workspace templates ("WorkspaceTemplate") for your roles, with the
columns:

- "Name";
- "Description": on narrow screens, the description is under the name instead;
- "Available UserRoles": the roles that can use the template, or "all";
- "Dependencies": the UserAddons that a user needs to use the template.

Click a template to see its manifest in the tab "Live Template", and the resources it creates in the tab "Manifests".

To write templates, see [WORKSPACE.md](../guides/WORKSPACE.md) and [TEMPLATE-ENGINE.md](../guides/TEMPLATE-ENGINE.md).

## For admins

An admin is a user with one of these roles:

- `cosmo-admin`: the admin of COSMO. Manages all the users.
- a group admin role, `<group>-admin`, such as `team-admin`: manages the users with the roles of the group
  (`<group>-*`, such as `team-developer`).

See [USER.md](../guides/USER.md#role) for the roles.

The admins have the page "Users" in the menu, and "Change User" on the workspaces page and the events page. On the
templates page, they can also select "UserAddon" to see the templates of the UserAddons, with their "Scope" ("Cluster"
or "Namespace"). A check mark shows a default UserAddon ("Default applied to all users").

### Workspaces of other users

On the workspaces page, click the chip with your user ID ("Change User"), and select a user. The page shows the
workspaces of that user. You can then create, start, stop and delete them, as for your own workspaces.

The events page has "Change User" too. A group admin can select only the users of the group.

### The users page

Open "Users" in the menu. The list has the columns "ID", "Status", "Display Name", "Roles" and "Addons". The columns
"Auth Type" and "Delete Policy" are hidden by default. On narrow screens, only the avatar, the ID and the status are
shown.

- Type in "Search" to find users by their ID, display name, status, auth type, roles or addons. The list is paged.
- Open "Filter by Roles", and select roles to show only the users with one of them. The filter button with a count
  clears the filter ("Clear Role Filter"). For a group admin, the list is filtered by the roles of the group at first.
  You can see all the users. You can change the addons and the delete policy only of the users with a role of the
  group, and delete only the users whose roles are all of the group.
- Click the refresh button ("Refresh") to load the users again.

Double-click a user, or click their avatar, to open the information of the user, with the tabs "Live Manifest" (the
`User`), "Addons", "Events" and "Workspaces".

The menu of a user (three dots) has the actions below. "Open Events..." and "Open Workspaces..." open the events page
and the workspaces page of the user in a new tab. You can also click a cell of "Display Name", "Roles" or "Addons",
and then its pencil button.

### Create a user

1. Click the "+" button ("Add new user") at the top of the users page.
2. Enter the "User ID". Use lowercase letters, numbers and "-", and start and end with a letter or a number (up to 50
   characters).
3. Optionally, enter the "Display Name (optional)".
4. Select the "Auth Type": `password-secret` (a password kept by COSMO) or `ldap` (the password of the LDAP server).
5. Select the "Roles", and add other roles with "Add Custom Role" (see [Roles](#roles)).
6. Under "Enable User Addons", check the UserAddons for the user, and fill in their variables. The default UserAddons
   are checked, and cannot be unchecked.
7. Click "Confirm". The dialog "Create?" shows the user. Click "Create" (or "Back" to change it).

For a `password-secret` user, the dialog "Here you go" shows the "Default Password". Copy it with the copy button, and
give it to the user: it is not shown again. The user [changes it](#the-first-password-change) at the first sign in.

An `ldap` user has no default password. The user must also exist in the LDAP server.

### Roles

Open "Change Role..." of the user. The dialog "Change Role" shows, as chips, the roles that any user has.
Click a chip to select or unselect it, and click "Update".

To give a role that is not in the chips:

1. Click the "+" next to "Add Custom Role".
2. Enter the role in "Custom Role", and press Enter or click the "+" at the end of the field. The role is added as a
   selected chip. If the role is already in the chips, its chip is selected.
3. Click "Update".

Give `cosmo-admin` only to the admins of COSMO. A group admin can give only the roles of the group.

### Addons

Open "Change Addons..." of the user. In the dialog "Change UserAddons", check or uncheck the UserAddons, fill in their
variables, and click "Update". Unchecking a UserAddon deletes its resources,
unless the delete policy of the user is "Keep".

If a UserAddon needs another one, the error "Required: ..." names it.

### Display name of a user

Open "Change DisplayName..." of the user, enter the name in "User Name", and click "Update". Only `cosmo-admin` can
change the display name of another user; a group admin cannot.

### Delete policy of a user

Open "Manage Delete Policy..." of the user. In the dialog "Change Delete Policy", select "Keep" or "Delete", and click
"Update". With "Keep", "Remove User..." is disabled.

### Delete a user

1. Open "Remove User..." of the user.
2. The dialog "Delete User" shows the user. It says that the workspaces of the user are deleted too, even the ones
   with the delete policy "Keep", and names them.
3. Check the checkbox, and click "Delete".

The deletion cannot be undone. The user can no longer sign in.

## See also

- [cosmoctl](../reference/cosmoctl/cosmoctl.md): the same operations from the command line.
- [USER.md](../guides/USER.md): `User`, roles and UserAddons.
- [WORKSPACE.md](../guides/WORKSPACE.md): `Workspace` and workspace templates.
