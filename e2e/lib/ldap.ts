import { generatePassword } from "./cosmoctl";
import { kubectl } from "./kube";

// manifests/openldap.yaml
const usersDN = "ou=users,dc=cosmo-e2e,dc=test";

/**
 * run an LDAP command in the OpenLDAP pod as the admin.
 * The admin password is read from the environment of the pod, so it never
 * leaves the cluster.
 */
function ldap(command: string, input: string, args = "") {
  return kubectl(
    [
      "exec", "-i", "-n", "e2e-ldap", "deploy/openldap", "--", "sh", "-c",
      `${command} -x -H ldap://localhost:1389 -D "cn=admin,$LDAP_ROOT" -w "$LDAP_ADMIN_PASSWORD" ${args}`,
    ],
    input
  );
}

/** add a user to the LDAP server with a generated password */
export function addLdapUser(uid: string): { name: string; password: string } {
  const password = generatePassword();
  ldap(
    "ldapadd",
    [
      `dn: uid=${uid},${usersDN}`,
      "objectClass: inetOrgPerson",
      `uid: ${uid}`,
      `cn: ${uid}`,
      `sn: ${uid}`,
      `userPassword: ${password}`,
      "",
    ].join("\n")
  );
  return { name: uid, password };
}

export function deleteLdapUser(uid: string) {
  ldap("ldapdelete", `uid=${uid},${usersDN}\n`);
}

/** uids of the LDAP users whose uid starts with the prefix */
export function listLdapUsers(prefix: string): string[] {
  const out = ldap("ldapsearch", "", `-LLL -b "${usersDN}" "(uid=${prefix}*)" uid`);
  return [...out.matchAll(/^uid: (.+)$/gm)].map((m) => m[1]);
}

/** set a new generated password of the LDAP user, and return it */
export function changeLdapPassword(uid: string): string {
  const password = generatePassword();
  ldap(
    "ldapmodify",
    [`dn: uid=${uid},${usersDN}`, "changetype: modify", "replace: userPassword", `userPassword: ${password}`, ""].join("\n")
  );
  return password;
}
