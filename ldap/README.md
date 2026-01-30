# OpenLDAP for BionicPRO

## Deployment

OpenLDAP is deployed via Docker Compose (see root `docker-compose.yaml`). The service loads `config.ldif` on first start from this directory (mounted into the container bootstrap path).

- **Base DN:** `dc=example,dc=com`
- **Admin DN:** `cn=admin,dc=example,dc=com`
- **Admin password:** Set `LDAP_ADMIN_PASSWORD` in `.env` (default: `admin`). Keycloak uses the same value for LDAP bind; if you change it, update the LDAP User Federation in Keycloak (realm **reports-realm** → User federation → ldap → Settings → Bind credential).

## Users and roles (config.ldif)

- **People** (`ou=People,dc=example,dc=com`): `john.doe`, `jane.smith`, `alex` (password: `password`)
- **Groups** (`ou=Groups,dc=example,dc=com`): `user`, `prothetic_user` — mapped to Keycloak realm roles for BionicPRO offices

Role mapping (LDAP group → Keycloak realm role):

| LDAP group (cn) | Keycloak realm role |
|-----------------|---------------------|
| user            | user                |
| prothetic_user  | prothetic_user      |

## Keycloak

Keycloak is configured (in `keycloak/realm-export.json`) to use this LDAP server for user federation and to sync roles from LDAP groups. After realm import, you can run **Sync all users** and **Sync LDAP Roles to Keycloak** in Keycloak Admin (User federation → ldap) to populate users and roles.

If the realm import does not create the LDAP provider (e.g. due to component `parentId`), add it manually:

1. Realm **reports-realm** → User federation → Add provider → **ldap**
2. Vendor: **Other**, Connection URL: `ldap://openldap:389`, Bind DN: `cn=admin,dc=example,dc=com`, Bind credential: value of `LDAP_ADMIN_PASSWORD` (admin)
3. Users DN: `ou=People,dc=example,dc=com`, RDN: `uid`, UUID: `uid`, User object classes: `inetOrgPerson, top`
4. In the ldap provider → Mappers → Create **role-ldap-mapper**: Roles DN `ou=Groups,dc=example,dc=com`, Role name LDAP attribute `cn`, Mode **LDAP_ONLY**
