import type { GenEnum, GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { Meta } from "./common_pb.js";
import type { Grant, RoleBinding } from "./role_pb.js";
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
 * The permissions of a token are given by its role bindings. A binding grants a role of the role catalog
 * on a scope path, a request is allowed if a binding on the scope path of the request or on one of its
 * ancestors contains the permission of the method. The bindings are computed from the groups of the identity provider.
 *
 * A user token is used to authenticate end user requests for example from a cli.
 * User tokens never contain restrictions, the permissions are always derived from the bindings.
 *
 * The api token should be used to authenticate services.
 * An api token may carry restrictions, it can then only use what both the restrictions and the bindings allow.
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
     * Bindings are the role bindings computed from the groups at login.
     *
     * @generated from field: repeated fits.api.v1.RoleBinding bindings = 18;
     */
    bindings: RoleBinding[];
    /**
     * Restrictions limit an api token, it may only use these grants intersected with the bindings.
     * An empty list does not restrict the token.
     *
     * @generated from field: repeated fits.api.v1.Grant restrictions = 19;
     */
    restrictions: Grant[];
};
/**
 * Describes the message fits.api.v1.Token.
 * Use `create(TokenSchema)` to create a new message.
 */
export declare const TokenSchema: GenMessage<Token>;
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
