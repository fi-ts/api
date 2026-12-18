/**
 * The permission check of the api, the typescript counterpart of the go package github.com/fi-ts/api/go/permissions.
 *
 * Model: every method which is neither public nor self visible declares exactly one permission. A role binding grants
 * a role of the catalog on a scope path and everything below it. A request is allowed if a binding on the scope path of
 * the request or on one of its ancestors contains the permission of the method and the context of the binding matches
 * the context of the method. See ADR-0004 and doc/permissions.md.
 *
 * The semantics are identical to the go implementation, both run the test vectors of testdata/permission_check.json.
 * Change both implementations and the vectors together.
 *
 * Request paths are built with the builders (tenantPath, projectPath, resourcePath, configPath), they validate every
 * segment and throw instead of returning a path. Building the path of a resource needs the project the resource really
 * belongs to, not the project field of a request.
 */
import { RoleContext, Scope } from "./fits/api/v1/common_pb.js";
import { type MethodPermissions } from "./permissions.js";
/** AllTenants is the tenant segment of on-behalf bindings which apply to all tenants. */
export declare const AllTenants = "*";
/** A binding is a role on a scope path, the scope path of a request is checked against it. */
export interface Binding {
    role: string;
    scope: string;
    context: RoleContext;
    /** grantedBy is the tenant of the group which granted the binding, only bindings have it */
    grantedBy?: string;
}
/** A grant is a set of concrete permissions on a scope path, the result of resolving a binding. */
export interface Grant {
    scope: string;
    permissions: string[];
    context: RoleContext;
}
/** A parsed scope path, only the fields of the form of the path are set. */
export interface Path {
    tenant: string;
    project?: string;
    app?: string;
    resource?: string;
    namespace?: string;
    key?: string;
}
/** kind returns the scope the path has. */
export declare function kind(path: Path): Scope;
/** formatPath returns the scope path in canonical form. */
export declare function formatPath(path: Path): string;
/** tenantPath returns the scope path of a tenant, e.g. "tenants/abc". Throws if a segment is invalid. */
export declare function tenantPath(tenant: string): string;
/** projectPath returns the scope path of a project, e.g. "tenants/abc/projects/<uuid>". Throws if a segment is invalid. */
export declare function projectPath(tenant: string, project: string): string;
/**
 * resourcePath returns the scope path of a resource in a project, e.g. "tenants/abc/projects/<uuid>/mvm/<uuid>".
 * The app is the first segment of the permission of the method. Throws if a segment is invalid.
 */
export declare function resourcePath(tenant: string, project: string, app: string, resource: string): string;
/** configPath returns the scope path of a tenant config, e.g. "tenants/abc/namespaces/fce/configs/settings". Throws if a segment is invalid. */
export declare function configPath(tenant: string, namespace: string, key: string): string;
/**
 * parseScope parses a scope path of a binding, grant or request and validates every segment.
 * The asterisk is accepted as tenant segment, request paths must not contain it. Throws if the path is invalid.
 */
export declare function parseScope(path: string): Path;
/**
 * covers reports whether a binding or grant on bindingScope applies to requestPath: the scope is equal to the path
 * or an ancestor of it, compared segment by segment ("tenants/ab" does not cover "tenants/abc").
 * An asterisk as tenant segment of the scope matches any tenant, but only for on-behalf bindings.
 * Invalid paths are never covered.
 */
export declare function covers(bindingScope: string, bindingContext: RoleContext, requestPath: string): boolean;
/**
 * coversFromBelow reports whether a binding or grant on bindingScope is equal to requestPath or below it,
 * e.g. a binding on a project is below the tenant of the project. It is the rule of methods marked visible_from_below.
 * The rules for the asterisk are the ones of covers.
 */
export declare function coversFromBelow(bindingScope: string, bindingContext: RoleContext, requestPath: string): boolean;
/**
 * contextMatches reports whether a binding of bindingContext may be used for a method of methodContext:
 *
 * - method ON_BEHALF: only on-behalf bindings
 * - method PROVIDER: provider bindings, and on-behalf bindings granted by the provider tenant
 * - otherwise: every binding except on-behalf bindings, which only satisfy read methods marked visible_from_below,
 *   so operators can load the lookups of the target tenant
 *
 * grantedBy and providerTenant are only compared if grantedBy is known, grants do not carry it.
 */
export declare function contextMatches(bindingContext: RoleContext, grantedBy: string | undefined, methodContext: RoleContext, providerTenant: string | undefined, visibleFromBelow: boolean): boolean;
/** grantsFor resolves the bindings with the role catalog, one grant per binding. Bindings with an unknown role grant nothing. */
export declare function grantsFor(bindings: Binding[], roles?: Record<string, string[]>): Grant[];
/**
 * intersect returns the grants which are allowed by both grants and restrictions, it is used for scoped api keys.
 * Where a grant and a restriction overlap, the result has the deeper scope and the permissions both contain.
 * Grant and restriction must have the same context. The permissions are concrete, globs are not supported.
 *
 * The result is empty if nothing overlaps. The caller must then reject the request,
 * a scoped api key never falls back to the grants of the user.
 */
export declare function intersect(grants: Grant[], restrictions: Grant[]): Grant[];
/**
 * allowed is the check of the api server and the console: it reports whether the grants allow the method on the scope path.
 *
 * - public and self methods need no grant and are always allowed here
 * - unknown methods, invalid paths and paths of another kind than the method's scope are denied
 * - a grant allows if it contains the permission, covers the path (for methods which are visible from below also
 *   if the grant is below the path) and the context of the grant matches the context of the method
 * - for methods with a deferred check a tenant path is accepted before the resource is loaded,
 *   the grants are then checked like for a method which is visible from below
 */
export declare function allowed(grants: Grant[], method: string, requestPath: string, methods?: Record<string, MethodPermissions>): boolean;
