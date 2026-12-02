import { deleteUser, listUsers } from "./lib/cosmoctl";
import { userPrefix } from "./lib/env";
import { deleteLdapUser, listLdapUsers } from "./lib/ldap";

/**
 * Delete the users left by aborted runs.
 * The users of the tests are created and deleted by the fixtures (fixtures.ts),
 * but they are left when a run is aborted.
 */
export default function globalSetup() {
  for (const name of listUsers().filter((u) => u.startsWith(userPrefix))) {
    console.log(`deleting the user left by a previous run: ${name}`);
    deleteUser(name);
  }
  for (const uid of listLdapUsers(userPrefix)) {
    console.log(`deleting the LDAP user left by a previous run: ${uid}`);
    deleteLdapUser(uid);
  }
}
