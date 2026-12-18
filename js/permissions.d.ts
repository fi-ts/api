import { RoleContext, Scope } from "./fits/api/v1/common_pb.js";
/**
 * MethodPermissions describes what a method requires, see the method options of the protos.
 */
export interface MethodPermissions {
    /** permission the method requires, "<app>.<resource>.<verb>"; public and self methods have none */
    permission?: string;
    /** kind of the scope path the method acts on; public and self methods have none */
    scope?: Scope;
    /** a grant below the scope of the request also grants the method */
    visibleFromBelow?: boolean;
    /** the scope path is only known after the service loaded the resource */
    deferredCheck?: boolean;
    /** context the permission applies in, only for provider and on-behalf methods */
    roleContext?: RoleContext;
    /** "public" or "self" for methods which need no permission */
    visibility?: "public" | "self";
    auditable: boolean;
}
/** methods maps the full method name, e.g. "/fits.api.mvm.v1.MVMService/Get", to what it requires. */
export declare const methods: Record<string, MethodPermissions>;
/** roles is the role catalog with includes and globs expanded: role to concrete permissions. */
export declare const roles: Record<string, string[]>;
/** apps maps the app of a group (<tenant>_<app>-...) to the app of the roles and permissions. */
export declare const apps: Record<string, string>;
/** permissions are all permissions declared on methods. */
export declare const permissions: string[];
/** services are all services of the api. */
export declare const services: string[];
