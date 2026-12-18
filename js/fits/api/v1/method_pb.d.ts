import type { GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { Grant } from "./role_pb.js";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file fits/api/v1/method.proto.
 */
export declare const file_fits_api_v1_method: GenFile;
/**
 * MethodServiceListRequest is the request payload for listing all public methods.
 *
 * @generated from message fits.api.v1.MethodServiceListRequest
 */
export type MethodServiceListRequest = Message<"fits.api.v1.MethodServiceListRequest"> & {};
/**
 * Describes the message fits.api.v1.MethodServiceListRequest.
 * Use `create(MethodServiceListRequestSchema)` to create a new message.
 */
export declare const MethodServiceListRequestSchema: GenMessage<MethodServiceListRequest>;
/**
 * MethodServiceListResponse is the response payload for listing all public methods.
 *
 * @generated from message fits.api.v1.MethodServiceListResponse
 */
export type MethodServiceListResponse = Message<"fits.api.v1.MethodServiceListResponse"> & {
    /**
     * Methods is a list of methods public callable
     *
     * @generated from field: repeated string methods = 1;
     */
    methods: string[];
};
/**
 * Describes the message fits.api.v1.MethodServiceListResponse.
 * Use `create(MethodServiceListResponseSchema)` to create a new message.
 */
export declare const MethodServiceListResponseSchema: GenMessage<MethodServiceListResponse>;
/**
 * MethodServiceTokenScopedListRequest is the request payload for listing all methods callable with the token present in the request.
 *
 * @generated from message fits.api.v1.MethodServiceTokenScopedListRequest
 */
export type MethodServiceTokenScopedListRequest = Message<"fits.api.v1.MethodServiceTokenScopedListRequest"> & {};
/**
 * Describes the message fits.api.v1.MethodServiceTokenScopedListRequest.
 * Use `create(MethodServiceTokenScopedListRequestSchema)` to create a new message.
 */
export declare const MethodServiceTokenScopedListRequestSchema: GenMessage<MethodServiceTokenScopedListRequest>;
/**
 * MethodServiceTokenScopedListResponse is the response payload which contains the permissions of the given token.
 * The caller evaluates a method on a scope path with the shared permission check of the api, see the permissions package.
 *
 * @generated from message fits.api.v1.MethodServiceTokenScopedListResponse
 */
export type MethodServiceTokenScopedListResponse = Message<"fits.api.v1.MethodServiceTokenScopedListResponse"> & {
    /**
     * Grants are the permissions of the token owner per scope path, each binding resolved from the role catalog
     * and intersected with the restrictions of a scoped api key.
     *
     * @generated from field: repeated fits.api.v1.Grant grants = 6;
     */
    grants: Grant[];
    /**
     * Methods are the public and self visible methods, callable without a scope.
     *
     * @generated from field: repeated string methods = 7;
     */
    methods: string[];
};
/**
 * Describes the message fits.api.v1.MethodServiceTokenScopedListResponse.
 * Use `create(MethodServiceTokenScopedListResponseSchema)` to create a new message.
 */
export declare const MethodServiceTokenScopedListResponseSchema: GenMessage<MethodServiceTokenScopedListResponse>;
/**
 * MethodService provides method discovery operations.
 * Methods are functions in services.
 *
 * @generated from service fits.api.v1.MethodService
 */
export declare const MethodService: GenService<{
    /**
     * Returns the list of all public visible methods.
     *
     * @generated from rpc fits.api.v1.MethodService.List
     */
    list: {
        methodKind: "unary";
        input: typeof MethodServiceListRequestSchema;
        output: typeof MethodServiceListResponseSchema;
    };
    /**
     * TokenScopedList returns all methods callable with the token present in the request.
     *
     * @generated from rpc fits.api.v1.MethodService.TokenScopedList
     */
    tokenScopedList: {
        methodKind: "unary";
        input: typeof MethodServiceTokenScopedListRequestSchema;
        output: typeof MethodServiceTokenScopedListResponseSchema;
    };
}>;
