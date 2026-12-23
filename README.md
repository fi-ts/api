# fi-ts.io api

[![Release](https://github.com/fi-ts/api/actions/workflows/main.yml/badge.svg)](https://github.com/fi-ts/api/actions/workflows/main.yml) [![go.dev reference](https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white&style=flat-square)](https://pkg.go.dev/github.com/fi-ts/api) ![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/fi-ts/api) ![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/fi-ts/api) [![Go Report Card](https://goreportcard.com/badge/github.com/fi-ts/api)](https://goreportcard.com/report/github.com/fi-ts/api)

> [!IMPORTANT]
> Please note that this repository is still in alpha stage. We will make a special announcement when this repository becomes GA.

This is the API of fi-ts.io, defined in the `fits.api.v1` proto package.

## Usage examples

The API ships generated clients for Go, TypeScript and Python.

**Go** ([`go/client`](go/client)):

```go
import (
	"github.com/fi-ts/api/go/client"
	apiv1 "github.com/fi-ts/api/go/fits/api/v1"
)

c, err := client.New(&client.DialConfig{
	BaseURL: "https://api.fi-ts.io",
	Token:   token,
})
version, err := c.Apiv1().Version().Get(ctx, &apiv1.VersionServiceGetRequest{})
```

**TypeScript** ([`js/client.ts`](js/client.ts)):

In order to import this client locally (e.g.: for development purposes) you still need to run `make -C js generate-js` in order to create the transpiled js files.

```ts
import { newClient } from "@fi-ts/api/client";

const c = newClient({ baseUrl: "https://api.fi-ts.io", token });
const version = await c.apiv1().version().get({});
```

**Python** ([`python/fits/client`](python/fits/client)):

```python
from fits.api.v1 import version_pb2
from fits.client.client import Client

c = Client(baseurl="https://api.fi-ts.io")
version = c.apiv1().version().get(version_pb2.VersionServiceGetRequest())
```

## Conventions

Method options provide an intuitive and declarative way of providing annotations to service methods.
These are used for scoping api-methods, which are getting utilized for authentication, authorization and auditing (mainly in interceptors).

The permission model is described in [ADR-0012](https://github.com/fi-ts/fco-docs/blob/main/adr/adr-0012-Permission-Model.md): **role bindings on scope paths**.
Every method declares one permission, a static role catalog says which role contains which permission,
and a token carries bindings of roles to scope paths.

### Motivational Example

```proto
service ProjectService {
  // Returns the list of all accessible projects.
  rpc List(ProjectServiceListRequest) returns (ProjectServiceListResponse) {
    option (visibility) = VISIBILITY_SELF;
    option (auditing) = AUDITING_EXCLUDED;
  }
  // Returns the project with the specified UUID.
  rpc Get(ProjectServiceGetRequest) returns (ProjectServiceGetResponse) {
    option (permission) = "fco.projects.get";
    option (auditing) = AUDITING_EXCLUDED;
  }
  // Create a project
  rpc Create(ProjectServiceCreateRequest) returns (ProjectServiceCreateResponse) {
    option (permission) = "fco.projects.create";
    option (auditing) = AUDITING_INCLUDED;
  }
}

// ProjectServiceCreateRequest is the request payload to create a project
message ProjectServiceCreateRequest {
  // Tenant is the tenant of this project (the tenant login)
  string tenant = 1 [(buf.validate.field).string.(fits.api.v1.is_name) = true];
  // Name of this project, unique per tenant
  string name = 2 [(buf.validate.field).string.(fits.api.v1.is_name) = true];
  // Description of this project
  string description = 3 [(buf.validate.field).string.(fits.api.v1.is_description) = true];
  // Labels on the project
  Labels labels = 4;
}
```

In this example we can see the motivation behind the method options.

1. List: is visible to the authenticated user only (`VISIBILITY_SELF`) and is excluded from auditing
2. Get: needs the permission `fco.projects.get` on the project of the request, and is excluded from auditing
3. Create: needs the permission `fco.projects.create` on the tenant of the request, and is audited
4. The scope of a method is derived from its request: a request with a **project_uuid** is project scoped, a request with a **tenant** is tenant scoped

Further explanations are explained in the following.

### Auth

These options specify the authorization of the api-endpoint. Every method needs either a `visibility` or exactly one `permission`.

| Option               | Description                                                        | Values      | Explanation                                                                       |
| -------------------- | ------------------------------------------------------------------ | ----------- | --------------------------------------------------------------------------------- |
| `permission`         | Specifies the permission the method needs, `<app>.<resource>.<verb>` | e.g. `mvm.vms.get` | granted by the roles of the role catalog                                  |
| `visible_from_below` | A binding below the scope of the request also grants the method    | `true`      | read methods only (verb `get` or `list`), e.g. the lookups of a tenant           |
| `scope`              | Overrides the scope derived from the request                       | TENANT      | `tenants/<tenant>`                                                                |
|                      |                                                                    | PROJECT     | `tenants/<tenant>/projects/<project uuid>`                                        |
|                      |                                                                    | RESOURCE    | `tenants/<tenant>/projects/<project uuid>/<app>/<uuid>`                           |
|                      |                                                                    | NAMESPACE   | `tenants/<tenant>/namespaces/<namespace>/configs/<key>`                           |
| `deferred_check`     | The scope path is only known after the service loaded the resource | `true`      | the service checks the permission again against the loaded resource               |
| `visibility`         | Specifies the visibility of the api-endpoint                       | UNSPECIFIED |                                                                                   |
|                      |                                                                    | PUBLIC      | api-method is visible to public, a token is not needed                            |
|                      |                                                                    | SELF        | api-method is scoped to owner resources                                           |
| `role_context`       | Specifies the context in which the permission applies             | UNSPECIFIED | default, any context except on-behalf is accepted                                 |
|                      |                                                                    | PROVIDER    | the caller must be in the provider tenant                                         |
|                      |                                                                    | ON_BEHALF   | a provider user acts on behalf of another tenant                                  |

> [!IMPORTANT]
>
> Every operation needs exactly one of **permission** or **visibility**. Public and self methods have no permission.
> The `permission` of a method must belong to the app of its package: `mvm` in `fits.api.mvm.v1`, `pcvm` in `fits.api.pcvm.v1`,
> `mvmc` in `fits.api.mvmc.v1`, `fco` in `fits.api.v1` and `tcnf` for the `ProviderTenantConfigService`.
> The generator fails otherwise.

> [!CAUTION]
>
> The scope of a method is derived by the generator from the top-level fields of its request:
>
> | Request has                                      | Scope     |
> | ------------------------------------------------ | --------- |
> | `namespace` (and `tenant`)                       | NAMESPACE |
> | `uuid` or `id`, together with `project_uuid`     | RESOURCE  |
> | `project_uuid` (or the legacy `project`)         | PROJECT   |
> | `tenant`                                         | TENANT    |
>
> The generator fails if no scope can be derived or if the request is ambiguous (e.g. `uuid` and `id`).
> Requests which only wrap another request (`Validate*`, `OnBehalf*`) and requests which are authorized differently than their fields suggest
> (tenant configs addressed by `uuid`, with `deferred_check`) declare the scope with the `scope` option.
> The fields of the scope must be part of the request, possibly nested in the wrapped request.

> [!NOTE]
>
> `PROVIDER` may only be used in `*_provider.proto` files and `ON_BEHALF` only in `*_on_behalf.proto` files, e.g. `mvm_on_behalf.proto`.

### Permissions

A permission has the form `<app>.<resource>.<verb>`, all lowercase, e.g. `mvm.vms.get`.
The apps are `fco` (core platform), `mvm`, `pcvm`, `mvmc` and `tcnf` (tenant configs). Verbs are `get`, `list`, `create`, `update`, `delete`
and explicit special verbs such as `restart` or `reinstall`.

Several methods may share a permission: the `Validate*` methods need the permission of the action they validate,
and the methods of an `OnBehalf*` service the permission of the customer service (`mvm.vms.create` for both `MVMService/Create` and `OnBehalfMVMService/Create`).

### Role catalog

The role catalog [`roles.yaml`](roles.yaml) is the only place which defines what a role may do. Every app has exactly the roles
`viewer`, `editor` and `admin` (`mvm.viewer`, `mvm.editor`, `mvm.admin`, ...), the roles of `fco` include the roles of all products on the same level and `fco.admin` contains everything.
Entries of a role are permissions, globs (`mvm.*.get`, `*` matches exactly one segment, a `*` alone matches everything) and other roles.

The generator checks the catalog, resolves the includes and expands the globs, so the generated code only contains concrete permissions:

- it fails on unknown roles and permissions, include cycles, globs which match nothing and permissions which no role contains
- it fails if the permission of a method does not belong to the app of its proto package

The generated [permission matrix](doc/permissions.md) lists every method with its permission and scope per app, and which role contains which permission.

### Role bindings and scope paths

A token carries `RoleBinding`s: a role of the catalog on a scope path, with a context. A binding applies to its path and to everything below it.

```text
tenants/<tenant>
tenants/<tenant>/projects/<project uuid>
tenants/<tenant>/projects/<project uuid>/<app>/<resource uuid>
tenants/<tenant>/namespaces/<namespace>/configs/<key>
```

A request is allowed if a binding on the scope path of the request, or on one of its ancestors, contains the permission of the method,
and the context of the binding matches the context of the method:

| Method context | Accepted bindings                                                                                 |
| -------------- | ------------------------------------------------------------------------------------------------- |
| `ON_BEHALF`    | on-behalf bindings                                                                                |
| `PROVIDER`     | provider bindings, and on-behalf bindings granted by the provider tenant                          |
| unspecified    | all bindings except on-behalf bindings; on-behalf bindings are accepted for `visible_from_below` methods |

Realm role groups (`<tenant>_<app>-<first scope>-<second scope>-<role>`) are mapped to bindings by the api server at login:

| Group                                    | Binding                                                                   |
| ---------------------------------------- | ------------------------------------------------------------------------- |
| `abc_fco-all-all-admin`                  | `fco.admin` @ `tenants/abc`                                               |
| `abc_mvm-all-all-view`                   | `mvm.viewer` @ `tenants/abc`                                              |
| `abc_mvm-abc$staging-all-admin`          | `mvm.admin` @ `tenants/abc/projects/<staging>`                            |
| `abc_mvm-abc$staging-<uuid>-edit`        | `mvm.editor` @ `tenants/abc/projects/<staging>/mvm/<uuid>`                |
| `abc_tcnf-fce-settings-edit`             | `tcnf.editor` @ `tenants/abc/namespaces/fce/configs/settings`             |
| `fits_mvm-ftap#all-all-admin` (provider) | `mvm.admin` @ `tenants/ftap`, context `ON_BEHALF`, granted by `fits`      |
| `abc_foo-…` (unknown prefix)             | nothing                                                                   |

The asterisk is only allowed as the tenant segment of an on-behalf binding (`tenants/*`), for example for `fi-ts_tcnf-all#fce-settings-edit`.
The messages `RoleBinding` and `Grant` validate this: a path is checked segment by segment, `tenants/*foo` and uppercase uuids are invalid, `granted_by` is required.

### Methods visible from below

Read methods which only depend on the tenant, like the lookups needed to fill a form (`fits.api.mvm.v1.ContactService/List`, `fits.api.v1.TenantService/Get`),
declare `visible_from_below`: a binding anywhere below the tenant (e.g. on a project or a single VM) grants them, if its role contains the permission.
So the role `mvm.viewer` on one project lets the user load the contacts of the tenant, but `pcvm.viewer` does not.
`fco.tenants.get` is the navigation permission contained in the viewer role of every app, so everybody with a binding in a tenant can load the tenant.

### Permission check

The api server decides with the Go package `go/permissions` (`ServicePermissions.Allowed`, `GrantsFor`, `Intersect`, `Covers`, `ContextMatches`, path builders).
All rules are tested there, one test per rule, see [`check_test.go`](go/permissions/check_test.go).

The console uses a smaller TypeScript version, [`js/permissions-check.ts`](js/permissions-check.ts) with the generated tables in `js/permissions.ts`,
only to decide which actions it shows. It follows the same rules, so a rule that changes in Go has to be changed there too.
The server checks every request again, a difference can show a wrong button but never grants access.

The tests cover the concept with a small invented api. What a real role may do is configuration, see [`roles.yaml`](roles.yaml) and the [permission matrix](doc/permissions.md).

The api does not build the scope path of a request, this needs the Tenant API (project to tenant) and for resources the project the loaded resource really belongs to.
The path builders (`TenantPath`, `ProjectPath`, `ResourcePath`, `ConfigPath`) validate every segment and fail instead of returning a path, a request with an invalid path is denied.
See the package documentation of `go/permissions` for the contract with the api server.

`MethodService/TokenScopedList` returns the grants of the caller, each binding resolved with the catalog and intersected with the restrictions of a scoped api key, and the methods which need no scope.
Scoped api keys (`ApiKey.restrictions`) may only use what both their restrictions and the current bindings of the user allow, an empty intersection fails.

### Auditing

For traceability we require to store audit-logs.

| Option     | Description                              | Values      | Explanation              |
| ---------- | ---------------------------------------- | ----------- | ------------------------ |
| AUDITING\_ | Specifies if the api-endpoint is audited | UNSPECIFIED | DEFAULT: included        |
|            |                                          | INCLUDED    | operation is audited     |
|            |                                          | EXCLUDED    | operation is not audited |
