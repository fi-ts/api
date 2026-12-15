from buf.validate import validate_pb2 as _validate_pb2
from fits.api.mvm.v1 import mvm_pb2 as _mvm_pb2
from fits.api.mvm.v1 import predefined_rules_pb2 as _predefined_rules_pb2
from fits.api.v1 import common_pb2 as _common_pb2
from fits.api.v1 import predefined_rules_pb2 as _predefined_rules_pb2_1
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ManagedVMContainer(_message.Message):
    __slots__ = ("uuid", "meta", "fqdn", "tenant", "project_uuid", "os_uuid", "location_uuid", "contact_uuid", "cpu", "ram_gb", "backup", "status", "availability", "service_class", "ldap_uuid", "ldap_fqdn", "disks", "ip_addresses", "order_reference")
    UUID_FIELD_NUMBER: _ClassVar[int]
    META_FIELD_NUMBER: _ClassVar[int]
    FQDN_FIELD_NUMBER: _ClassVar[int]
    TENANT_FIELD_NUMBER: _ClassVar[int]
    PROJECT_UUID_FIELD_NUMBER: _ClassVar[int]
    OS_UUID_FIELD_NUMBER: _ClassVar[int]
    LOCATION_UUID_FIELD_NUMBER: _ClassVar[int]
    CONTACT_UUID_FIELD_NUMBER: _ClassVar[int]
    CPU_FIELD_NUMBER: _ClassVar[int]
    RAM_GB_FIELD_NUMBER: _ClassVar[int]
    BACKUP_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    AVAILABILITY_FIELD_NUMBER: _ClassVar[int]
    SERVICE_CLASS_FIELD_NUMBER: _ClassVar[int]
    LDAP_UUID_FIELD_NUMBER: _ClassVar[int]
    LDAP_FQDN_FIELD_NUMBER: _ClassVar[int]
    DISKS_FIELD_NUMBER: _ClassVar[int]
    IP_ADDRESSES_FIELD_NUMBER: _ClassVar[int]
    ORDER_REFERENCE_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    meta: _common_pb2.Meta
    fqdn: str
    tenant: str
    project_uuid: str
    os_uuid: str
    location_uuid: str
    contact_uuid: str
    cpu: int
    ram_gb: int
    backup: _mvm_pb2.Backup
    status: _mvm_pb2.Status
    availability: _mvm_pb2.Availability
    service_class: _mvm_pb2.ServiceClass
    ldap_uuid: str
    ldap_fqdn: str
    disks: _containers.RepeatedCompositeFieldContainer[_mvm_pb2.LinuxDisk]
    ip_addresses: _containers.RepeatedCompositeFieldContainer[_mvm_pb2.IPAddress]
    order_reference: str
    def __init__(self, uuid: _Optional[str] = ..., meta: _Optional[_Union[_common_pb2.Meta, _Mapping]] = ..., fqdn: _Optional[str] = ..., tenant: _Optional[str] = ..., project_uuid: _Optional[str] = ..., os_uuid: _Optional[str] = ..., location_uuid: _Optional[str] = ..., contact_uuid: _Optional[str] = ..., cpu: _Optional[int] = ..., ram_gb: _Optional[int] = ..., backup: _Optional[_Union[_mvm_pb2.Backup, _Mapping]] = ..., status: _Optional[_Union[_mvm_pb2.Status, _Mapping]] = ..., availability: _Optional[_Union[_mvm_pb2.Availability, str]] = ..., service_class: _Optional[_Union[_mvm_pb2.ServiceClass, str]] = ..., ldap_uuid: _Optional[str] = ..., ldap_fqdn: _Optional[str] = ..., disks: _Optional[_Iterable[_Union[_mvm_pb2.LinuxDisk, _Mapping]]] = ..., ip_addresses: _Optional[_Iterable[_Union[_mvm_pb2.IPAddress, _Mapping]]] = ..., order_reference: _Optional[str] = ...) -> None: ...

class MVMCServiceGetRequest(_message.Message):
    __slots__ = ("uuid", "project_uuid")
    UUID_FIELD_NUMBER: _ClassVar[int]
    PROJECT_UUID_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    project_uuid: str
    def __init__(self, uuid: _Optional[str] = ..., project_uuid: _Optional[str] = ...) -> None: ...

class MVMCServiceGetResponse(_message.Message):
    __slots__ = ("mvmc",)
    MVMC_FIELD_NUMBER: _ClassVar[int]
    mvmc: ManagedVMContainer
    def __init__(self, mvmc: _Optional[_Union[ManagedVMContainer, _Mapping]] = ...) -> None: ...

class MVMCServiceListRequest(_message.Message):
    __slots__ = ("project_uuid",)
    PROJECT_UUID_FIELD_NUMBER: _ClassVar[int]
    project_uuid: str
    def __init__(self, project_uuid: _Optional[str] = ...) -> None: ...

class MVMCServiceListResponse(_message.Message):
    __slots__ = ("mvmcs",)
    MVMCS_FIELD_NUMBER: _ClassVar[int]
    mvmcs: _containers.RepeatedCompositeFieldContainer[ManagedVMContainer]
    def __init__(self, mvmcs: _Optional[_Iterable[_Union[ManagedVMContainer, _Mapping]]] = ...) -> None: ...

class MVMCServiceCreateRequest(_message.Message):
    __slots__ = ("project_uuid", "name_code", "os_uuid", "location_uuid", "contact_uuid", "cpu", "ram_gb", "order_reference", "labels", "backup", "availability", "service_class", "ldap_uuid", "disks", "initial_ip_address")
    PROJECT_UUID_FIELD_NUMBER: _ClassVar[int]
    NAME_CODE_FIELD_NUMBER: _ClassVar[int]
    OS_UUID_FIELD_NUMBER: _ClassVar[int]
    LOCATION_UUID_FIELD_NUMBER: _ClassVar[int]
    CONTACT_UUID_FIELD_NUMBER: _ClassVar[int]
    CPU_FIELD_NUMBER: _ClassVar[int]
    RAM_GB_FIELD_NUMBER: _ClassVar[int]
    ORDER_REFERENCE_FIELD_NUMBER: _ClassVar[int]
    LABELS_FIELD_NUMBER: _ClassVar[int]
    BACKUP_FIELD_NUMBER: _ClassVar[int]
    AVAILABILITY_FIELD_NUMBER: _ClassVar[int]
    SERVICE_CLASS_FIELD_NUMBER: _ClassVar[int]
    LDAP_UUID_FIELD_NUMBER: _ClassVar[int]
    DISKS_FIELD_NUMBER: _ClassVar[int]
    INITIAL_IP_ADDRESS_FIELD_NUMBER: _ClassVar[int]
    project_uuid: str
    name_code: str
    os_uuid: str
    location_uuid: str
    contact_uuid: str
    cpu: int
    ram_gb: int
    order_reference: str
    labels: _common_pb2.Labels
    backup: _mvm_pb2.Backup
    availability: _mvm_pb2.Availability
    service_class: _mvm_pb2.ServiceClass
    ldap_uuid: str
    disks: _containers.RepeatedCompositeFieldContainer[_mvm_pb2.LinuxDisk]
    initial_ip_address: _mvm_pb2.InitialIPAddress
    def __init__(self, project_uuid: _Optional[str] = ..., name_code: _Optional[str] = ..., os_uuid: _Optional[str] = ..., location_uuid: _Optional[str] = ..., contact_uuid: _Optional[str] = ..., cpu: _Optional[int] = ..., ram_gb: _Optional[int] = ..., order_reference: _Optional[str] = ..., labels: _Optional[_Union[_common_pb2.Labels, _Mapping]] = ..., backup: _Optional[_Union[_mvm_pb2.Backup, _Mapping]] = ..., availability: _Optional[_Union[_mvm_pb2.Availability, str]] = ..., service_class: _Optional[_Union[_mvm_pb2.ServiceClass, str]] = ..., ldap_uuid: _Optional[str] = ..., disks: _Optional[_Iterable[_Union[_mvm_pb2.LinuxDisk, _Mapping]]] = ..., initial_ip_address: _Optional[_Union[_mvm_pb2.InitialIPAddress, _Mapping]] = ...) -> None: ...

class MVMCServiceCreateResponse(_message.Message):
    __slots__ = ("uuid",)
    UUID_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    def __init__(self, uuid: _Optional[str] = ...) -> None: ...

class MVMCServiceValidateCreateRequest(_message.Message):
    __slots__ = ("create",)
    CREATE_FIELD_NUMBER: _ClassVar[int]
    create: MVMCServiceCreateRequest
    def __init__(self, create: _Optional[_Union[MVMCServiceCreateRequest, _Mapping]] = ...) -> None: ...

class MVMCServiceValidateCreateResponse(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class MVMCServiceDeleteRequest(_message.Message):
    __slots__ = ("uuid", "project_uuid", "order_reference")
    UUID_FIELD_NUMBER: _ClassVar[int]
    PROJECT_UUID_FIELD_NUMBER: _ClassVar[int]
    ORDER_REFERENCE_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    project_uuid: str
    order_reference: str
    def __init__(self, uuid: _Optional[str] = ..., project_uuid: _Optional[str] = ..., order_reference: _Optional[str] = ...) -> None: ...

class MVMCServiceDeleteResponse(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class MVMCServiceValidateDeleteRequest(_message.Message):
    __slots__ = ("delete",)
    DELETE_FIELD_NUMBER: _ClassVar[int]
    delete: MVMCServiceDeleteRequest
    def __init__(self, delete: _Optional[_Union[MVMCServiceDeleteRequest, _Mapping]] = ...) -> None: ...

class MVMCServiceValidateDeleteResponse(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...
