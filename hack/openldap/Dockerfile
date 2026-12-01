# An OpenLDAP server for the E2E tests (e2e/manifests/openldap.yaml) and local-run-test
# (hack/local-run-test/manifests/openldap.yaml), from the packages of Alpine.
FROM alpine:3.22
RUN apk add --no-cache openldap openldap-back-mdb openldap-clients
COPY entrypoint.sh /entrypoint.sh
ENTRYPOINT ["/entrypoint.sh"]
