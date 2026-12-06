# An OpenLDAP server for the E2E tests (e2e/manifests/openldap.yaml) and local-run-test
# (hack/local-run-test/manifests/openldap.yaml), from the packages of Alpine.
FROM alpine:3.22
# the mirror of Alpine fails at times (e.g. an SSL error): retry a few times
RUN for i in 1 2 3 4 5; do \
      apk add --no-cache openldap openldap-back-mdb openldap-clients && exit 0; \
      echo "apk add failed, retrying in 10s"; sleep 10; \
    done; exit 1
COPY entrypoint.sh /entrypoint.sh
ENTRYPOINT ["/entrypoint.sh"]
