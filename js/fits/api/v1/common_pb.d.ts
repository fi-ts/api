import type { GenEnum, GenExtension, GenFile, GenMessage } from "@bufbuild/protobuf/codegenv2";
import type { EnumValueOptions, MethodOptions, ServiceOptions, Timestamp } from "@bufbuild/protobuf/wkt";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file fits/api/v1/common.proto.
 */
export declare const file_fits_api_v1_common: GenFile;
/**
 * ProductRoleAssignment grants a product role on all methods and resources of a product within a tenant or project.
 *
 * A tenant scoped assignment grants the product's tenant scoped methods of the tenant and the product's
 * project and resource scoped methods in all projects of the tenant, including projects created later.
 * A project scoped assignment grants the product's project and resource scoped methods in the project.
 * It also makes the user a guest of the project's tenant, which grants the product's tenant scoped methods
 * allowing TENANT_ROLE_GUEST (e.g. the lookup fits.api.mvm.v1.ContactService/List), see TENANT_ROLE_GUEST.
 *
 * @generated from message fits.api.v1.ProductRoleAssignment
 */
export type ProductRoleAssignment = Message<"fits.api.v1.ProductRoleAssignment"> & {
    /**
     * Product the role applies to.
     *
     * @generated from field: fits.api.v1.Product product = 1;
     */
    product: Product;
    /**
     * Role granted on the product.
     *
     * @generated from field: fits.api.v1.ProductRole role = 2;
     */
    role: ProductRole;
    /**
     * Scope of the product role.
     *
     * @generated from oneof fits.api.v1.ProductRoleAssignment.scope
     */
    scope: {
        /**
         * Tenant the product role applies to, it also covers all projects of the tenant.
         * Asterisk (*) matches any tenant, it is only granted on behalf of all tenants by the provider tenant.
         *
         * @generated from field: string tenant = 3;
         */
        value: string;
        case: "tenant";
    } | {
        /**
         * UUID of the project the product role applies to.
         * The project uuid is unique across tenants, so it also pins the tenant. Unlike permissions it must not be
         * an asterisk (*): all projects of a tenant are granted with a tenant scope instead.
         *
         * @generated from field: string project_uuid = 4;
         */
        value: string;
        case: "projectUuid";
    } | {
        case: undefined;
        value?: undefined;
    };
    /**
     * Context the role was granted in. ROLE_CONTEXT_UNSPECIFIED marks a plain
     * role without provider or on-behalf context and is the least privileged value:
     * it never satisfies a method that requires ROLE_CONTEXT_PROVIDER or ROLE_CONTEXT_ON_BEHALF.
     * ROLE_CONTEXT_ON_BEHALF grants the role for acting on behalf of the tenant.
     *
     * @generated from field: fits.api.v1.RoleContext context = 5;
     */
    context: RoleContext;
};
/**
 * Describes the message fits.api.v1.ProductRoleAssignment.
 * Use `create(ProductRoleAssignmentSchema)` to create a new message.
 */
export declare const ProductRoleAssignmentSchema: GenMessage<ProductRoleAssignment>;
/**
 * ResourceRoleAssignment grants a resource role on a single resource instance.
 *
 * @generated from message fits.api.v1.ResourceRoleAssignment
 */
export type ResourceRoleAssignment = Message<"fits.api.v1.ResourceRoleAssignment"> & {
    /**
     * ResourceType the role applies to.
     *
     * @generated from field: fits.api.v1.ResourceType resource_type = 1;
     */
    resourceType: ResourceType;
    /**
     * ID of the resource instance. Actual format differs by resource type.
     *
     * @generated from field: string resource_id = 2;
     */
    resourceId: string;
    /**
     * Role granted on the resource.
     *
     * @generated from field: fits.api.v1.ResourceRole role = 3;
     */
    role: ResourceRole;
    /**
     * Scope of the resource role.
     *
     * @generated from oneof fits.api.v1.ResourceRoleAssignment.scope
     */
    scope: {
        /**
         * UUID of the project this resource belongs to. May be empty for resource types that are not scoped to a project.
         *
         * @generated from field: string project_uuid = 4;
         */
        value: string;
        case: "projectUuid";
    } | {
        /**
         * Namespace is used when the resource has a different scope than a project.
         *
         * @generated from field: string namespace = 5;
         */
        value: string;
        case: "namespace";
    } | {
        case: undefined;
        value?: undefined;
    };
    /**
     * Tenant the resource belongs to.
     * Asterisk (*) matches any tenant, it is only granted on behalf of all tenants by the provider tenant.
     *
     * @generated from field: string tenant = 6;
     */
    tenant: string;
    /**
     * Context the role was granted in. ROLE_CONTEXT_UNSPECIFIED marks a plain
     * role without provider or on-behalf context and is the least privileged value:
     * it never satisfies a method that requires ROLE_CONTEXT_PROVIDER or ROLE_CONTEXT_ON_BEHALF.
     *
     * @generated from field: fits.api.v1.RoleContext context = 7;
     */
    context: RoleContext;
};
/**
 * Describes the message fits.api.v1.ResourceRoleAssignment.
 * Use `create(ResourceRoleAssignmentSchema)` to create a new message.
 */
export declare const ResourceRoleAssignmentSchema: GenMessage<ResourceRoleAssignment>;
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
 * TenantRole specifies what role a logged in user needs to call this tenant scoped service
 *
 * @generated from enum fits.api.v1.TenantRole
 */
export declare enum TenantRole {
    /**
     * TENANT_ROLE_UNSPECIFIED is not specified
     *
     * @generated from enum value: TENANT_ROLE_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * TENANT_ROLE_ADMIN the logged in user needs at least admin role to call this method
     *
     * @generated from enum value: TENANT_ROLE_ADMIN = 1;
     */
    ADMIN = 1,
    /**
     * TENANT_ROLE_EDITOR the logged in user needs at least editor role to call this method
     *
     * @generated from enum value: TENANT_ROLE_EDITOR = 2;
     */
    EDITOR = 2,
    /**
     * TENANT_ROLE_VIEWER the logged in user needs at least viewer role to call this method
     *
     * @generated from enum value: TENANT_ROLE_VIEWER = 3;
     */
    VIEWER = 3,
    /**
     * TENANT_ROLE_GUEST the logged in user needs at least guest role to call this method
     * The guest role is assumed by users who are invited to a tenant's project without them
     * having a direct membership within the tenant, or who only hold product or resource roles within the tenant.
     *
     * For methods of a product the guest role only counts if the user holds a product role of that product in the tenant
     * or one of its projects, or a resource role on a resource of that product in the tenant.
     *
     * @generated from enum value: TENANT_ROLE_GUEST = 4;
     */
    GUEST = 4
}
/**
 * Describes the enum fits.api.v1.TenantRole.
 */
export declare const TenantRoleSchema: GenEnum<TenantRole>;
/**
 * ProjectRole specifies what role a logged in user needs to call this project scoped service
 *
 * @generated from enum fits.api.v1.ProjectRole
 */
export declare enum ProjectRole {
    /**
     * PROJECT_ROLE_UNSPECIFIED is not specified
     *
     * @generated from enum value: PROJECT_ROLE_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * PROJECT_ROLE_ADMIN the logged in user needs at least admin role to call this method
     *
     * @generated from enum value: PROJECT_ROLE_ADMIN = 1;
     */
    ADMIN = 1,
    /**
     * PROJECT_ROLE_EDITOR the logged in user needs at least editor role to call this method
     *
     * @generated from enum value: PROJECT_ROLE_EDITOR = 2;
     */
    EDITOR = 2,
    /**
     * PROJECT_ROLE_VIEWER the logged in user needs at least viewer role to call this method
     *
     * @generated from enum value: PROJECT_ROLE_VIEWER = 3;
     */
    VIEWER = 3,
    /**
     * PROJECT_ROLE_GUEST the logged in user needs at least guest role to call this method
     * The guest role is assumed by users who only hold product or resource roles within the project,
     * methods allowing guests only return the resources the user has a resource role on.
     *
     * For methods of a product the guest role only counts if the user holds a product role of that product in the project,
     * or a resource role on a resource of that product in the project. E.g. a managed VM only user may not call
     * fits.api.pcvm.v1.PublicCloudVMService/List.
     *
     * @generated from enum value: PROJECT_ROLE_GUEST = 4;
     */
    GUEST = 4
}
/**
 * Describes the enum fits.api.v1.ProjectRole.
 */
export declare const ProjectRoleSchema: GenEnum<ProjectRole>;
/**
 * Product identifies the product a service belongs to, declared with the product service option.
 * The enum_string_value is the application prefix of the product in realm role groups, e.g. "abc_mvm-all-all-view".
 *
 * PRODUCT_UNSPECIFIED is the core platform, group prefix "fco". Services without a product option are core services.
 * Core tenant and project roles (TenantRole, ProjectRole) imply all products.
 *
 * @generated from enum fits.api.v1.Product
 */
export declare enum Product {
    /**
     * PRODUCT_UNSPECIFIED is the core platform.
     *
     * @generated from enum value: PRODUCT_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * PRODUCT_MVM is the managed VM product (fits.api.mvm.v1).
     *
     * @generated from enum value: PRODUCT_MVM = 1;
     */
    MVM = 1,
    /**
     * PRODUCT_PCVM is the public cloud VM product (fits.api.pcvm.v1).
     *
     * @generated from enum value: PRODUCT_PCVM = 2;
     */
    PCVM = 2,
    /**
     * PRODUCT_MVMC is the managed VM container product (fits.api.mvmc.v1).
     *
     * @generated from enum value: PRODUCT_MVMC = 3;
     */
    MVMC = 3
}
/**
 * Describes the enum fits.api.v1.Product.
 */
export declare const ProductSchema: GenEnum<Product>;
/**
 * ProductRole is the role granted on all methods and resources of a product within a tenant or project.
 * Product roles are granted with ProductRoleAssignment and map to the tenant, project and resource roles
 * a method requires: admin to admin, editor to editor and viewer to viewer.
 *
 * @generated from enum fits.api.v1.ProductRole
 */
export declare enum ProductRole {
    /**
     * PRODUCT_ROLE_UNSPECIFIED is not specified
     *
     * @generated from enum value: PRODUCT_ROLE_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * PRODUCT_ROLE_ADMIN grants the admin role on the product
     *
     * @generated from enum value: PRODUCT_ROLE_ADMIN = 1;
     */
    ADMIN = 1,
    /**
     * PRODUCT_ROLE_EDITOR grants the editor role on the product
     *
     * @generated from enum value: PRODUCT_ROLE_EDITOR = 2;
     */
    EDITOR = 2,
    /**
     * PRODUCT_ROLE_VIEWER grants the viewer role on the product
     *
     * @generated from enum value: PRODUCT_ROLE_VIEWER = 3;
     */
    VIEWER = 3
}
/**
 * Describes the enum fits.api.v1.ProductRole.
 */
export declare const ProductRoleSchema: GenEnum<ProductRole>;
/**
 * ResourceType identifies the resource type a resource scoped service acts on.
 * The resource instance id is carried by the request as `uuid`, or `id` when it is not a uuid.
 *
 * @generated from enum fits.api.v1.ResourceType
 */
export declare enum ResourceType {
    /**
     * RESOURCE_TYPE_UNSPECIFIED is not specified
     *
     * @generated from enum value: RESOURCE_TYPE_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * RESOURCE_TYPE_MANAGED_VM identifies a ManagedVM (fits.api.mvm.v1.ManagedVM)
     *
     * @generated from enum value: RESOURCE_TYPE_MANAGED_VM = 1;
     */
    MANAGED_VM = 1,
    /**
     * RESOURCE_TYPE_PUBLIC_CLOUD_VM identifies a VM (fits.api.pcvm.v1.PublicCloudVM)
     *
     * @generated from enum value: RESOURCE_TYPE_PUBLIC_CLOUD_VM = 2;
     */
    PUBLIC_CLOUD_VM = 2,
    /**
     * RESOURCE_TYPE_TENANT_CONFIG contains custom configs for a tenant (fits.api.v1.TenantConfig)
     *
     * @generated from enum value: RESOURCE_TYPE_TENANT_CONFIG = 3;
     */
    TENANT_CONFIG = 3
}
/**
 * Describes the enum fits.api.v1.ResourceType.
 */
export declare const ResourceTypeSchema: GenEnum<ResourceType>;
/**
 * ResourceRole defines the role required of a logged-in user to invoke this resource-scoped service.
 * Resource roles are independent of project roles.
 *
 * @generated from enum fits.api.v1.ResourceRole
 */
export declare enum ResourceRole {
    /**
     * RESOURCE_ROLE_UNSPECIFIED is not specified
     *
     * @generated from enum value: RESOURCE_ROLE_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * RESOURCE_ROLE_ADMIN the logged in user needs at least admin role to call this method
     *
     * @generated from enum value: RESOURCE_ROLE_ADMIN = 1;
     */
    ADMIN = 1,
    /**
     * RESOURCE_ROLE_EDITOR the logged in user needs at least editor role to call this method
     *
     * @generated from enum value: RESOURCE_ROLE_EDITOR = 2;
     */
    EDITOR = 2,
    /**
     * RESOURCE_ROLE_VIEWER the logged in user needs at least viewer role to call this method
     *
     * @generated from enum value: RESOURCE_ROLE_VIEWER = 3;
     */
    VIEWER = 3
}
/**
 * Describes the enum fits.api.v1.ResourceRole.
 */
export declare const ResourceRoleSchema: GenEnum<ResourceRole>;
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
 * RoleContext declares in which context a method's roles apply; only for provider or on-behalf services.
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
 * TenantRoles are used to define which tenant role a logged in user must provide to call this method
 *
 * @generated from extension: repeated fits.api.v1.TenantRole tenant_roles = 51000;
 */
export declare const tenant_roles: GenExtension<MethodOptions, TenantRole[]>;
/**
 * ProjectRoles are used to define which project role a logged in user must provide to call this method
 *
 * @generated from extension: repeated fits.api.v1.ProjectRole project_roles = 51001;
 */
export declare const project_roles: GenExtension<MethodOptions, ProjectRole[]>;
/**
 * RoleContext sets the context the roles above apply in; only for provider or on-behalf services.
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
 * ResourceRoles are used to define which resource role a logged in user must provide to call this method
 *
 * @generated from extension: repeated fits.api.v1.ResourceRole resource_roles = 51005;
 */
export declare const resource_roles: GenExtension<MethodOptions, ResourceRole[]>;
/**
 * ResourceType defines the resource all resource scoped methods of this service act on.
 * Required whenever a method of this service sets resource_roles.
 *
 * @generated from extension: fits.api.v1.ResourceType resource_type = 51100;
 */
export declare const resource_type: GenExtension<ServiceOptions, ResourceType>;
/**
 * Product defines the product all methods of this service belong to.
 * Services without a product are core services.
 *
 * @generated from extension: fits.api.v1.Product product = 51101;
 */
export declare const product: GenExtension<ServiceOptions, Product>;
/**
 * StringValue which can be set to a enum
 *
 * @generated from extension: string enum_string_value = 52000;
 */
export declare const enum_string_value: GenExtension<EnumValueOptions, string>;
