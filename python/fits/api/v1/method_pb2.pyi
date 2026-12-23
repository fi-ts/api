from fits.api.v1 import common_pb2 as _common_pb2
from fits.api.v1 import role_pb2 as _role_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class MethodServiceListRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class MethodServiceListResponse(_message.Message):
    __slots__ = ("methods",)
    METHODS_FIELD_NUMBER: _ClassVar[int]
    methods: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, methods: _Optional[_Iterable[str]] = ...) -> None: ...

class MethodServiceTokenScopedListRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class MethodServiceTokenScopedListResponse(_message.Message):
    __slots__ = ("grants", "methods")
    GRANTS_FIELD_NUMBER: _ClassVar[int]
    METHODS_FIELD_NUMBER: _ClassVar[int]
    grants: _containers.RepeatedCompositeFieldContainer[_role_pb2.Grant]
    methods: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, grants: _Optional[_Iterable[_Union[_role_pb2.Grant, _Mapping]]] = ..., methods: _Optional[_Iterable[str]] = ...) -> None: ...
