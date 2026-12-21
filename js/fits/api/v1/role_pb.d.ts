import type { GenFile, GenMessage } from "@bufbuild/protobuf/codegenv2";
import type { RoleContext } from "./common_pb.js";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file fits/api/v1/role.proto.
 */
export declare const file_fits_api_v1_role: GenFile;
/**
 * RoleBinding grants a role of the role catalog (roles.yaml) on a scope path and everything below it.
 *
 * Bindings are computed by the api server from the groups of the identity provider at login,
 * they are never managed through the API. See ADR-0012 (permission model) for the group to binding mapping.
 *
 * A scope path is built from the segments
 *
 * 	tenants/<tenant>
 * 	tenants/<tenant>/projects/<project uuid>
 * 	tenants/<tenant>/projects/<project uuid>/<app>/<resource uuid>
 * 	tenants/<tenant>/namespaces/<namespace>/configs/<key>
 *
 * A binding on a path applies to this path and to all paths below it. All segments are lowercase,
 * uuids are lowercase. The asterisk (*) is only allowed as the tenant segment of an on-behalf binding.
 *
 * @generated from message fits.api.v1.RoleBinding
 */
export type RoleBinding = Message<"fits.api.v1.RoleBinding"> & {
    /**
     * Role of the catalog, e.g. "mvm.admin". The role must exist in the catalog of the api version in use.
     *
     * @generated from field: string role = 1;
     */
    role: string;
    /**
     * Scope path the role applies to, e.g. "tenants/abc/projects/<uuid>".
     * For on-behalf bindings the path starts at the target tenant ("tenants/ftap", or "tenants/*" for all tenants).
     *
     * @generated from field: string scope = 2;
     */
    scope: string;
    /**
     * Context the binding was granted in:
     *   ROLE_CONTEXT_UNSPECIFIED  plain binding of the user's own tenant
     *   ROLE_CONTEXT_PROVIDER     binding of a group of the provider tenant on its own tenant
     *   ROLE_CONTEXT_ON_BEHALF    binding of a provider tenant group for another tenant ("<target>#..." in the group)
     *
     * @generated from field: fits.api.v1.RoleContext context = 3;
     */
    context: RoleContext;
    /**
     * GrantedBy is the tenant of the group that granted the binding.
     * It equals the tenant of the scope, except for on-behalf bindings where it is the provider tenant.
     * It is used for audit and to tell provider operators from customers.
     *
     * @generated from field: string granted_by = 4;
     */
    grantedBy: string;
};
/**
 * Describes the message fits.api.v1.RoleBinding.
 * Use `create(RoleBindingSchema)` to create a new message.
 */
export declare const RoleBindingSchema: GenMessage<RoleBinding>;
/**
 * Grant is a set of concrete permissions on a scope path and everything below it, in a context.
 * Grants are the result of resolving role bindings with the role catalog,
 * scoped api keys use them to restrict what the key may do.
 *
 * @generated from message fits.api.v1.Grant
 */
export type Grant = Message<"fits.api.v1.Grant"> & {
    /**
     * Scope path the permissions apply to, see RoleBinding.
     *
     * @generated from field: string scope = 1;
     */
    scope: string;
    /**
     * Permissions are concrete permissions in the form "<app>.<resource>.<verb>", e.g. "mvm.vms.get". Globs are not allowed.
     *
     * @generated from field: repeated string permissions = 2;
     */
    permissions: string[];
    /**
     * Context of the binding the grant was derived from, the console needs it to tell on-behalf actions apart.
     *
     * @generated from field: fits.api.v1.RoleContext context = 3;
     */
    context: RoleContext;
};
/**
 * Describes the message fits.api.v1.Grant.
 * Use `create(GrantSchema)` to create a new message.
 */
export declare const GrantSchema: GenMessage<Grant>;
