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

{{- range $app := .Apps }}

## {{ $app.Name }}

{{ if $app.Groups }}Group prefix {{ range $i, $g := $app.Groups }}{{ if $i }}, {{ end }}`{{ $g }}`{{ end }}, e.g. `<tenant>_{{ index $app.Groups 0 }}-all-all-view`.{{ end }}

### Methods

| Service | Method | Permission | Scope | Context | Visible from below | Deferred check |
| ------- | ------ | ---------- | ----- | ------- | :----------------: | :------------: |
{{- range $m := $app.Methods }}
| `{{ $m.Service }}` | `{{ $m.Method }}` | `{{ $m.Permission }}` | {{ $m.Scope }} | {{ $m.Context }} | {{ if $m.VisibleFromBelow }}✓{{ end }} | {{ if $m.DeferredCheck }}✓{{ end }} |
{{- end }}

### Roles

| Permission |{{ range $r := $app.Roles }} `{{ $r }}` |{{ end }}
| ---------- |{{ range $r := $app.Roles }} :---: |{{ end }}
{{- range $p := $app.Permissions }}
| `{{ $p.Permission }}` |{{ range $has := $p.Roles }} {{ if $has }}✓{{ end }} |{{ end }}
{{- end }}
{{- end }}

## Public and self methods

Public methods need no authentication, self methods are callable by every authenticated user, the service only returns or changes the subjects of the caller.

| Service | Method | Scope |
| ------- | ------ | ----- |
{{- range $m := .Scopeless }}
| `{{ $m.Service }}` | `{{ $m.Method }}` | {{ $m.Scope }} |
{{- end }}
