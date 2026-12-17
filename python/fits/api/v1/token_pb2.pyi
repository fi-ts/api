import datetime

from buf.validate import validate_pb2 as _validate_pb2
from fits.api.v1 import common_pb2 as _common_pb2
from fits.api.v1 import predefined_rules_pb2 as _predefined_rules_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class TokenType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    TOKEN_TYPE_UNSPECIFIED: _ClassVar[TokenType]
    TOKEN_TYPE_API: _ClassVar[TokenType]
    TOKEN_TYPE_USER: _ClassVar[TokenType]
TOKEN_TYPE_UNSPECIFIED: TokenType
TOKEN_TYPE_API: TokenType
TOKEN_TYPE_USER: TokenType

class Token(_message.Message):
    __slots__ = ("uuid", "user", "meta", "description", "permissions", "expires", "issued_at", "token_type", "project_roles", "tenant_roles", "raw_roles", "name", "email", "first_name", "last_name", "resource_roles", "product_roles")
    class ProjectRolesEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: ProjectAssignment
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[ProjectAssignment, _Mapping]] = ...) -> None: ...
    class TenantRolesEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: TenantAssignment
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[TenantAssignment, _Mapping]] = ...) -> None: ...
    UUID_FIELD_NUMBER: _ClassVar[int]
    USER_FIELD_NUMBER: _ClassVar[int]
    META_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    PERMISSIONS_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_FIELD_NUMBER: _ClassVar[int]
    ISSUED_AT_FIELD_NUMBER: _ClassVar[int]
    TOKEN_TYPE_FIELD_NUMBER: _ClassVar[int]
    PROJECT_ROLES_FIELD_NUMBER: _ClassVar[int]
    TENANT_ROLES_FIELD_NUMBER: _ClassVar[int]
    RAW_ROLES_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    EMAIL_FIELD_NUMBER: _ClassVar[int]
    FIRST_NAME_FIELD_NUMBER: _ClassVar[int]
    LAST_NAME_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_ROLES_FIELD_NUMBER: _ClassVar[int]
    PRODUCT_ROLES_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    user: str
    meta: _common_pb2.Meta
    description: str
    permissions: _containers.RepeatedCompositeFieldContainer[PermissionsByVisibility]
    expires: _timestamp_pb2.Timestamp
    issued_at: _timestamp_pb2.Timestamp
    token_type: TokenType
    project_roles: _containers.MessageMap[str, ProjectAssignment]
    tenant_roles: _containers.MessageMap[str, TenantAssignment]
    raw_roles: _containers.RepeatedScalarFieldContainer[str]
    name: str
    email: str
    first_name: str
    last_name: str
    resource_roles: _containers.RepeatedCompositeFieldContainer[_common_pb2.ResourceRoleAssignment]
    product_roles: _containers.RepeatedCompositeFieldContainer[_common_pb2.ProductRoleAssignment]
    def __init__(self, uuid: _Optional[str] = ..., user: _Optional[str] = ..., meta: _Optional[_Union[_common_pb2.Meta, _Mapping]] = ..., description: _Optional[str] = ..., permissions: _Optional[_Iterable[_Union[PermissionsByVisibility, _Mapping]]] = ..., expires: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., issued_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., token_type: _Optional[_Union[TokenType, str]] = ..., project_roles: _Optional[_Mapping[str, ProjectAssignment]] = ..., tenant_roles: _Optional[_Mapping[str, TenantAssignment]] = ..., raw_roles: _Optional[_Iterable[str]] = ..., name: _Optional[str] = ..., email: _Optional[str] = ..., first_name: _Optional[str] = ..., last_name: _Optional[str] = ..., resource_roles: _Optional[_Iterable[_Union[_common_pb2.ResourceRoleAssignment, _Mapping]]] = ..., product_roles: _Optional[_Iterable[_Union[_common_pb2.ProductRoleAssignment, _Mapping]]] = ...) -> None: ...

class ProjectAssignment(_message.Message):
    __slots__ = ("role", "context")
    ROLE_FIELD_NUMBER: _ClassVar[int]
    CONTEXT_FIELD_NUMBER: _ClassVar[int]
    role: _common_pb2.ProjectRole
    context: _common_pb2.RoleContext
    def __init__(self, role: _Optional[_Union[_common_pb2.ProjectRole, str]] = ..., context: _Optional[_Union[_common_pb2.RoleContext, str]] = ...) -> None: ...

class TenantAssignment(_message.Message):
    __slots__ = ("role", "context")
    ROLE_FIELD_NUMBER: _ClassVar[int]
    CONTEXT_FIELD_NUMBER: _ClassVar[int]
    role: _common_pb2.TenantRole
    context: _common_pb2.RoleContext
    def __init__(self, role: _Optional[_Union[_common_pb2.TenantRole, str]] = ..., context: _Optional[_Union[_common_pb2.RoleContext, str]] = ...) -> None: ...

class MethodPermission(_message.Message):
    __slots__ = ("subject", "methods")
    SUBJECT_FIELD_NUMBER: _ClassVar[int]
    METHODS_FIELD_NUMBER: _ClassVar[int]
    subject: str
    methods: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, subject: _Optional[str] = ..., methods: _Optional[_Iterable[str]] = ...) -> None: ...

class PermissionsByVisibility(_message.Message):
    __slots__ = ("public", "self", "project", "tenant", "resource")
    PUBLIC_FIELD_NUMBER: _ClassVar[int]
    SELF_FIELD_NUMBER: _ClassVar[int]
    PROJECT_FIELD_NUMBER: _ClassVar[int]
    TENANT_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    public: PublicPermissions
    self: SelfPermissions
    project: ProjectPermissions
    tenant: TenantPermissions
    resource: ResourcePermissions
    def __init__(self_, public: _Optional[_Union[PublicPermissions, _Mapping]] = ..., self: _Optional[_Union[SelfPermissions, _Mapping]] = ..., project: _Optional[_Union[ProjectPermissions, _Mapping]] = ..., tenant: _Optional[_Union[TenantPermissions, _Mapping]] = ..., resource: _Optional[_Union[ResourcePermissions, _Mapping]] = ...) -> None: ...

class PublicPermissions(_message.Message):
    __slots__ = ("methods",)
    METHODS_FIELD_NUMBER: _ClassVar[int]
    methods: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, methods: _Optional[_Iterable[str]] = ...) -> None: ...

class SelfPermissions(_message.Message):
    __slots__ = ("methods",)
    METHODS_FIELD_NUMBER: _ClassVar[int]
    methods: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, methods: _Optional[_Iterable[str]] = ...) -> None: ...

class ProjectPermissions(_message.Message):
    __slots__ = ("project", "methods")
    PROJECT_FIELD_NUMBER: _ClassVar[int]
    METHODS_FIELD_NUMBER: _ClassVar[int]
    project: str
    methods: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, project: _Optional[str] = ..., methods: _Optional[_Iterable[str]] = ...) -> None: ...

class TenantPermissions(_message.Message):
    __slots__ = ("login", "methods")
    LOGIN_FIELD_NUMBER: _ClassVar[int]
    METHODS_FIELD_NUMBER: _ClassVar[int]
    login: str
    methods: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, login: _Optional[str] = ..., methods: _Optional[_Iterable[str]] = ...) -> None: ...

class ResourcePermissions(_message.Message):
    __slots__ = ("resource_type", "resource_id", "project_uuid", "namespace", "methods", "tenant")
    RESOURCE_TYPE_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_ID_FIELD_NUMBER: _ClassVar[int]
    PROJECT_UUID_FIELD_NUMBER: _ClassVar[int]
    NAMESPACE_FIELD_NUMBER: _ClassVar[int]
    METHODS_FIELD_NUMBER: _ClassVar[int]
    TENANT_FIELD_NUMBER: _ClassVar[int]
    resource_type: _common_pb2.ResourceType
    resource_id: str
    project_uuid: str
    namespace: str
    methods: _containers.RepeatedScalarFieldContainer[str]
    tenant: str
    def __init__(self, resource_type: _Optional[_Union[_common_pb2.ResourceType, str]] = ..., resource_id: _Optional[str] = ..., project_uuid: _Optional[str] = ..., namespace: _Optional[str] = ..., methods: _Optional[_Iterable[str]] = ..., tenant: _Optional[str] = ...) -> None: ...

class TokenServiceListRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class TokenServiceListResponse(_message.Message):
    __slots__ = ("tokens",)
    TOKENS_FIELD_NUMBER: _ClassVar[int]
    tokens: _containers.RepeatedCompositeFieldContainer[Token]
    def __init__(self, tokens: _Optional[_Iterable[_Union[Token, _Mapping]]] = ...) -> None: ...

class TokenServiceRevokeRequest(_message.Message):
    __slots__ = ("uuid",)
    UUID_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    def __init__(self, uuid: _Optional[str] = ...) -> None: ...

class TokenServiceRevokeResponse(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class TokenServiceGetRequest(_message.Message):
    __slots__ = ("uuid",)
    UUID_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    def __init__(self, uuid: _Optional[str] = ...) -> None: ...

class TokenServiceGetResponse(_message.Message):
    __slots__ = ("token",)
    TOKEN_FIELD_NUMBER: _ClassVar[int]
    token: Token
    def __init__(self, token: _Optional[_Union[Token, _Mapping]] = ...) -> None: ...
