<!-- Code generated generate.go from the method options of the protos and roles.yaml. DO NOT EDIT. -->

# Permission matrix

Which permission a method needs and which role contains it, generated from the method options (`permission`, `visible_from_below`, `scope`, `deferred_check`, `role_context`, `visibility`) and the role catalog [roles.yaml](../roles.yaml). See ADR-0012 (permission model).

## How to read the matrix

Every method which is neither `public` nor `self` declares exactly one **permission** in the form `<app>.<resource>.<verb>`.
A **role** of the catalog is a set of permissions. A **role binding** grants a role on a **scope path** and everything below it.
A request is allowed if a binding on the scope path of the request, or on one of its ancestors, contains the permission of the method
and the context of the binding matches the context of the method.

| Scope | Scope path of the request | Built from |
| ----- | ------------------------- | ---------- |
| `public` | none, no token needed | - |
| `self` | none, the service checks the subjects | - |
| `tenant` | `tenants/<tenant>` | `tenant` |
| `project` | `tenants/<tenant>/projects/<project>` | `project_uuid` (the tenant of the project) |
| `resource` | `tenants/<tenant>/projects/<project>/<app>/<uuid>` | `uuid` or `id` (the project of the loaded resource) |
| `namespace` | `tenants/<tenant>/namespaces/<namespace>/configs/<key>` | `namespace` and `key` of the config |

- **visible from below**: a read method (`get`, `list`) which a binding anywhere below the scope path of the request also grants, e.g. a binding on a project grants the lookups of its tenant.
- **deferred check**: the scope path is only known after the service loaded the resource, the service checks the permission again against the path of the loaded resource.
- **Context**: `PROVIDER` methods are accepted for provider bindings and on-behalf bindings granted by the provider tenant, `ON_BEHALF` methods only for on-behalf bindings, all other methods for every binding except on-behalf bindings. On-behalf bindings are also accepted for methods which are visible from below, so operators can load the lookups of the target tenant.
- **Roles**: every app has the roles `viewer`, `editor` and `admin`, the roles of `fco` contain the roles of the products on the same level (`fco.admin` contains everything). The group `<tenant>_<app>-<scope 1>-<scope 2>-<view|edit|admin>` is mapped to the binding `<app>.<viewer|editor|admin>` on the scope path of the group.

## fco

Group prefix `fco`, e.g. `<tenant>_fco-all-all-view`.

### Methods

| Service | Method | Permission | Scope | Context | Visible from below | Deferred check |
| ------- | ------ | ---------- | ----- | ------- | :----------------: | :------------: |
| `fits.api.v1.ProjectService` | `Create` | `fco.projects.create` | tenant |  |  |  |
| `fits.api.v1.ProjectService` | `Delete` | `fco.projects.delete` | project |  |  |  |
| `fits.api.v1.ProjectService` | `Get` | `fco.projects.get` | project |  |  |  |
| `fits.api.v1.ProjectService` | `Update` | `fco.projects.update` | project |  |  |  |
| `fits.api.v1.TenantService` | `Get` | `fco.tenants.get` | tenant |  | ✓ |  |
| `fits.api.v1.TenantService` | `Update` | `fco.tenants.update` | tenant |  |  |  |

### Roles

| Permission | `fco.viewer` | `fco.editor` | `fco.admin` |
| ---------- | :---: | :---: | :---: |
| `fco.projects.create` |  | ✓ | ✓ |
| `fco.projects.delete` |  |  | ✓ |
| `fco.projects.get` | ✓ | ✓ | ✓ |
| `fco.projects.update` |  | ✓ | ✓ |
| `fco.tenants.get` | ✓ | ✓ | ✓ |
| `fco.tenants.update` |  | ✓ | ✓ |

## mvm

Group prefix `mvm`, e.g. `<tenant>_mvm-all-all-view`.

### Methods

| Service | Method | Permission | Scope | Context | Visible from below | Deferred check |
| ------- | ------ | ---------- | ----- | ------- | :----------------: | :------------: |
| `fits.api.mvm.v1.ContactService` | `Create` | `mvm.contacts.create` | tenant |  |  |  |
| `fits.api.mvm.v1.ContactService` | `List` | `mvm.contacts.list` | tenant |  | ✓ |  |
| `fits.api.mvm.v1.ContactService` | `Update` | `mvm.contacts.update` | tenant |  |  |  |
| `fits.api.mvm.v1.DomainService` | `List` | `mvm.domains.list` | tenant |  | ✓ |  |
| `fits.api.mvm.v1.LDAPService` | `List` | `mvm.ldap.list` | tenant |  | ✓ |  |
| `fits.api.mvm.v1.MVMService` | `AddDisks` | `mvm.disks.add` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `AddIPAddress` | `mvm.ips.add` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `AddSnapshot` | `mvm.snapshots.add` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `Create` | `mvm.vms.create` | project |  |  |  |
| `fits.api.mvm.v1.MVMService` | `Delete` | `mvm.vms.delete` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `DeleteDisk` | `mvm.disks.delete` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `DeleteIPAddress` | `mvm.ips.delete` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `DeleteSnapshot` | `mvm.snapshots.delete` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `Get` | `mvm.vms.get` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `List` | `mvm.vms.list` | project |  | ✓ |  |
| `fits.api.mvm.v1.MVMService` | `Move` | `mvm.vms.move` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `MoveIPAddress` | `mvm.ips.move` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `Reinstall` | `mvm.vms.reinstall` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `Restart` | `mvm.vms.restart` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `Update` | `mvm.vms.update` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `UpdateDisk` | `mvm.disks.update` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `UpdateServiceClass` | `mvm.vms.update` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `ValidateAddDisks` | `mvm.disks.add` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `ValidateCreate` | `mvm.vms.create` | project |  |  |  |
| `fits.api.mvm.v1.MVMService` | `ValidateReinstall` | `mvm.vms.reinstall` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `ValidateUpdate` | `mvm.vms.update` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `ValidateUpdateDisk` | `mvm.disks.update` | resource |  |  |  |
| `fits.api.mvm.v1.MVMService` | `ValidateUpdateServiceClass` | `mvm.vms.update` | resource |  |  |  |
| `fits.api.mvm.v1.OSService` | `List` | `mvm.os.list` | tenant |  | ✓ |  |
| `fits.api.mvm.v1.OnBehalfMVMService` | `Create` | `mvm.vms.create` | project | ON_BEHALF |  |  |
| `fits.api.mvm.v1.OnBehalfMVMService` | `Delete` | `mvm.vms.delete` | resource | ON_BEHALF |  |  |
| `fits.api.mvm.v1.OnBehalfMVMService` | `Get` | `mvm.vms.get` | resource | ON_BEHALF |  |  |
| `fits.api.mvm.v1.OnBehalfMVMService` | `List` | `mvm.vms.list` | project | ON_BEHALF |  |  |
| `fits.api.mvm.v1.VLANService` | `List` | `mvm.vlans.list` | tenant |  | ✓ |  |

### Roles

| Permission | `mvm.viewer` | `mvm.editor` | `mvm.admin` | `fco.viewer` | `fco.editor` | `fco.admin` |
| ---------- | :---: | :---: | :---: | :---: | :---: | :---: |
| `mvm.contacts.create` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.contacts.list` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `mvm.contacts.update` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.disks.add` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.disks.delete` |  |  | ✓ |  |  | ✓ |
| `mvm.disks.update` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.domains.list` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `mvm.ips.add` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.ips.delete` |  |  | ✓ |  |  | ✓ |
| `mvm.ips.move` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.ldap.list` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `mvm.os.list` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `mvm.snapshots.add` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.snapshots.delete` |  |  | ✓ |  |  | ✓ |
| `mvm.vlans.list` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `mvm.vms.create` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.vms.delete` |  |  | ✓ |  |  | ✓ |
| `mvm.vms.get` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `mvm.vms.list` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `mvm.vms.move` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.vms.reinstall` |  |  | ✓ |  |  | ✓ |
| `mvm.vms.restart` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvm.vms.update` |  | ✓ | ✓ |  | ✓ | ✓ |

## mvmc

Group prefix `mvmc`, e.g. `<tenant>_mvmc-all-all-view`.

### Methods

| Service | Method | Permission | Scope | Context | Visible from below | Deferred check |
| ------- | ------ | ---------- | ----- | ------- | :----------------: | :------------: |
| `fits.api.mvmc.v1.MVMCService` | `Create` | `mvmc.hosts.create` | project |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `Delete` | `mvmc.hosts.delete` | resource |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `Get` | `mvmc.hosts.get` | resource |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `List` | `mvmc.hosts.list` | project |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `ValidateCreate` | `mvmc.hosts.create` | project |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `ValidateDelete` | `mvmc.hosts.delete` | resource |  |  |  |

### Roles

| Permission | `mvmc.viewer` | `mvmc.editor` | `mvmc.admin` | `fco.viewer` | `fco.editor` | `fco.admin` |
| ---------- | :---: | :---: | :---: | :---: | :---: | :---: |
| `mvmc.hosts.create` |  | ✓ | ✓ |  | ✓ | ✓ |
| `mvmc.hosts.delete` |  |  | ✓ |  |  | ✓ |
| `mvmc.hosts.get` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `mvmc.hosts.list` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |

## pcvm

Group prefix `pcvm`, e.g. `<tenant>_pcvm-all-all-view`.

### Methods

| Service | Method | Permission | Scope | Context | Visible from below | Deferred check |
| ------- | ------ | ---------- | ----- | ------- | :----------------: | :------------: |
| `fits.api.pcvm.v1.PublicCloudVMService` | `Create` | `pcvm.vms.create` | project |  |  |  |
| `fits.api.pcvm.v1.PublicCloudVMService` | `Delete` | `pcvm.vms.delete` | resource |  |  |  |
| `fits.api.pcvm.v1.PublicCloudVMService` | `Get` | `pcvm.vms.get` | resource |  |  |  |
| `fits.api.pcvm.v1.PublicCloudVMService` | `List` | `pcvm.vms.list` | project |  | ✓ |  |
| `fits.api.pcvm.v1.PublicCloudVMService` | `Update` | `pcvm.vms.update` | resource |  |  |  |
| `fits.api.pcvm.v1.PublicCloudVMService` | `ValidateCreate` | `pcvm.vms.create` | project |  |  |  |
| `fits.api.pcvm.v1.PublicCloudVMService` | `ValidateUpdate` | `pcvm.vms.update` | resource |  |  |  |

### Roles

| Permission | `pcvm.viewer` | `pcvm.editor` | `pcvm.admin` | `fco.viewer` | `fco.editor` | `fco.admin` |
| ---------- | :---: | :---: | :---: | :---: | :---: | :---: |
| `pcvm.vms.create` |  | ✓ | ✓ |  | ✓ | ✓ |
| `pcvm.vms.delete` |  |  | ✓ |  |  | ✓ |
| `pcvm.vms.get` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `pcvm.vms.list` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `pcvm.vms.update` |  | ✓ | ✓ |  | ✓ | ✓ |

## tcnf

Group prefix `tcnf`, e.g. `<tenant>_tcnf-all-all-view`.

### Methods

| Service | Method | Permission | Scope | Context | Visible from below | Deferred check |
| ------- | ------ | ---------- | ----- | ------- | :----------------: | :------------: |
| `fits.api.v1.ProviderTenantConfigService` | `Create` | `tcnf.configs.create` | namespace | PROVIDER |  |  |
| `fits.api.v1.ProviderTenantConfigService` | `Delete` | `tcnf.configs.delete` | namespace | PROVIDER |  | ✓ |
| `fits.api.v1.ProviderTenantConfigService` | `Get` | `tcnf.configs.get` | namespace | PROVIDER |  | ✓ |
| `fits.api.v1.ProviderTenantConfigService` | `List` | `tcnf.configs.list` | tenant | PROVIDER | ✓ |  |
| `fits.api.v1.ProviderTenantConfigService` | `Update` | `tcnf.configs.update` | namespace | PROVIDER |  | ✓ |

### Roles

| Permission | `tcnf.viewer` | `tcnf.editor` | `tcnf.admin` | `fco.viewer` | `fco.editor` | `fco.admin` |
| ---------- | :---: | :---: | :---: | :---: | :---: | :---: |
| `tcnf.configs.create` |  | ✓ | ✓ |  | ✓ | ✓ |
| `tcnf.configs.delete` |  |  | ✓ |  |  | ✓ |
| `tcnf.configs.get` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `tcnf.configs.list` | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `tcnf.configs.update` |  | ✓ | ✓ |  | ✓ | ✓ |

## Public and self methods

Public methods need no authentication, self methods are callable by every authenticated user, the service only returns or changes the subjects of the caller.

| Service | Method | Scope |
| ------- | ------ | ----- |
| `fits.api.mvm.v1.LocationService` | `List` | self |
| `fits.api.mvm.v1.StageService` | `List` | self |
| `fits.api.v1.ApiKeyService` | `Create` | self |
| `fits.api.v1.ApiKeyService` | `Delete` | self |
| `fits.api.v1.ApiKeyService` | `Get` | self |
| `fits.api.v1.ApiKeyService` | `List` | self |
| `fits.api.v1.ApiKeyService` | `Revoke` | self |
| `fits.api.v1.HealthService` | `Get` | public |
| `fits.api.v1.MethodService` | `List` | public |
| `fits.api.v1.MethodService` | `TokenScopedList` | self |
| `fits.api.v1.ProjectService` | `List` | self |
| `fits.api.v1.TenantService` | `List` | self |
| `fits.api.v1.TokenService` | `Get` | self |
| `fits.api.v1.TokenService` | `List` | self |
| `fits.api.v1.TokenService` | `Revoke` | self |
| `fits.api.v1.VersionService` | `Get` | public |
| `grpc.reflection.v1.ServerReflection` | `ServerReflectionInfo` | public |
| `grpc.reflection.v1alpha.ServerReflection` | `ServerReflectionInfo` | public |
