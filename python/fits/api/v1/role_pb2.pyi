from buf.validate import validate_pb2 as _validate_pb2
from fits.api.v1 import common_pb2 as _common_pb2
from fits.api.v1 import predefined_rules_pb2 as _predefined_rules_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class RoleBinding(_message.Message):
    __slots__ = ("role", "scope", "context", "granted_by")
    ROLE_FIELD_NUMBER: _ClassVar[int]
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    CONTEXT_FIELD_NUMBER: _ClassVar[int]
    GRANTED_BY_FIELD_NUMBER: _ClassVar[int]
    role: str
    scope: str
    context: _common_pb2.RoleContext
    granted_by: str
    def __init__(self, role: _Optional[str] = ..., scope: _Optional[str] = ..., context: _Optional[_Union[_common_pb2.RoleContext, str]] = ..., granted_by: _Optional[str] = ...) -> None: ...

class Grant(_message.Message):
    __slots__ = ("scope", "permissions", "context")
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    PERMISSIONS_FIELD_NUMBER: _ClassVar[int]
    CONTEXT_FIELD_NUMBER: _ClassVar[int]
    scope: str
    permissions: _containers.RepeatedScalarFieldContainer[str]
    context: _common_pb2.RoleContext
    def __init__(self, scope: _Optional[str] = ..., permissions: _Optional[_Iterable[str]] = ..., context: _Optional[_Union[_common_pb2.RoleContext, str]] = ...) -> None: ...
