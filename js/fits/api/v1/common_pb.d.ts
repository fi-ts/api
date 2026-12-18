import type { GenEnum, GenExtension, GenFile, GenMessage } from "@bufbuild/protobuf/codegenv2";
import type { EnumValueOptions, MethodOptions, Timestamp } from "@bufbuild/protobuf/wkt";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file fits/api/v1/common.proto.
 */
export declare const file_fits_api_v1_common: GenFile;
/**
 * Paging defines paging for methods with a lot of results
 *
 * @generated from message fits.api.v1.Paging
 */
export type Paging = Message<"fits.api.v1.Paging"> & {
    /**
     * Page is used for pagination, if unset only the first page is returned,
     * the list response contains then the page number for the next page.
     *
     * @generated from field: optional uint64 page = 1;
     */
    page?: bigint | undefined;
    /**
     * Count is the number of results returned per page, if not given server side defaults apply
     *
     * @generated from field: optional uint64 count = 2;
     */
    count?: bigint | undefined;
};
/**
 * Describes the message fits.api.v1.Paging.
 * Use `create(PagingSchema)` to create a new message.
 */
export declare const PagingSchema: GenMessage<Paging>;
/**
 * Labels define additional information to a entity
 *
 * @generated from message fits.api.v1.Labels
 */
export type Labels = Message<"fits.api.v1.Labels"> & {
    /**
     * Labels consists labels
     *
     * @generated from field: map<string, string> labels = 1;
     */
    labels: {
        [key: string]: string;
    };
};
/**
 * Describes the message fits.api.v1.Labels.
 * Use `create(LabelsSchema)` to create a new message.
 */
export declare const LabelsSchema: GenMessage<Labels>;
/**
 * Meta of a message
 *
 * @generated from message fits.api.v1.Meta
 */
export type Meta = Message<"fits.api.v1.Meta"> & {
    /**
     * Tags on this entity
     *
     * @generated from field: optional fits.api.v1.Labels labels = 1;
     */
    labels?: Labels | undefined;
    /**
     * CreatedAt is the date when this entity was created
     *
     * @generated from field: google.protobuf.Timestamp created_at = 2;
     */
    createdAt?: Timestamp | undefined;
    /**
     * UpdatedAt is the date when this entity was updated
     * must be part of the update request to ensure optimistic locking
     *
     * @generated from field: google.protobuf.Timestamp updated_at = 3;
     */
    updatedAt?: Timestamp | undefined;
    /**
     * Generation identifies how often this entity was modified since creation.
     *
     * @generated from field: uint64 generation = 4;
     */
    generation: bigint;
};
/**
 * Describes the message fits.api.v1.Meta.
 * Use `create(MetaSchema)` to create a new message.
 */
export declare const MetaSchema: GenMessage<Meta>;
/**
 * UpdateLabels is a message to update labels
 *
 * @generated from message fits.api.v1.UpdateLabels
 */
export type UpdateLabels = Message<"fits.api.v1.UpdateLabels"> & {
    /**
     * Update labels. New ones will be added, existing ones overwritten
     *
     * @generated from field: fits.api.v1.Labels update = 1;
     */
    update?: Labels | undefined;
    /**
     * Remove labels by key
     *
     * @generated from field: repeated string remove = 2;
     */
    remove: string[];
};
/**
 * Describes the message fits.api.v1.UpdateLabels.
 * Use `create(UpdateLabelsSchema)` to create a new message.
 */
export declare const UpdateLabelsSchema: GenMessage<UpdateLabels>;
/**
 * UpdateMeta must be provided with every UpdateRequest to define how optimistic locking should be handled
 *
 * @generated from message fits.api.v1.UpdateMeta
 */
export type UpdateMeta = Message<"fits.api.v1.UpdateMeta"> & {
    /**
     * UpdatedAt is the date when this entity was updated
     * must be part of the update request to ensure optimistic locking
     *
     * @generated from field: google.protobuf.Timestamp updated_at = 1;
     */
    updatedAt?: Timestamp | undefined;
    /**
     * LockingStrategy to be used for this update request
     *
     * @generated from field: fits.api.v1.OptimisticLockingStrategy locking_strategy = 2;
     */
    lockingStrategy: OptimisticLockingStrategy;
};
/**
 * Describes the message fits.api.v1.UpdateMeta.
 * Use `create(UpdateMetaSchema)` to create a new message.
 */
export declare const UpdateMetaSchema: GenMessage<UpdateMeta>;
/**
 * Visibility of a method
 *
 * @generated from enum fits.api.v1.Visibility
 */
export declare enum Visibility {
    /**
     * VISIBILITY_UNSPECIFIED is not defined
     *
     * @generated from enum value: VISIBILITY_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * VISIBILITY_PUBLIC specifies that this service is accessible without authentication
     *
     * @generated from enum value: VISIBILITY_PUBLIC = 1;
     */
    PUBLIC = 1,
    /**
     * VISIBILITY_SELF enable call this endpoint from the authenticated user only
     *
     * @generated from enum value: VISIBILITY_SELF = 2;
     */
    SELF = 2
}
/**
 * Describes the enum fits.api.v1.Visibility.
 */
export declare const VisibilitySchema: GenEnum<Visibility>;
/**
 * Auditing option specified per service method
 * by default all service methods are included
 * add the auditing option if you want to exclude a method in auditing
 *
 * @generated from enum fits.api.v1.Auditing
 */
export declare enum Auditing {
    /**
     * AUDITING_UNSPECIFIED is not specified
     *
     * @generated from enum value: AUDITING_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * AUDITING_INCLUDED if a method is annotated with this, all calls are audited
     *
     * @generated from enum value: AUDITING_INCLUDED = 1;
     */
    INCLUDED = 1,
    /**
     * AUDITING_EXCLUDED if a method is annotated with this, no calls are audited
     *
     * @generated from enum value: AUDITING_EXCLUDED = 2;
     */
    EXCLUDED = 2
}
/**
 * Describes the enum fits.api.v1.Auditing.
 */
export declare const AuditingSchema: GenEnum<Auditing>;
/**
 * RoleContext declares in which context a method's permission applies and in which context a role binding was granted;
 * only for provider or on-behalf services.
 *
 * @generated from enum fits.api.v1.RoleContext
 */
export declare enum RoleContext {
    /**
     * ROLE_CONTEXT_UNSPECIFIED is the default and accepts any context.
     *
     * @generated from enum value: ROLE_CONTEXT_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * ROLE_CONTEXT_PROVIDER needs the caller to be in the provider tenant.
     *
     * @generated from enum value: ROLE_CONTEXT_PROVIDER = 1;
     */
    PROVIDER = 1,
    /**
     * ROLE_CONTEXT_ON_BEHALF lets a provider user act for another tenant.
     *
     * @generated from enum value: ROLE_CONTEXT_ON_BEHALF = 2;
     */
    ON_BEHALF = 2
}
/**
 * Describes the enum fits.api.v1.RoleContext.
 */
export declare const RoleContextSchema: GenEnum<RoleContext>;
/**
 * Scope is the kind of scope path a method acts on, see Grant and RoleBinding for the paths.
 * It is derived from the fields of the request message by the generator:
 * namespace (namespace), uuid or id together with project_uuid (resource), project_uuid or project (project), tenant (tenant).
 * The scope method option overrides the derived scope for requests the generator cannot derive it from.
 *
 * @generated from enum fits.api.v1.Scope
 */
export declare enum Scope {
    /**
     * SCOPE_UNSPECIFIED is not specified, the scope is derived from the request.
     *
     * @generated from enum value: SCOPE_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * SCOPE_TENANT is a tenant, path "tenants/<tenant>".
     *
     * @generated from enum value: SCOPE_TENANT = 1;
     */
    TENANT = 1,
    /**
     * SCOPE_PROJECT is a project, path "tenants/<tenant>/projects/<project uuid>".
     *
     * @generated from enum value: SCOPE_PROJECT = 2;
     */
    PROJECT = 2,
    /**
     * SCOPE_RESOURCE is a single resource in a project, path "tenants/<tenant>/projects/<project uuid>/<app>/<uuid>".
     *
     * @generated from enum value: SCOPE_RESOURCE = 3;
     */
    RESOURCE = 3,
    /**
     * SCOPE_NAMESPACE is a config of a namespace, path "tenants/<tenant>/namespaces/<namespace>/configs/<key>".
     *
     * @generated from enum value: SCOPE_NAMESPACE = 4;
     */
    NAMESPACE = 4
}
/**
 * Describes the enum fits.api.v1.Scope.
 */
export declare const ScopeSchema: GenEnum<Scope>;
/**
 * OptimisticLockingStrategy defines how optimistic locking should be handled.
 * It defaults to client side, which requires the UpdatedAt timestamp to be provided
 *
 * @generated from enum fits.api.v1.OptimisticLockingStrategy
 */
export declare enum OptimisticLockingStrategy {
    /**
     * OPTIMISTIC_LOCKING_STRATEGY_UNSPECIFIED same as client side
     *
     * @generated from enum value: OPTIMISTIC_LOCKING_STRATEGY_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * OPTIMISTIC_LOCKING_STRATEGY_CLIENT requires UpdatedAt to be specified
     *
     * @generated from enum value: OPTIMISTIC_LOCKING_STRATEGY_CLIENT = 1;
     */
    CLIENT = 1,
    /**
     * OPTIMISTIC_LOCKING_STRATEGY_SERVER allows to omit UpdatedAt
     * and fetches the most recent entity before updating with the given values with the update request
     *
     * @generated from enum value: OPTIMISTIC_LOCKING_STRATEGY_SERVER = 2;
     */
    SERVER = 2
}
/**
 * Describes the enum fits.api.v1.OptimisticLockingStrategy.
 */
export declare const OptimisticLockingStrategySchema: GenEnum<OptimisticLockingStrategy>;
/**
 * RoleContext sets the context the permission applies in; only for provider or on-behalf services.
 *
 * @generated from extension: fits.api.v1.RoleContext role_context = 51002;
 */
export declare const role_context: GenExtension<MethodOptions, RoleContext>;
/**
 * Visibility defines the visibility of this method, this is used to have public or self visible methods
 *
 * @generated from extension: fits.api.v1.Visibility visibility = 51003;
 */
export declare const visibility: GenExtension<MethodOptions, Visibility>;
/**
 * Auditing defines if calls to this method should be audited or not
 *
 * @generated from extension: fits.api.v1.Auditing auditing = 51004;
 */
export declare const auditing: GenExtension<MethodOptions, Auditing>;
/**
 * Permission is the permission a caller needs to call this method, in the form "<app>.<resource>.<verb>", e.g. "mvm.vms.get".
 * Every method which is neither public nor self visible declares exactly one permission.
 * The permissions are granted by the roles of the role catalog (roles.yaml).
 *
 * @generated from extension: string permission = 51010;
 */
export declare const permission: GenExtension<MethodOptions, string>;
/**
 * VisibleFromBelow marks a read method (verb get or list) which is also granted if the caller has a binding
 * anywhere below the scope of the request, e.g. a binding on a project grants the lookups of its tenant.
 *
 * @generated from extension: bool visible_from_below = 51011;
 */
export declare const visible_from_below: GenExtension<MethodOptions, boolean>;
/**
 * Scope overrides the scope derived from the request message.
 * It is needed where the scope can not be derived, e.g. for requests which only wrap another request (Validate*).
 *
 * @generated from extension: fits.api.v1.Scope scope = 51012;
 */
export declare const scope: GenExtension<MethodOptions, Scope>;
/**
 * DeferredCheck marks a method whose scope path can not be built from the request, because the service
 * only knows it after loading the resource, e.g. tenant configs which are addressed by uuid but authorized by namespace and key.
 * The interceptor can only require the permission on or below the tenant of the request (as for visible_from_below),
 * the service must check the permission again against the scope path of the loaded resource.
 *
 * @generated from extension: bool deferred_check = 51013;
 */
export declare const deferred_check: GenExtension<MethodOptions, boolean>;
/**
 * StringValue which can be set to a enum
 *
 * @generated from extension: string enum_string_value = 52000;
 */
export declare const enum_string_value: GenExtension<EnumValueOptions, string>;
