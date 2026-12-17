<!-- Code generated generate.go from the method options of the protos. DO NOT EDIT. -->

# Permission matrix

Which role may call which method, generated from the method options (`tenant_roles`, `project_roles`, `resource_roles`, `visibility`, `role_context`) and the service options (`product`, `resource_type`).

## How to read the matrix

The **scope** of a method decides on which subject a role is needed:

| Scope      | Subject of the request                           | Roles that count                                                                                   |
| ---------- | ------------------------------------------------ | -------------------------------------------------------------------------------------------------- |
| `public`   | none, no token needed                            | -                                                                                                  |
| `self`     | the token owner, the service checks the subjects | any authenticated user                                                                             |
| `tenant`   | the `tenant` of the request                      | core tenant role, tenant scoped product role of the method's product                               |
| `project`  | the `project_uuid` of the request                | core project role, core tenant role (on all projects of the tenant), product role of the method's product (project scoped, or tenant scoped on all projects of the tenant) |
| `resource` | the resource (`uuid` or `id`) of the request     | resource role on the resource, and the roles of the project (or tenant) the resource belongs to as for `project` |

A ✓ in the role columns means the method allows that role of its scope:

- **Admin / Editor / Viewer**: the role of the scope, e.g. a project admin for a project scoped method. Product roles map 1:1 (product admin to admin, ...), but only for methods of their own product. Core roles imply all products.
- **Guest**: core guest roles are given to users who only hold product or resource roles, to navigate their tenant and projects.
  For methods of a product a guest role only counts where the user holds a role of that product (a product role, or a resource role on a resource of the product, in the project respectively in the tenant or any of its projects). List results of guests are filtered to the resources they hold a role on.
- **Context**: `PROVIDER` methods are meant for the provider tenant, `ON_BEHALF` methods are only granted by roles of exactly this context.

## core

Group prefix `fco`, e.g. `<tenant>_fco-all-all-view`.

| Service | Method | Scope | Admin | Editor | Viewer | Guest | Context | Resource |
| ------- | ------ | ----- | :---: | :----: | :----: | :---: | ------- | -------- |
| `fits.api.v1.ApiKeyService` | `Create` | self |  |  |  |  |  |  |
| `fits.api.v1.ApiKeyService` | `Delete` | self |  |  |  |  |  |  |
| `fits.api.v1.ApiKeyService` | `Get` | self |  |  |  |  |  |  |
| `fits.api.v1.ApiKeyService` | `List` | self |  |  |  |  |  |  |
| `fits.api.v1.ApiKeyService` | `Revoke` | self |  |  |  |  |  |  |
| `fits.api.v1.HealthService` | `Get` | public |  |  |  |  |  |  |
| `fits.api.v1.MethodService` | `List` | public |  |  |  |  |  |  |
| `fits.api.v1.MethodService` | `TokenScopedList` | self |  |  |  |  |  |  |
| `fits.api.v1.ProjectService` | `Create` | tenant | ✓ | ✓ |  |  |  |  |
| `fits.api.v1.ProjectService` | `Delete` | project | ✓ |  |  |  |  |  |
| `fits.api.v1.ProjectService` | `Get` | project | ✓ | ✓ | ✓ |  |  |  |
| `fits.api.v1.ProjectService` | `List` | self |  |  |  |  |  |  |
| `fits.api.v1.ProjectService` | `Update` | project | ✓ | ✓ |  |  |  |  |
| `fits.api.v1.ProviderTenantConfigService` | `Create` | tenant | ✓ | ✓ |  |  | PROVIDER | TENANT_CONFIG |
| `fits.api.v1.ProviderTenantConfigService` | `Delete` | resource | ✓ |  |  |  | PROVIDER | TENANT_CONFIG |
| `fits.api.v1.ProviderTenantConfigService` | `Get` | resource | ✓ | ✓ | ✓ |  | PROVIDER | TENANT_CONFIG |
| `fits.api.v1.ProviderTenantConfigService` | `List` | tenant | ✓ | ✓ | ✓ | ✓ | PROVIDER | TENANT_CONFIG |
| `fits.api.v1.ProviderTenantConfigService` | `Update` | resource | ✓ | ✓ |  |  | PROVIDER | TENANT_CONFIG |
| `fits.api.v1.TenantService` | `Get` | tenant | ✓ | ✓ | ✓ | ✓ |  |  |
| `fits.api.v1.TenantService` | `List` | self |  |  |  |  |  |  |
| `fits.api.v1.TenantService` | `Update` | tenant | ✓ | ✓ |  |  |  |  |
| `fits.api.v1.TokenService` | `Get` | self |  |  |  |  |  |  |
| `fits.api.v1.TokenService` | `List` | self |  |  |  |  |  |  |
| `fits.api.v1.TokenService` | `Revoke` | self |  |  |  |  |  |  |
| `fits.api.v1.VersionService` | `Get` | public |  |  |  |  |  |  |
| `grpc.reflection.v1.ServerReflection` | `ServerReflectionInfo` | public |  |  |  |  |  |  |
| `grpc.reflection.v1alpha.ServerReflection` | `ServerReflectionInfo` | public |  |  |  |  |  |  |

## mvm (`PRODUCT_MVM`)

Group prefix `mvm`, e.g. `<tenant>_mvm-all-all-view`.

| Service | Method | Scope | Admin | Editor | Viewer | Guest | Context | Resource |
| ------- | ------ | ----- | :---: | :----: | :----: | :---: | ------- | -------- |
| `fits.api.mvm.v1.ContactService` | `Create` | tenant | ✓ | ✓ |  |  |  |  |
| `fits.api.mvm.v1.ContactService` | `List` | tenant | ✓ | ✓ | ✓ | ✓ |  |  |
| `fits.api.mvm.v1.ContactService` | `Update` | tenant | ✓ | ✓ |  |  |  |  |
| `fits.api.mvm.v1.DomainService` | `List` | tenant | ✓ | ✓ | ✓ | ✓ |  |  |
| `fits.api.mvm.v1.LDAPService` | `List` | tenant | ✓ | ✓ | ✓ | ✓ |  |  |
| `fits.api.mvm.v1.LocationService` | `List` | self |  |  |  |  |  |  |
| `fits.api.mvm.v1.MVMService` | `AddDisks` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `AddIPAddress` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `AddSnapshot` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `Create` | project | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `Delete` | resource | ✓ |  |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `DeleteDisk` | resource | ✓ |  |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `DeleteIPAddress` | resource | ✓ |  |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `DeleteSnapshot` | resource | ✓ |  |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `Get` | resource | ✓ | ✓ | ✓ |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `List` | project | ✓ | ✓ | ✓ | ✓ |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `Move` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `MoveIPAddress` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `Reinstall` | resource | ✓ |  |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `Restart` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `Update` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `UpdateDisk` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `UpdateServiceClass` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `ValidateAddDisks` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `ValidateCreate` | project | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `ValidateReinstall` | resource | ✓ |  |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `ValidateUpdate` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `ValidateUpdateDisk` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.MVMService` | `ValidateUpdateServiceClass` | resource | ✓ | ✓ |  |  |  | MANAGED_VM |
| `fits.api.mvm.v1.OSService` | `List` | tenant | ✓ | ✓ | ✓ | ✓ |  |  |
| `fits.api.mvm.v1.OnBehalfMVMService` | `Create` | project | ✓ | ✓ |  |  | ON_BEHALF | MANAGED_VM |
| `fits.api.mvm.v1.OnBehalfMVMService` | `Delete` | resource | ✓ |  |  |  | ON_BEHALF | MANAGED_VM |
| `fits.api.mvm.v1.OnBehalfMVMService` | `Get` | resource | ✓ | ✓ | ✓ |  | ON_BEHALF | MANAGED_VM |
| `fits.api.mvm.v1.OnBehalfMVMService` | `List` | project | ✓ | ✓ | ✓ |  | ON_BEHALF | MANAGED_VM |
| `fits.api.mvm.v1.StageService` | `List` | self |  |  |  |  |  |  |
| `fits.api.mvm.v1.VLANService` | `List` | tenant | ✓ | ✓ | ✓ | ✓ |  |  |

## pcvm (`PRODUCT_PCVM`)

Group prefix `pcvm`, e.g. `<tenant>_pcvm-all-all-view`.

| Service | Method | Scope | Admin | Editor | Viewer | Guest | Context | Resource |
| ------- | ------ | ----- | :---: | :----: | :----: | :---: | ------- | -------- |
| `fits.api.pcvm.v1.PublicCloudVMService` | `Create` | project | ✓ | ✓ |  |  |  | PUBLIC_CLOUD_VM |
| `fits.api.pcvm.v1.PublicCloudVMService` | `Delete` | resource | ✓ | ✓ |  |  |  | PUBLIC_CLOUD_VM |
| `fits.api.pcvm.v1.PublicCloudVMService` | `Get` | resource | ✓ | ✓ | ✓ |  |  | PUBLIC_CLOUD_VM |
| `fits.api.pcvm.v1.PublicCloudVMService` | `List` | project | ✓ | ✓ | ✓ | ✓ |  | PUBLIC_CLOUD_VM |
| `fits.api.pcvm.v1.PublicCloudVMService` | `Update` | resource | ✓ | ✓ |  |  |  | PUBLIC_CLOUD_VM |
| `fits.api.pcvm.v1.PublicCloudVMService` | `ValidateCreate` | project | ✓ | ✓ |  |  |  | PUBLIC_CLOUD_VM |
| `fits.api.pcvm.v1.PublicCloudVMService` | `ValidateUpdate` | resource | ✓ | ✓ |  |  |  | PUBLIC_CLOUD_VM |

## mvmc (`PRODUCT_MVMC`)

Group prefix `mvmc`, e.g. `<tenant>_mvmc-all-all-view`.

| Service | Method | Scope | Admin | Editor | Viewer | Guest | Context | Resource |
| ------- | ------ | ----- | :---: | :----: | :----: | :---: | ------- | -------- |
| `fits.api.mvmc.v1.MVMCService` | `Create` | project | ✓ | ✓ |  |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `Delete` | project | ✓ |  |  |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `Get` | project | ✓ | ✓ | ✓ |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `List` | project | ✓ | ✓ | ✓ |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `ValidateCreate` | project | ✓ | ✓ |  |  |  |  |
| `fits.api.mvmc.v1.MVMCService` | `ValidateDelete` | project | ✓ |  |  |  |  |  |
