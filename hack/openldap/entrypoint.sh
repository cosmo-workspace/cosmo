#!/bin/sh
# Configure and start slapd (for the E2E tests and local-run-test).
#   LDAP_ROOT            the suffix, e.g. dc=cosmo-e2e,dc=test. The admin is cn=admin,$LDAP_ROOT.
#   LDAP_ADMIN_PASSWORD  the password of the admin
#   /certs               tls.crt, tls.key and ca.crt for LDAPS and StartTLS
#   /ldifs               LDIF files loaded at the start
# It serves LDAP (with StartTLS) on 1389 and LDAPS on 1636. Anonymous binds are not allowed.
set -eu
: "${LDAP_ROOT:?}" "${LDAP_ADMIN_PASSWORD:?}"

conf=/etc/openldap/slapd-e2e.conf
data=/var/lib/openldap/e2e-data
mkdir -p "$data" /run/openldap

cat >"$conf" <<EOF
include /etc/openldap/schema/core.schema
include /etc/openldap/schema/cosine.schema
include /etc/openldap/schema/inetorgperson.schema

pidfile /run/openldap/slapd.pid
modulepath /usr/lib/openldap
moduleload back_mdb.so

disallow bind_anon
require authc

TLSCertificateFile /certs/tls.crt
TLSCertificateKeyFile /certs/tls.key
TLSCACertificateFile /certs/ca.crt

database mdb
maxsize 268435456
suffix "$LDAP_ROOT"
rootdn "cn=admin,$LDAP_ROOT"
rootpw $(slappasswd -s "$LDAP_ADMIN_PASSWORD")
directory $data
index objectClass eq
index uid eq,sub

access to attrs=userPassword
  by self write
  by anonymous auth
  by * none
access to *
  by users read
  by * none
EOF

# the database is in the container, so it is empty at each start
for ldif in /ldifs/*.ldif; do
  if [ -e "$ldif" ]; then
    slapadd -f "$conf" -l "$ldif"
  fi
done
chown -R ldap:ldap "$data" /run/openldap
chmod 600 "$conf"
chown ldap:ldap "$conf"

exec slapd -d 0 -u ldap -g ldap -f "$conf" -h "ldap://:1389/ ldaps://:1636/"
