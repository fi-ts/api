import type { GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { Labels, Meta, UpdateMeta } from "./common_pb.js";
import type { JsonObject, Message } from "@bufbuild/protobuf";
/**
 * Describes the file fits/api/v1/tenant_config_provider.proto.
 */
export declare const file_fits_api_v1_tenant_config_provider: GenFile;
/**
 * TenantConfig holds an arbitrary configuration payload for a tenant, keyed by name.
 * The name identifies the owning service and the config purpose, e.g. "fce.fits.cloud/settings".
 *
 * @generated from message fits.api.v1.TenantConfig
 */
export type TenantConfig = Message<"fits.api.v1.TenantConfig"> & {
    /**
     * Uuid is the unique identifier of this config.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * Tenant is the login of the tenant this config belongs to.
     *
     * @generated from field: string tenant = 2;
     */
    tenant: string;
    /**
     * Namespace is the subdomain part of the config name, identifying the owning product or team,
     * e.g. "fce", "mvm".
     *
     * @generated from field: string namespace = 3;
     */
    namespace: string;
    /**
     * Key is the config identifier within the namespace, e.g. "settings".
     *
     * @generated from field: string key = 4;
     */
    key: string;
    /**
     * Name is the name of the config. Usually in the form "{namespace}.fits.cloud/{key}",
     * e.g. "fce.fits.cloud/settings". It is read-only and computed by the server.
     *
     * @generated from field: string name = 5;
     */
    name: string;
    /**
     * Meta holds timestamps, labels, and the optimistic-locking generation counter.
     *
     * @generated from field: fits.api.v1.Meta meta = 6;
     */
    meta?: Meta | undefined;
    /**
     * Data is the configuration payload as a JSON object.
     * The structure is defined by the consuming service.
     *
     * @generated from field: google.protobuf.Struct data = 7;
     */
    data?: JsonObject | undefined;
};
/**
 * Describes the message fits.api.v1.TenantConfig.
 * Use `create(TenantConfigSchema)` to create a new message.
 */
export declare const TenantConfigSchema: GenMessage<TenantConfig>;
/**
 * TenantConfigServiceListRequest is the request payload for listing tenant configs.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceListRequest
 */
export type ProviderTenantConfigServiceListRequest = Message<"fits.api.v1.ProviderTenantConfigServiceListRequest"> & {
    /**
     * Tenant is the login of the tenant whose configs to list.
     *
     * @generated from field: string tenant = 1;
     */
    tenant: string;
    /**
     * TenantConfigQuery defines how to further filter the tenant config list.
     *
     * @generated from field: fits.api.v1.TenantConfigQuery query = 2;
     */
    query?: TenantConfigQuery | undefined;
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceListRequest.
 * Use `create(ProviderTenantConfigServiceListRequestSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceListRequestSchema: GenMessage<ProviderTenantConfigServiceListRequest>;
/**
 * TenantConfigQuery contains optional fields to filter tenant configs.
 *
 * @generated from message fits.api.v1.TenantConfigQuery
 */
export type TenantConfigQuery = Message<"fits.api.v1.TenantConfigQuery"> & {
    /**
     * Namespace optionally filters by namespace, e.g. "fce".
     *
     * @generated from field: optional string namespace = 2;
     */
    namespace?: string | undefined;
    /**
     * Key optionally filters by key within the namespace, e.g. "settings".
     *
     * @generated from field: optional string key = 3;
     */
    key?: string | undefined;
    /**
     * Labels optionally filters configs that carry all of the given labels.
     *
     * @generated from field: optional fits.api.v1.Labels labels = 4;
     */
    labels?: Labels | undefined;
};
/**
 * Describes the message fits.api.v1.TenantConfigQuery.
 * Use `create(TenantConfigQuerySchema)` to create a new message.
 */
export declare const TenantConfigQuerySchema: GenMessage<TenantConfigQuery>;
/**
 * TenantConfigServiceListResponse is the response payload for listing tenant configs.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceListResponse
 */
export type ProviderTenantConfigServiceListResponse = Message<"fits.api.v1.ProviderTenantConfigServiceListResponse"> & {
    /**
     * Configs is the list of matching tenant configs.
     *
     * @generated from field: repeated fits.api.v1.TenantConfig configs = 1;
     */
    configs: TenantConfig[];
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceListResponse.
 * Use `create(ProviderTenantConfigServiceListResponseSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceListResponseSchema: GenMessage<ProviderTenantConfigServiceListResponse>;
/**
 * TenantConfigServiceGetRequest is the request payload for retrieving a single tenant config.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceGetRequest
 */
export type ProviderTenantConfigServiceGetRequest = Message<"fits.api.v1.ProviderTenantConfigServiceGetRequest"> & {
    /**
     * Tenant is the login of the tenant.
     *
     * @generated from field: string tenant = 1;
     */
    tenant: string;
    /**
     * Uuid is the unique identifier of the config to retrieve.
     *
     * @generated from field: string uuid = 2;
     */
    uuid: string;
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceGetRequest.
 * Use `create(ProviderTenantConfigServiceGetRequestSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceGetRequestSchema: GenMessage<ProviderTenantConfigServiceGetRequest>;
/**
 * TenantConfigServiceGetResponse is the response payload for retrieving a single tenant config.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceGetResponse
 */
export type ProviderTenantConfigServiceGetResponse = Message<"fits.api.v1.ProviderTenantConfigServiceGetResponse"> & {
    /**
     * Config is the retrieved tenant config.
     *
     * @generated from field: fits.api.v1.TenantConfig config = 1;
     */
    config?: TenantConfig | undefined;
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceGetResponse.
 * Use `create(ProviderTenantConfigServiceGetResponseSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceGetResponseSchema: GenMessage<ProviderTenantConfigServiceGetResponse>;
/**
 * TenantConfigServiceCreateRequest is the request payload for creating a tenant config.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceCreateRequest
 */
export type ProviderTenantConfigServiceCreateRequest = Message<"fits.api.v1.ProviderTenantConfigServiceCreateRequest"> & {
    /**
     * Tenant is the login of the tenant.
     *
     * @generated from field: string tenant = 1;
     */
    tenant: string;
    /**
     * Namespace is the subdomain identifying the owning product or team, e.g. "fce", "mvm".
     * Must consist of lowercase letters only.
     *
     * @generated from field: string namespace = 2;
     */
    namespace: string;
    /**
     * Key is the config identifier within the namespace, e.g. "settings".
     * Must consist of alphanumeric characters only.
     *
     * @generated from field: string key = 3;
     */
    key: string;
    /**
     * Data is the configuration payload as a JSON object.
     *
     * This follows RFC 8259 guidelines for interoperable JSON: notably this type
     * cannot represent large Int64 values or `NaN`/`Infinity` numbers,
     * since the JSON format generally does not support those values in its number
     * type.
     *
     * @generated from field: google.protobuf.Struct data = 4;
     */
    data?: JsonObject | undefined;
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceCreateRequest.
 * Use `create(ProviderTenantConfigServiceCreateRequestSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceCreateRequestSchema: GenMessage<ProviderTenantConfigServiceCreateRequest>;
/**
 * TenantConfigServiceCreateResponse is the response payload after creating a tenant config.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceCreateResponse
 */
export type ProviderTenantConfigServiceCreateResponse = Message<"fits.api.v1.ProviderTenantConfigServiceCreateResponse"> & {
    /**
     * Config is the created tenant config.
     *
     * @generated from field: fits.api.v1.TenantConfig config = 1;
     */
    config?: TenantConfig | undefined;
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceCreateResponse.
 * Use `create(ProviderTenantConfigServiceCreateResponseSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceCreateResponseSchema: GenMessage<ProviderTenantConfigServiceCreateResponse>;
/**
 * TenantConfigServiceUpdateRequest is the request payload for updating a tenant config.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceUpdateRequest
 */
export type ProviderTenantConfigServiceUpdateRequest = Message<"fits.api.v1.ProviderTenantConfigServiceUpdateRequest"> & {
    /**
     * Tenant is the login of the tenant.
     *
     * @generated from field: string tenant = 1;
     */
    tenant: string;
    /**
     * Uuid is the unique identifier of the config to update.
     *
     * @generated from field: string uuid = 2;
     */
    uuid: string;
    /**
     * UpdateMeta carries the optimistic-locking timestamp and strategy.
     *
     * @generated from field: fits.api.v1.UpdateMeta update_meta = 3;
     */
    updateMeta?: UpdateMeta | undefined;
    /**
     * Data is the new configuration payload as a JSON object.
     *
     * @generated from field: google.protobuf.Struct data = 4;
     */
    data?: JsonObject | undefined;
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceUpdateRequest.
 * Use `create(ProviderTenantConfigServiceUpdateRequestSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceUpdateRequestSchema: GenMessage<ProviderTenantConfigServiceUpdateRequest>;
/**
 * TenantConfigServiceUpdateResponse is the response payload after updating a tenant config.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceUpdateResponse
 */
export type ProviderTenantConfigServiceUpdateResponse = Message<"fits.api.v1.ProviderTenantConfigServiceUpdateResponse"> & {
    /**
     * Config is the updated tenant config.
     *
     * @generated from field: fits.api.v1.TenantConfig config = 1;
     */
    config?: TenantConfig | undefined;
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceUpdateResponse.
 * Use `create(ProviderTenantConfigServiceUpdateResponseSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceUpdateResponseSchema: GenMessage<ProviderTenantConfigServiceUpdateResponse>;
/**
 * TenantConfigServiceDeleteRequest is the request payload for deleting a tenant config.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceDeleteRequest
 */
export type ProviderTenantConfigServiceDeleteRequest = Message<"fits.api.v1.ProviderTenantConfigServiceDeleteRequest"> & {
    /**
     * Tenant is the login of the tenant.
     *
     * @generated from field: string tenant = 1;
     */
    tenant: string;
    /**
     * Uuid is the unique identifier of the config to delete.
     *
     * @generated from field: string uuid = 2;
     */
    uuid: string;
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceDeleteRequest.
 * Use `create(ProviderTenantConfigServiceDeleteRequestSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceDeleteRequestSchema: GenMessage<ProviderTenantConfigServiceDeleteRequest>;
/**
 * TenantConfigServiceDeleteResponse is the response payload after deleting a tenant config.
 *
 * @generated from message fits.api.v1.ProviderTenantConfigServiceDeleteResponse
 */
export type ProviderTenantConfigServiceDeleteResponse = Message<"fits.api.v1.ProviderTenantConfigServiceDeleteResponse"> & {
    /**
     * Config is the deleted tenant config.
     *
     * @generated from field: fits.api.v1.TenantConfig config = 1;
     */
    config?: TenantConfig | undefined;
};
/**
 * Describes the message fits.api.v1.ProviderTenantConfigServiceDeleteResponse.
 * Use `create(ProviderTenantConfigServiceDeleteResponseSchema)` to create a new message.
 */
export declare const ProviderTenantConfigServiceDeleteResponseSchema: GenMessage<ProviderTenantConfigServiceDeleteResponse>;
/**
 * TenantConfigService provides CRUD operations for tenant-scoped configuration entries.
 * Configs are for technical use only (e.g. service-specific settings per tenant) and are not meant to be exposed directly to end users.
 *
 * @generated from service fits.api.v1.ProviderTenantConfigService
 */
export declare const ProviderTenantConfigService: GenService<{
    /**
     * List returns the configs belonging to a tenant.
     * Callers whose bindings only cover single configs get these configs only.
     *
     * @generated from rpc fits.api.v1.ProviderTenantConfigService.List
     */
    list: {
        methodKind: "unary";
        input: typeof ProviderTenantConfigServiceListRequestSchema;
        output: typeof ProviderTenantConfigServiceListResponseSchema;
    };
    /**
     * Get returns a single tenant config by uuid.
     *
     * @generated from rpc fits.api.v1.ProviderTenantConfigService.Get
     */
    get: {
        methodKind: "unary";
        input: typeof ProviderTenantConfigServiceGetRequestSchema;
        output: typeof ProviderTenantConfigServiceGetResponseSchema;
    };
    /**
     * Create creates a new config for a tenant.
     * The config name must match the format {namespace}.fits.cloud/{key}.
     *
     * @generated from rpc fits.api.v1.ProviderTenantConfigService.Create
     */
    create: {
        methodKind: "unary";
        input: typeof ProviderTenantConfigServiceCreateRequestSchema;
        output: typeof ProviderTenantConfigServiceCreateResponseSchema;
    };
    /**
     * Update replaces the data of an existing tenant config.
     *
     * @generated from rpc fits.api.v1.ProviderTenantConfigService.Update
     */
    update: {
        methodKind: "unary";
        input: typeof ProviderTenantConfigServiceUpdateRequestSchema;
        output: typeof ProviderTenantConfigServiceUpdateResponseSchema;
    };
    /**
     * Delete removes a tenant config by uuid.
     *
     * @generated from rpc fits.api.v1.ProviderTenantConfigService.Delete
     */
    delete: {
        methodKind: "unary";
        input: typeof ProviderTenantConfigServiceDeleteRequestSchema;
        output: typeof ProviderTenantConfigServiceDeleteResponseSchema;
    };
}>;
