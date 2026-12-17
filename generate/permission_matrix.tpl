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

{{- range $p := . }}

## {{ $p.Name }}{{ if ne $p.Name "core" }} (`{{ $p.Enum }}`){{ end }}

Group prefix `{{ $p.Prefix }}`, e.g. `<tenant>_{{ $p.Prefix }}-all-all-view`.

| Service | Method | Scope | Admin | Editor | Viewer | Guest | Context | Resource |
| ------- | ------ | ----- | :---: | :----: | :----: | :---: | ------- | -------- |
{{- range $r := $p.Rows }}
| `{{ $r.Service }}` | `{{ $r.Method }}` | {{ $r.Scope }} | {{ if $r.Admin }}✓{{ end }} | {{ if $r.Editor }}✓{{ end }} | {{ if $r.Viewer }}✓{{ end }} | {{ if $r.Guest }}✓{{ end }} | {{ $r.Context }} | {{ $r.Resource }} |
{{- end }}
{{- end }}
