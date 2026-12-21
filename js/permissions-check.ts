/**
 * The permission check of the api, the typescript counterpart of the go package github.com/fi-ts/api/go/permissions.
 *
 * Model: every method which is neither public nor self visible declares exactly one permission. A role binding grants
 * a role of the catalog on a scope path and everything below it. A request is allowed if a binding on the scope path of
 * the request or on one of its ancestors contains the permission of the method and the context of the binding matches
 * the context of the method. See ADR-0012 and doc/permissions.md.
 *
 * The semantics are identical to the go implementation, both run the test vectors of testdata/permission_check.json.
 * Change both implementations and the vectors together.
 *
 * Request paths are built with the builders (tenantPath, projectPath, resourcePath, configPath), they validate every
 * segment and throw instead of returning a path. Building the path of a resource needs the project the resource really
 * belongs to, not the project field of a request.
 */
import { RoleContext, Scope } from "./fits/api/v1/common_pb.js";
import { methods as generatedMethods, roles as generatedRoles, type MethodPermissions } from "./permissions.js";

/** AllTenants is the tenant segment of on-behalf bindings which apply to all tenants. */
export const AllTenants = "*";

// The segment rules must stay identical to is_scope_path in predefined_rules.proto and to the go implementation.
const tenantRegex = /^[a-z0-9][a-z0-9.@-]{0,126}[a-z0-9]$/;
const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const appRegex = /^[a-z]+$/;
const namespaceRegex = /^[a-z]{1,8}$/;
const keyRegex = /^[a-zA-Z0-9]{1,31}$/;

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
export function kind(path: Path): Scope {
  if (path.key !== undefined) return Scope.NAMESPACE;
  if (path.resource !== undefined) return Scope.RESOURCE;
  if (path.project !== undefined) return Scope.PROJECT;
  return Scope.TENANT;
}

function segments(path: Path): string[] {
  const result = ["tenants", path.tenant];
  if (path.key !== undefined) {
    result.push("namespaces", path.namespace as string, "configs", path.key);
  } else if (path.project !== undefined) {
    result.push("projects", path.project);
    if (path.resource !== undefined) {
      result.push(path.app as string, path.resource);
    }
  }
  return result;
}

/** formatPath returns the scope path in canonical form. */
export function formatPath(path: Path): string {
  return segments(path).join("/");
}

function checkTenant(tenant: string, wildcard: boolean): void {
  if (tenant === AllTenants) {
    if (wildcard) return;
    throw new Error("tenant must not be *");
  }
  if (!tenantRegex.test(tenant)) throw new Error(`invalid tenant "${tenant}"`);
}

function checkProject(project: string): void {
  if (!uuidRegex.test(project)) throw new Error(`invalid project uuid "${project}", it must be a lowercase uuid`);
}

/** tenantPath returns the scope path of a tenant, e.g. "tenants/abc". Throws if a segment is invalid. */
export function tenantPath(tenant: string): string {
  checkTenant(tenant, false);
  return formatPath({ tenant });
}

/** projectPath returns the scope path of a project, e.g. "tenants/abc/projects/<uuid>". Throws if a segment is invalid. */
export function projectPath(tenant: string, project: string): string {
  checkTenant(tenant, false);
  checkProject(project);
  return formatPath({ tenant, project });
}

/**
 * resourcePath returns the scope path of a resource in a project, e.g. "tenants/abc/projects/<uuid>/mvm/<uuid>".
 * The app is the first segment of the permission of the method. Throws if a segment is invalid.
 */
export function resourcePath(tenant: string, project: string, app: string, resource: string): string {
  checkTenant(tenant, false);
  checkProject(project);
  if (!appRegex.test(app)) throw new Error(`invalid app "${app}"`);
  if (!uuidRegex.test(resource)) throw new Error(`invalid resource uuid "${resource}", it must be a lowercase uuid`);
  return formatPath({ tenant, project, app, resource });
}

/** configPath returns the scope path of a tenant config, e.g. "tenants/abc/namespaces/fce/configs/settings". Throws if a segment is invalid. */
export function configPath(tenant: string, namespace: string, key: string): string {
  checkTenant(tenant, false);
  if (!namespaceRegex.test(namespace)) throw new Error(`invalid namespace "${namespace}"`);
  if (!keyRegex.test(key)) throw new Error(`invalid key "${key}"`);
  return formatPath({ tenant, namespace, key });
}

/**
 * parseScope parses a scope path of a binding, grant or request and validates every segment.
 * The asterisk is accepted as tenant segment, request paths must not contain it. Throws if the path is invalid.
 */
export function parseScope(path: string): Path {
  // empty segments stand in for missing ones, they never pass the segment rules
  const [first = "", tenant = "", ...rest] = path.split("/");
  const at = (i: number) => rest[i] ?? "";
  if (first !== "tenants" || path.split("/").length < 2) {
    throw new Error(`invalid scope path "${path}": must start with tenants/<tenant>`);
  }
  checkTenant(tenant, true);

  const result: Path = { tenant };

  if (rest.length === 0) {
    return result;
  }
  if (rest.length >= 2 && at(0) === "projects") {
    checkProject(at(1));
    result.project = at(1);
    if (rest.length === 2) return result;
    if (rest.length === 4) {
      if (!appRegex.test(at(2)) || !uuidRegex.test(at(3))) {
        throw new Error(`invalid scope path "${path}": invalid resource`);
      }
      result.app = at(2);
      result.resource = at(3);
      return result;
    }
    throw new Error(`invalid scope path "${path}"`);
  }
  if (rest.length === 4 && at(0) === "namespaces" && at(2) === "configs") {
    if (!namespaceRegex.test(at(1)) || !keyRegex.test(at(3))) {
      throw new Error(`invalid scope path "${path}": invalid namespace or key`);
    }
    result.namespace = at(1);
    result.key = at(3);
    return result;
  }
  throw new Error(`invalid scope path "${path}"`);
}

function tryParse(path: string, request: boolean): Path | undefined {
  try {
    const parsed = parseScope(path);
    if (request && parsed.tenant === AllTenants) return undefined;
    return parsed;
  } catch {
    return undefined;
  }
}

function isPrefix(prefix: string[], full: string[], prefixWildcard: boolean, fullWildcard: boolean): boolean {
  if (prefix.length === 0 || prefix.length > full.length) return false;
  for (let i = 0; i < prefix.length; i++) {
    if (prefix[i] === full[i]) continue;
    if (i === 1 && ((prefixWildcard && prefix[i] === AllTenants) || (fullWildcard && full[i] === AllTenants))) continue;
    return false;
  }
  return true;
}

/**
 * covers reports whether a binding or grant on bindingScope applies to requestPath: the scope is equal to the path
 * or an ancestor of it, compared segment by segment ("tenants/ab" does not cover "tenants/abc").
 * An asterisk as tenant segment of the scope matches any tenant, but only for on-behalf bindings.
 * Invalid paths are never covered.
 */
export function covers(bindingScope: string, bindingContext: RoleContext, requestPath: string): boolean {
  const binding = tryParse(bindingScope, false);
  const request = tryParse(requestPath, true);
  if (!binding || !request) return false;
  if (binding.tenant === AllTenants && bindingContext !== RoleContext.ON_BEHALF) return false;
  return isPrefix(segments(binding), segments(request), true, false);
}

/**
 * coversFromBelow reports whether a binding or grant on bindingScope is equal to requestPath or below it,
 * e.g. a binding on a project is below the tenant of the project. It is the rule of methods marked visible_from_below.
 * The rules for the asterisk are the ones of covers.
 */
export function coversFromBelow(bindingScope: string, bindingContext: RoleContext, requestPath: string): boolean {
  const binding = tryParse(bindingScope, false);
  const request = tryParse(requestPath, true);
  if (!binding || !request) return false;
  if (binding.tenant === AllTenants && bindingContext !== RoleContext.ON_BEHALF) return false;
  return isPrefix(segments(request), segments(binding), false, true);
}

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
export function contextMatches(
  bindingContext: RoleContext,
  grantedBy: string | undefined,
  methodContext: RoleContext,
  providerTenant: string | undefined,
  visibleFromBelow: boolean,
): boolean {
  switch (methodContext) {
    case RoleContext.ON_BEHALF:
      return bindingContext === RoleContext.ON_BEHALF;
    case RoleContext.PROVIDER:
      if (bindingContext !== RoleContext.PROVIDER && bindingContext !== RoleContext.ON_BEHALF) return false;
      return !grantedBy || grantedBy === providerTenant;
    default:
      return bindingContext !== RoleContext.ON_BEHALF || visibleFromBelow;
  }
}

/** grantsFor resolves the bindings with the role catalog, one grant per binding. Bindings with an unknown role grant nothing. */
export function grantsFor(bindings: Binding[], roles: Record<string, string[]> = generatedRoles): Grant[] {
  const grants: Grant[] = [];
  for (const binding of bindings) {
    const permissions = has(roles, binding.role) ? roles[binding.role] : undefined;
    if (!permissions) continue;
    grants.push({ scope: binding.scope, permissions: [...permissions], context: binding.context });
  }
  return grants;
}

function has<T>(record: Record<string, T>, key: string): boolean {
  return Object.prototype.hasOwnProperty.call(record, key);
}

function wildcardWithoutOnBehalf(grant: Grant): boolean {
  const parsed = tryParse(grant.scope, false);
  return !parsed || (parsed.tenant === AllTenants && grant.context !== RoleContext.ON_BEHALF);
}

function overlap(a: string, b: string): string | undefined {
  const pa = tryParse(a, false);
  const pb = tryParse(b, false);
  if (!pa || !pb) return undefined;
  const sa = segments(pa);
  const sb = segments(pb);
  if (isPrefix(sa, sb, true, false)) return b;
  if (isPrefix(sb, sa, true, false)) return a;
  return undefined;
}

/**
 * intersect returns the grants which are allowed by both grants and restrictions, it is used for scoped api keys.
 * Where a grant and a restriction overlap, the result has the deeper scope and the permissions both contain.
 * Grant and restriction must have the same context. The permissions are concrete, globs are not supported.
 *
 * The result is empty if nothing overlaps. The caller must then reject the request,
 * a scoped api key never falls back to the grants of the user.
 */
export function intersect(grants: Grant[], restrictions: Grant[]): Grant[] {
  const result: Grant[] = [];
  for (const grant of grants) {
    for (const restriction of restrictions) {
      if (grant.context !== restriction.context) continue;
      if (wildcardWithoutOnBehalf(grant) || wildcardWithoutOnBehalf(restriction)) continue;
      const scope = overlap(grant.scope, restriction.scope);
      if (scope === undefined) continue;
      const permissions = grant.permissions.filter((permission) => restriction.permissions.includes(permission));
      if (permissions.length === 0) continue;
      result.push({ scope, permissions, context: grant.context });
    }
  }
  return result;
}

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
export function allowed(
  grants: Grant[],
  method: string,
  requestPath: string,
  methods: Record<string, MethodPermissions> = generatedMethods,
): boolean {
  const info = has(methods, method) ? methods[method] : undefined;
  if (!info) return false;
  if (info.visibility === "public" || info.visibility === "self") return true;
  if (info.permission === undefined || info.scope === undefined) return false;

  const path = tryParse(requestPath, true);
  if (!path) return false;

  let visibleFromBelow = info.visibleFromBelow === true;
  const pathKind = kind(path);
  if (pathKind === info.scope) {
    // the scope of the method is the kind of the path
  } else if (info.deferredCheck === true && pathKind === Scope.TENANT) {
    visibleFromBelow = true;
  } else {
    return false;
  }

  if (pathKind === Scope.RESOURCE && path.app !== info.permission.split(".")[0]) return false;

  const methodContext = info.roleContext ?? RoleContext.UNSPECIFIED;
  for (const grant of grants) {
    if (!grant.permissions.includes(info.permission)) continue;
    if (!contextMatches(grant.context, undefined, methodContext, undefined, visibleFromBelow)) continue;
    if (covers(grant.scope, grant.context, requestPath)) return true;
    if (visibleFromBelow && coversFromBelow(grant.scope, grant.context, requestPath)) return true;
  }
  return false;
}
