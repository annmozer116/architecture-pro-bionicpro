# Copy our LDIF into bootstrap/custom so the container can process and then remove it.
# Mounting ./ldap over .../custom causes "rm: cannot remove ... Device or resource busy".
FROM osixia/openldap:1.5.0
COPY ldap/config.ldif /container/service/slapd/assets/config/bootstrap/ldif/custom/