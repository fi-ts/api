import type { GenEnum, GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { Meta, ProjectRole, ResourceRoleAssignment, ResourceType, TenantRole } from "./common_pb.js";
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file fits/api/v1/token.proto.
 */
export declare const file_fits_api_v1_token: GenFile;
/**
 * Token generates a jwt authentication token to access the api
 *
 * There are two different types of tokens, api- and user- tokens
 *
 * A user token is used to authenticate end user requests for example from a cli.
 * The configured roles in a user token are expanded in the api server
 * based on the memberships in other projects and tenants based on the role granted there.
 * User tokens will never contain permissions.
 * Permissions are always derived from the tenant and project roles and memberships.
 *
 * The api token should be used to authenticate services.
 * In contrast to a user token, the api token permissions and roles apply as configured during the token create process.
 *
 * @generated from message fits.api.v1.Token
 */
export type Token = Message<"fits.api.v1.Token"> & {
    /**
     * Uuid of the jwt token, used to reference it by revoke
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * User who created this token
     *
     * @generated from field: string user = 2;
     */
    user: string;
    /**
     * Meta for this token
     *
     * @generated from field: fits.api.v1.Meta meta = 3;
     */
    meta?: Meta | undefined;
    /**
     * Description is a user given description of this token.
     *
     * @generated from field: string description = 4;
     */
    description: string;
    /**
     * Permissions is a list of service methods this token can be used for
     *
     * @generated from field: repeated fits.api.v1.PermissionsByVisibility permissions = 5;
     */
    permissions: PermissionsByVisibility[];
    /**
     * Expires gives the date in the future after which this token can not be used anymore
     *
     * @generated from field: google.protobuf.Timestamp expires = 6;
     */
    expires?: Timestamp | undefined;
    /**
     * IssuedAt gives the date when this token was created
     *
     * @generated from field: google.protobuf.Timestamp issued_at = 7;
     */
    issuedAt?: Timestamp | undefined;
    /**
     * TokenType describes the type of this token
     *
     * @generated from field: fits.api.v1.TokenType token_type = 8;
     */
    tokenType: TokenType;
    /**
     * ProjectRoles associates a project id with the corresponding role of the token owner
     *
     * @generated from field: map<string, fits.api.v1.ProjectRoleAssignment> project_roles = 9;
     */
    projectRoles: {
        [key: string]: ProjectRoleAssignment;
    };
    /**
     * TenantRoles associates a tenant id with the corresponding role of the token owner.
     *
     * @generated from field: map<string, fits.api.v1.TenantRoleAssignment> tenant_roles = 10;
     */
    tenantRoles: {
        [key: string]: TenantRoleAssignment;
    };
    /**
     * RawRoles are the normalized roles transmitted by the OIDC provider.
     *
     * @generated from field: repeated string raw_roles = 11;
     */
    rawRoles: string[];
    /**
     * Name is the display name of the user the token was issued for.
     *
     * @generated from field: string name = 12;
     */
    name: string;
    /**
     * Email is the email address of the user the token was issued for.
     *
     * @generated from field: string email = 13;
     */
    email: string;
    /**
     * FirstName is the given name of the user the token was issued for.
     *
     * @generated from field: string first_name = 14;
     */
    firstName: string;
    /**
     * LastName is the family name of the user the token was issued for.
     *
     * @generated from field: string last_name = 15;
     */
    lastName: string;
    /**
     * ResourceRoles lists each resource instance together with its assigned roles.
     *
     * @generated from field: repeated fits.api.v1.ResourceRoleAssignment resource_roles = 16;
     */
    resourceRoles: ResourceRoleAssignment[];
};
/**
 * Describes the message fits.api.v1.Token.
 * Use `create(TokenSchema)` to create a new message.
 */
export declare const TokenSchema: GenMessage<Token>;
/**
 * ProjectRoleAssignment is the project role of the token owner in a project,
 * optionally restricted to a resource type.
 *
 * @generated from message fits.api.v1.ProjectRoleAssignment
 */
export type ProjectRoleAssignment = Message<"fits.api.v1.ProjectRoleAssignment"> & {
    /**
     * Role that the user has in this project.
     *
     * @generated from field: fits.api.v1.ProjectRole role = 1;
     */
    role: ProjectRole;
    /**
     * ResourceType the role is restricted to. UNSPECIFIED means the role applies
     * to all resource types.
     *
     * @generated from field: fits.api.v1.ResourceType resource_type = 2;
     */
    resourceType: ResourceType;
};
/**
 * Describes the message fits.api.v1.ProjectRoleAssignment.
 * Use `create(ProjectRoleAssignmentSchema)` to create a new message.
 */
export declare const ProjectRoleAssignmentSchema: GenMessage<ProjectRoleAssignment>;
/**
 * TenantRoleAssignment is the tenant role of the token owner in a tenant,
 * optionally restricted to a resource type.
 *
 * @generated from message fits.api.v1.TenantRoleAssignment
 */
export type TenantRoleAssignment = Message<"fits.api.v1.TenantRoleAssignment"> & {
    /**
     * Role that the user has in this tenant.
     *
     * @generated from field: fits.api.v1.TenantRole role = 1;
     */
    role: TenantRole;
    /**
     * ResourceType the role is restricted to. UNSPECIFIED means the role applies
     * to all resource types.
     *
     * @generated from field: fits.api.v1.ResourceType resource_type = 2;
     */
    resourceType: ResourceType;
};
/**
 * Describes the message fits.api.v1.TenantRoleAssignment.
 * Use `create(TenantRoleAssignmentSchema)` to create a new message.
 */
export declare const TenantRoleAssignmentSchema: GenMessage<TenantRoleAssignment>;
/**
 * MethodPermission is a mapping from a subject/project to a service method
 *
 * @generated from message fits.api.v1.MethodPermission
 */
export type MethodPermission = Message<"fits.api.v1.MethodPermission"> & {
    /**
     * Subject maybe either the project or the tenant
     * for which the methods should be allowed
     *
     * asterisk (*) can be specified to match any subject
     * empty string ("") can be specified for requests that do not require a subject, e.g. partition list
     * otherwise either a projectid or a tenant login should be specified
     *
     * @generated from field: string subject = 1;
     */
    subject: string;
    /**
     * Methods which should be accessible
     *
     * @generated from field: repeated string methods = 2;
     */
    methods: string[];
};
/**
 * Describes the message fits.api.v1.MethodPermission.
 * Use `create(MethodPermissionSchema)` to create a new message.
 */
export declare const MethodPermissionSchema: GenMessage<MethodPermission>;
/**
 * PermissionsByVisibility contains method permissions by visibility.
 *
 * @generated from message fits.api.v1.PermissionsByVisibility
 */
export type PermissionsByVisibility = Message<"fits.api.v1.PermissionsByVisibility"> & {
    /**
     * Visibility defines the visibility of the requested method permissions.
     *
     * @generated from oneof fits.api.v1.PermissionsByVisibility.visibility
     */
    visibility: {
        /**
         * PublicPermissions carries public method permissions.
         *
         * @generated from field: fits.api.v1.PublicPermissions public = 1;
         */
        value: PublicPermissions;
        case: "public";
    } | {
        /**
         * SelfPermissions carries self method permissions.
         *
         * @generated from field: fits.api.v1.SelfPermissions self = 2;
         */
        value: SelfPermissions;
        case: "self";
    } | {
        /**
         * ProjectPermissions carries project method permissions.
         *
         * @generated from field: fits.api.v1.ProjectPermissions project = 3;
         */
        value: ProjectPermissions;
        case: "project";
    } | {
        /**
         * TenantPermissions carries tenant method permissions.
         *
         * @generated from field: fits.api.v1.TenantPermissions tenant = 4;
         */
        value: TenantPermissions;
        case: "tenant";
    } | {
        case: undefined;
        value?: undefined;
    };
};
/**
 * Describes the message fits.api.v1.PermissionsByVisibility.
 * Use `create(PermissionsByVisibilitySchema)` to create a new message.
 */
export declare const PermissionsByVisibilitySchema: GenMessage<PermissionsByVisibility>;
/**
 * PublicPermissions carries public method permissions.
 *
 * @generated from message fits.api.v1.PublicPermissions
 */
export type PublicPermissions = Message<"fits.api.v1.PublicPermissions"> & {
    /**
     * Methods which should be accessible.
     *
     * @generated from field: repeated string methods = 1;
     */
    methods: string[];
};
/**
 * Describes the message fits.api.v1.PublicPermissions.
 * Use `create(PublicPermissionsSchema)` to create a new message.
 */
export declare const PublicPermissionsSchema: GenMessage<PublicPermissions>;
/**
 * SelfPermissions carries self method permissions.
 *
 * @generated from message fits.api.v1.SelfPermissions
 */
export type SelfPermissions = Message<"fits.api.v1.SelfPermissions"> & {
    /**
     * Methods which should be accessible.
     *
     * @generated from field: repeated string methods = 1;
     */
    methods: string[];
};
/**
 * Describes the message fits.api.v1.SelfPermissions.
 * Use `create(SelfPermissionsSchema)` to create a new message.
 */
export declare const SelfPermissionsSchema: GenMessage<SelfPermissions>;
/**
 * ProjectPermissions carries project method permissions.
 *
 * @generated from message fits.api.v1.ProjectPermissions
 */
export type ProjectPermissions = Message<"fits.api.v1.ProjectPermissions"> & {
    /**
     * Project scope for the permissions.
     * Asterisk (*) can be specified to match any subject.
     *
     * @generated from field: string project = 1;
     */
    project: string;
    /**
     * Methods which should be accessible.
     *
     * @generated from field: repeated string methods = 2;
     */
    methods: string[];
};
/**
 * Describes the message fits.api.v1.ProjectPermissions.
 * Use `create(ProjectPermissionsSchema)` to create a new message.
 */
export declare const ProjectPermissionsSchema: GenMessage<ProjectPermissions>;
/**
 * TenantPermissions carries tenant method permissions.
 *
 * @generated from message fits.api.v1.TenantPermissions
 */
export type TenantPermissions = Message<"fits.api.v1.TenantPermissions"> & {
    /**
     * Login of the tenant.
     * Asterisk (*) can be specified to match any subject.
     *
     * @generated from field: string login = 1;
     */
    login: string;
    /**
     * Methods which should be accessible.
     *
     * @generated from field: repeated string methods = 2;
     */
    methods: string[];
};
/**
 * Describes the message fits.api.v1.TenantPermissions.
 * Use `create(TenantPermissionsSchema)` to create a new message.
 */
export declare const TenantPermissionsSchema: GenMessage<TenantPermissions>;
/**
 * TokenServiceListRequest is the request payload to list tokens
 *
 * @generated from message fits.api.v1.TokenServiceListRequest
 */
export type TokenServiceListRequest = Message<"fits.api.v1.TokenServiceListRequest"> & {};
/**
 * Describes the message fits.api.v1.TokenServiceListRequest.
 * Use `create(TokenServiceListRequestSchema)` to create a new message.
 */
export declare const TokenServiceListRequestSchema: GenMessage<TokenServiceListRequest>;
/**
 * TokenServiceListResponse is the response payload of a token list request
 *
 * @generated from message fits.api.v1.TokenServiceListResponse
 */
export type TokenServiceListResponse = Message<"fits.api.v1.TokenServiceListResponse"> & {
    /**
     * Tokens is a list of tokens without the secrets
     *
     * @generated from field: repeated fits.api.v1.Token tokens = 1;
     */
    tokens: Token[];
};
/**
 * Describes the message fits.api.v1.TokenServiceListResponse.
 * Use `create(TokenServiceListResponseSchema)` to create a new message.
 */
export declare const TokenServiceListResponseSchema: GenMessage<TokenServiceListResponse>;
/**
 * TokenServiceRevokeRequest is the request payload of a token revoke request
 *
 * @generated from message fits.api.v1.TokenServiceRevokeRequest
 */
export type TokenServiceRevokeRequest = Message<"fits.api.v1.TokenServiceRevokeRequest"> & {
    /**
     * Uuid of the token to revoke
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
};
/**
 * Describes the message fits.api.v1.TokenServiceRevokeRequest.
 * Use `create(TokenServiceRevokeRequestSchema)` to create a new message.
 */
export declare const TokenServiceRevokeRequestSchema: GenMessage<TokenServiceRevokeRequest>;
/**
 * TokenServiceRevokeResponse is the response payload of a token revoke request
 *
 * @generated from message fits.api.v1.TokenServiceRevokeResponse
 */
export type TokenServiceRevokeResponse = Message<"fits.api.v1.TokenServiceRevokeResponse"> & {};
/**
 * Describes the message fits.api.v1.TokenServiceRevokeResponse.
 * Use `create(TokenServiceRevokeResponseSchema)` to create a new message.
 */
export declare const TokenServiceRevokeResponseSchema: GenMessage<TokenServiceRevokeResponse>;
/**
 * TokenServiceGetRequest is the request payload of a token get request
 *
 * @generated from message fits.api.v1.TokenServiceGetRequest
 */
export type TokenServiceGetRequest = Message<"fits.api.v1.TokenServiceGetRequest"> & {
    /**
     * Uuid of the token to get
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
};
/**
 * Describes the message fits.api.v1.TokenServiceGetRequest.
 * Use `create(TokenServiceGetRequestSchema)` to create a new message.
 */
export declare const TokenServiceGetRequestSchema: GenMessage<TokenServiceGetRequest>;
/**
 * TokenServiceGetResponse is the response payload of a token get request
 *
 * @generated from message fits.api.v1.TokenServiceGetResponse
 */
export type TokenServiceGetResponse = Message<"fits.api.v1.TokenServiceGetResponse"> & {
    /**
     * Token is the token
     *
     * @generated from field: fits.api.v1.Token token = 1;
     */
    token?: Token | undefined;
};
/**
 * Describes the message fits.api.v1.TokenServiceGetResponse.
 * Use `create(TokenServiceGetResponseSchema)` to create a new message.
 */
export declare const TokenServiceGetResponseSchema: GenMessage<TokenServiceGetResponse>;
/**
 * TokenType specifies different use cases of tokens
 *
 * @generated from enum fits.api.v1.TokenType
 */
export declare enum TokenType {
    /**
     * TOKEN_TYPE_UNSPECIFIED is not specified
     *
     * @generated from enum value: TOKEN_TYPE_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * TOKEN_TYPE_API is a token for api usage
     *
     * @generated from enum value: TOKEN_TYPE_API = 1;
     */
    API = 1,
    /**
     * TOKEN_TYPE_USER is a token to access the api with cli, a web application or other user induced actions.
     *
     * @generated from enum value: TOKEN_TYPE_USER = 2;
     */
    USER = 2
}
/**
 * Describes the enum fits.api.v1.TokenType.
 */
export declare const TokenTypeSchema: GenEnum<TokenType>;
/**
 * TokenService provides token management operations.
 *
 * @generated from service fits.api.v1.TokenService
 */
export declare const TokenService: GenService<{
    /**
     * Returns the token with the specified UUID.
     *
     * @generated from rpc fits.api.v1.TokenService.Get
     */
    get: {
        methodKind: "unary";
        input: typeof TokenServiceGetRequestSchema;
        output: typeof TokenServiceGetResponseSchema;
    };
    /**
     * Returns the list of all user tokens.
     *
     * @generated from rpc fits.api.v1.TokenService.List
     */
    list: {
        methodKind: "unary";
        input: typeof TokenServiceListRequestSchema;
        output: typeof TokenServiceListResponseSchema;
    };
    /**
     * Revokes a token, no further usage is possible afterwards.
     *
     * @generated from rpc fits.api.v1.TokenService.Revoke
     */
    revoke: {
        methodKind: "unary";
        input: typeof TokenServiceRevokeRequestSchema;
        output: typeof TokenServiceRevokeResponseSchema;
    };
}>;
