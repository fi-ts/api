from buf.validate import validate_pb2 as _validate_pb2
from fits.api.mvm.v1 import predefined_rules_pb2 as _predefined_rules_pb2
from fits.api.v1 import common_pb2 as _common_pb2
from fits.api.v1 import predefined_rules_pb2 as _predefined_rules_pb2_1
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class Availability(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    AVAILABILITY_UNSPECIFIED: _ClassVar[Availability]
    AVAILABILITY_V0: _ClassVar[Availability]
    AVAILABILITY_V1: _ClassVar[Availability]
    AVAILABILITY_V2: _ClassVar[Availability]
    AVAILABILITY_V3: _ClassVar[Availability]

class ServiceClass(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SERVICE_CLASS_UNSPECIFIED: _ClassVar[ServiceClass]
    SERVICE_CLASS_SZ1: _ClassVar[ServiceClass]
    SERVICE_CLASS_SZ2: _ClassVar[ServiceClass]
    SERVICE_CLASS_SZ3: _ClassVar[ServiceClass]

class State(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    STATE_UNSPECIFIED: _ClassVar[State]
    STATE_CREATING: _ClassVar[State]
    STATE_ACTIVE: _ClassVar[State]
    STATE_UPDATING: _ClassVar[State]
    STATE_DELETED: _ClassVar[State]
    STATE_ERROR: _ClassVar[State]

class DiskType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    DISK_TYPE_UNSPECIFIED: _ClassVar[DiskType]
    DISK_TYPE_OS: _ClassVar[DiskType]
    DISK_TYPE_SYSTEM: _ClassVar[DiskType]
    DISK_TYPE_DATA: _ClassVar[DiskType]
AVAILABILITY_UNSPECIFIED: Availability
AVAILABILITY_V0: Availability
AVAILABILITY_V1: Availability
AVAILABILITY_V2: Availability
AVAILABILITY_V3: Availability
SERVICE_CLASS_UNSPECIFIED: ServiceClass
SERVICE_CLASS_SZ1: ServiceClass
SERVICE_CLASS_SZ2: ServiceClass
SERVICE_CLASS_SZ3: ServiceClass
STATE_UNSPECIFIED: State
STATE_CREATING: State
STATE_ACTIVE: State
STATE_UPDATING: State
STATE_DELETED: State
STATE_ERROR: State
DISK_TYPE_UNSPECIFIED: DiskType
DISK_TYPE_OS: DiskType
DISK_TYPE_SYSTEM: DiskType
DISK_TYPE_DATA: DiskType

class Disk(_message.Message):
    __slots__ = ("uuid", "name", "size_gb", "auto_extend", "mount_point", "disk_type")
    UUID_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    SIZE_GB_FIELD_NUMBER: _ClassVar[int]
    AUTO_EXTEND_FIELD_NUMBER: _ClassVar[int]
    MOUNT_POINT_FIELD_NUMBER: _ClassVar[int]
    DISK_TYPE_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    name: str
    size_gb: int
    auto_extend: bool
    mount_point: str
    disk_type: DiskType
    def __init__(self, uuid: _Optional[str] = ..., name: _Optional[str] = ..., size_gb: _Optional[int] = ..., auto_extend: _Optional[bool] = ..., mount_point: _Optional[str] = ..., disk_type: _Optional[_Union[DiskType, str]] = ...) -> None: ...

class IPAddress(_message.Message):
    __slots__ = ("uuid", "ip_address", "network_interface")
    UUID_FIELD_NUMBER: _ClassVar[int]
    IP_ADDRESS_FIELD_NUMBER: _ClassVar[int]
    NETWORK_INTERFACE_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    ip_address: str
    network_interface: NetworkInterface
    def __init__(self, uuid: _Optional[str] = ..., ip_address: _Optional[str] = ..., network_interface: _Optional[_Union[NetworkInterface, _Mapping]] = ...) -> None: ...

class NetworkInterface(_message.Message):
    __slots__ = ("vlan_uuid", "mac_address")
    VLAN_UUID_FIELD_NUMBER: _ClassVar[int]
    MAC_ADDRESS_FIELD_NUMBER: _ClassVar[int]
    vlan_uuid: str
    mac_address: str
    def __init__(self, vlan_uuid: _Optional[str] = ..., mac_address: _Optional[str] = ...) -> None: ...

class InitialIPAddress(_message.Message):
    __slots__ = ("vlan_uuid",)
    VLAN_UUID_FIELD_NUMBER: _ClassVar[int]
    vlan_uuid: str
    def __init__(self, vlan_uuid: _Optional[str] = ...) -> None: ...

class Status(_message.Message):
    __slots__ = ("state", "info")
    STATE_FIELD_NUMBER: _ClassVar[int]
    INFO_FIELD_NUMBER: _ClassVar[int]
    state: State
    info: str
    def __init__(self, state: _Optional[_Union[State, str]] = ..., info: _Optional[str] = ...) -> None: ...

class Backup(_message.Message):
    __slots__ = ("enabled",)
    ENABLED_FIELD_NUMBER: _ClassVar[int]
    enabled: bool
    def __init__(self, enabled: _Optional[bool] = ...) -> None: ...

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
    backup: Backup
    status: Status
    availability: Availability
    service_class: ServiceClass
    ldap_uuid: str
    ldap_fqdn: str
    disks: _containers.RepeatedCompositeFieldContainer[Disk]
    ip_addresses: _containers.RepeatedCompositeFieldContainer[IPAddress]
    order_reference: str
    def __init__(self, uuid: _Optional[str] = ..., meta: _Optional[_Union[_common_pb2.Meta, _Mapping]] = ..., fqdn: _Optional[str] = ..., tenant: _Optional[str] = ..., project_uuid: _Optional[str] = ..., os_uuid: _Optional[str] = ..., location_uuid: _Optional[str] = ..., contact_uuid: _Optional[str] = ..., cpu: _Optional[int] = ..., ram_gb: _Optional[int] = ..., backup: _Optional[_Union[Backup, _Mapping]] = ..., status: _Optional[_Union[Status, _Mapping]] = ..., availability: _Optional[_Union[Availability, str]] = ..., service_class: _Optional[_Union[ServiceClass, str]] = ..., ldap_uuid: _Optional[str] = ..., ldap_fqdn: _Optional[str] = ..., disks: _Optional[_Iterable[_Union[Disk, _Mapping]]] = ..., ip_addresses: _Optional[_Iterable[_Union[IPAddress, _Mapping]]] = ..., order_reference: _Optional[str] = ...) -> None: ...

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
    backup: Backup
    availability: Availability
    service_class: ServiceClass
    ldap_uuid: str
    disks: _containers.RepeatedCompositeFieldContainer[Disk]
    initial_ip_address: InitialIPAddress
    def __init__(self, project_uuid: _Optional[str] = ..., name_code: _Optional[str] = ..., os_uuid: _Optional[str] = ..., location_uuid: _Optional[str] = ..., contact_uuid: _Optional[str] = ..., cpu: _Optional[int] = ..., ram_gb: _Optional[int] = ..., order_reference: _Optional[str] = ..., labels: _Optional[_Union[_common_pb2.Labels, _Mapping]] = ..., backup: _Optional[_Union[Backup, _Mapping]] = ..., availability: _Optional[_Union[Availability, str]] = ..., service_class: _Optional[_Union[ServiceClass, str]] = ..., ldap_uuid: _Optional[str] = ..., disks: _Optional[_Iterable[_Union[Disk, _Mapping]]] = ..., initial_ip_address: _Optional[_Union[InitialIPAddress, _Mapping]] = ...) -> None: ...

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
