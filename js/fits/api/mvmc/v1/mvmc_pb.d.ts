import type { GenEnum, GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { Labels, Meta } from "../../v1/common_pb.js";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file fits/api/mvmc/v1/mvmc.proto.
 */
export declare const file_fits_api_mvmc_v1_mvmc: GenFile;
/**
 * Disk configuration of a MVMC. MVMCs run on Linux, so a disk has a mount
 * point. See DiskType for the kinds of disks (os, system, data) and their
 * lifecycle rules.
 *
 * @generated from message fits.api.mvmc.v1.Disk
 */
export type Disk = Message<"fits.api.mvmc.v1.Disk"> & {
    /**
     * UUID of the disk; set for existing disks, unset for new ones.
     *
     * @generated from field: optional string uuid = 1;
     */
    uuid?: string | undefined;
    /**
     * Name of the disk.
     *
     * @generated from field: string name = 2;
     */
    name: string;
    /**
     * Size of the disk in GiB.
     *
     * @generated from field: uint64 size_gb = 3;
     */
    sizeGb: bigint;
    /**
     * Whether the disk grows automatically when space runs low.
     *
     * @generated from field: optional bool auto_extend = 4;
     */
    autoExtend?: boolean | undefined;
    /**
     * Mount point (e.g. "/data/app"). Fixed to "/appdata" for the system disk;
     * any absolute path allowed by the upstream for data disks.
     *
     * @generated from field: optional string mount_point = 5;
     */
    mountPoint?: string | undefined;
    /**
     * Kind of the disk; determines which operations are allowed on it.
     * Provided by the client in create requests and populated by the API in
     * responses.
     *
     * @generated from field: optional fits.api.mvmc.v1.DiskType disk_type = 6;
     */
    diskType?: DiskType | undefined;
};
/**
 * Describes the message fits.api.mvmc.v1.Disk.
 * Use `create(DiskSchema)` to create a new message.
 */
export declare const DiskSchema: GenMessage<Disk>;
/**
 * An IPv4 address of a MVMC. IPv4 only; IPv6 is not yet supported.
 *
 * @generated from message fits.api.mvmc.v1.IPAddress
 */
export type IPAddress = Message<"fits.api.mvmc.v1.IPAddress"> & {
    /**
     * UUID of this IP address.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * The IPv4 address.
     *
     * @generated from field: string ip_address = 2;
     */
    ipAddress: string;
    /**
     * The network interface this IP address is bound to.
     *
     * @generated from field: fits.api.mvmc.v1.NetworkInterface network_interface = 3;
     */
    networkInterface?: NetworkInterface | undefined;
};
/**
 * Describes the message fits.api.mvmc.v1.IPAddress.
 * Use `create(IPAddressSchema)` to create a new message.
 */
export declare const IPAddressSchema: GenMessage<IPAddress>;
/**
 * A network interface of a MVMC.
 *
 * @generated from message fits.api.mvmc.v1.NetworkInterface
 */
export type NetworkInterface = Message<"fits.api.mvmc.v1.NetworkInterface"> & {
    /**
     * UUID of the VLAN.
     *
     * @generated from field: string vlan_uuid = 1;
     */
    vlanUuid: string;
    /**
     * MAC address of this interface.
     * Unset for additional IP addresses that share an existing interface.
     *
     * @generated from field: optional string mac_address = 2;
     */
    macAddress?: string | undefined;
};
/**
 * Describes the message fits.api.mvmc.v1.NetworkInterface.
 * Use `create(NetworkInterfaceSchema)` to create a new message.
 */
export declare const NetworkInterfaceSchema: GenMessage<NetworkInterface>;
/**
 * The InitialIPAddress needs to be provided at creation of a MVMC.
 * It provides the UUID of the target VLAN for the MVMC's first IP address.
 * The created MVMC comes with an IPAddress on a network interface connected
 * to this VLAN.
 *
 * @generated from message fits.api.mvmc.v1.InitialIPAddress
 */
export type InitialIPAddress = Message<"fits.api.mvmc.v1.InitialIPAddress"> & {
    /**
     * UUID of the VLAN.
     *
     * @generated from field: string vlan_uuid = 1;
     */
    vlanUuid: string;
};
/**
 * Describes the message fits.api.mvmc.v1.InitialIPAddress.
 * Use `create(InitialIPAddressSchema)` to create a new message.
 */
export declare const InitialIPAddressSchema: GenMessage<InitialIPAddress>;
/**
 * The status of the MVMC.
 *
 * @generated from message fits.api.mvmc.v1.Status
 */
export type Status = Message<"fits.api.mvmc.v1.Status"> & {
    /**
     * State of the MVMC.
     *
     * @generated from field: fits.api.mvmc.v1.State state = 1;
     */
    state: State;
    /**
     * Additional information about the current status.
     *
     * @generated from field: string info = 2;
     */
    info: string;
};
/**
 * Describes the message fits.api.mvmc.v1.Status.
 * Use `create(StatusSchema)` to create a new message.
 */
export declare const StatusSchema: GenMessage<Status>;
/**
 * Backup configuration of a MVMC.
 * Modeled as a message so that backup options (e.g. retention or schedule)
 * can be added later without breaking the API.
 *
 * @generated from message fits.api.mvmc.v1.Backup
 */
export type Backup = Message<"fits.api.mvmc.v1.Backup"> & {
    /**
     * Whether backup is enabled.
     *
     * @generated from field: bool enabled = 1;
     */
    enabled: boolean;
};
/**
 * Describes the message fits.api.mvmc.v1.Backup.
 * Use `create(BackupSchema)` to create a new message.
 */
export declare const BackupSchema: GenMessage<Backup>;
/**
 * ManagedVMContainer is a managed VM container as returned by the API.
 *
 * @generated from message fits.api.mvmc.v1.ManagedVMContainer
 */
export type ManagedVMContainer = Message<"fits.api.mvmc.v1.ManagedVMContainer"> & {
    /**
     * UUID of this MVMC.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * Metadata for this MVMC.
     *
     * @generated from field: fits.api.v1.Meta meta = 2;
     */
    meta?: Meta | undefined;
    /**
     * FQDN of the MVMC, derived from the name at creation or generated by the backend.
     *
     * @generated from field: string fqdn = 3;
     */
    fqdn: string;
    /**
     * Tenant this MVMC belongs to.
     *
     * @generated from field: string tenant = 4;
     */
    tenant: string;
    /**
     * UUID of the project this MVMC belongs to.
     *
     * @generated from field: string project_uuid = 5;
     */
    projectUuid: string;
    /**
     * UUID of the OS image installed on the MVMC; resolve the title via the OS endpoint.
     *
     * @generated from field: string os_uuid = 6;
     */
    osUuid: string;
    /**
     * UUID of the datacenter location.
     * Unset while the MVMC is in transition (e.g. being provisioned or moved).
     *
     * @generated from field: optional string location_uuid = 7;
     */
    locationUuid?: string | undefined;
    /**
     * UUID of the contact person responsible for this MVMC.
     *
     * @generated from field: string contact_uuid = 8;
     */
    contactUuid: string;
    /**
     * Number of CPU cores.
     *
     * @generated from field: uint32 cpu = 9;
     */
    cpu: number;
    /**
     * RAM in GiB.
     *
     * @generated from field: uint32 ram_gb = 10;
     */
    ramGb: number;
    /**
     * Backup configuration of the MVMC.
     *
     * @generated from field: fits.api.mvmc.v1.Backup backup = 11;
     */
    backup?: Backup | undefined;
    /**
     * Status of the MVMC.
     *
     * @generated from field: fits.api.mvmc.v1.Status status = 12;
     */
    status?: Status | undefined;
    /**
     * Availability level.
     *
     * @generated from field: fits.api.mvmc.v1.Availability availability = 13;
     */
    availability: Availability;
    /**
     * Service class.
     *
     * @generated from field: fits.api.mvmc.v1.ServiceClass service_class = 14;
     */
    serviceClass: ServiceClass;
    /**
     * UUID of the LDAP directory the MVMC is integrated with.
     *
     * @generated from field: string ldap_uuid = 15;
     */
    ldapUuid: string;
    /**
     * FQDN of the LDAP directory the MVMC is integrated with.
     *
     * @generated from field: string ldap_fqdn = 16;
     */
    ldapFqdn: string;
    /**
     * Disks configured on the MVMC. See DiskType for the kinds of disks.
     *
     * @generated from field: repeated fits.api.mvmc.v1.Disk disks = 17;
     */
    disks: Disk[];
    /**
     * IP addresses attached to the MVMC (IPv4 only).
     * At least one of them is bound to a network interface with its own MAC
     * address; additional IP addresses share an existing interface.
     *
     * @generated from field: repeated fits.api.mvmc.v1.IPAddress ip_addresses = 18;
     */
    ipAddresses: IPAddress[];
    /**
     * Customer reference provided by the user, e.g. a ticket ID.
     *
     * @generated from field: string order_reference = 19;
     */
    orderReference: string;
};
/**
 * Describes the message fits.api.mvmc.v1.ManagedVMContainer.
 * Use `create(ManagedVMContainerSchema)` to create a new message.
 */
export declare const ManagedVMContainerSchema: GenMessage<ManagedVMContainer>;
/**
 * Request to get a MVMC by UUID.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceGetRequest
 */
export type MVMCServiceGetRequest = Message<"fits.api.mvmc.v1.MVMCServiceGetRequest"> & {
    /**
     * UUID of the MVMC.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * UUID of the project this MVMC belongs to.
     *
     * @generated from field: string project_uuid = 2;
     */
    projectUuid: string;
};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceGetRequest.
 * Use `create(MVMCServiceGetRequestSchema)` to create a new message.
 */
export declare const MVMCServiceGetRequestSchema: GenMessage<MVMCServiceGetRequest>;
/**
 * Response containing the requested MVMC.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceGetResponse
 */
export type MVMCServiceGetResponse = Message<"fits.api.mvmc.v1.MVMCServiceGetResponse"> & {
    /**
     * The MVMC.
     *
     * @generated from field: fits.api.mvmc.v1.ManagedVMContainer mvmc = 1;
     */
    mvmc?: ManagedVMContainer | undefined;
};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceGetResponse.
 * Use `create(MVMCServiceGetResponseSchema)` to create a new message.
 */
export declare const MVMCServiceGetResponseSchema: GenMessage<MVMCServiceGetResponse>;
/**
 * Request to list MVMCs.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceListRequest
 */
export type MVMCServiceListRequest = Message<"fits.api.mvmc.v1.MVMCServiceListRequest"> & {
    /**
     * UUID of the project to list MVMCs for.
     *
     * @generated from field: string project_uuid = 1;
     */
    projectUuid: string;
};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceListRequest.
 * Use `create(MVMCServiceListRequestSchema)` to create a new message.
 */
export declare const MVMCServiceListRequestSchema: GenMessage<MVMCServiceListRequest>;
/**
 * Response containing the list of MVMCs.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceListResponse
 */
export type MVMCServiceListResponse = Message<"fits.api.mvmc.v1.MVMCServiceListResponse"> & {
    /**
     * The MVMC instances.
     *
     * @generated from field: repeated fits.api.mvmc.v1.ManagedVMContainer mvmcs = 1;
     */
    mvmcs: ManagedVMContainer[];
};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceListResponse.
 * Use `create(MVMCServiceListResponseSchema)` to create a new message.
 */
export declare const MVMCServiceListResponseSchema: GenMessage<MVMCServiceListResponse>;
/**
 * Request to create a new MVMC.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceCreateRequest
 */
export type MVMCServiceCreateRequest = Message<"fits.api.mvmc.v1.MVMCServiceCreateRequest"> & {
    /**
     * UUID of the project this MVMC belongs to.
     *
     * @generated from field: string project_uuid = 1;
     */
    projectUuid: string;
    /**
     * Required 4-character code (digits and letters); the FQDN is derived from it.
     *
     * @generated from field: string name_code = 2;
     */
    nameCode: string;
    /**
     * UUID of the operating system image to install.
     *
     * @generated from field: string os_uuid = 3;
     */
    osUuid: string;
    /**
     * UUID of the datacenter location; the MVMC is scheduled into one data center within it.
     *
     * @generated from field: string location_uuid = 4;
     */
    locationUuid: string;
    /**
     * UUID of the contact person responsible for this MVMC.
     *
     * @generated from field: string contact_uuid = 5;
     */
    contactUuid: string;
    /**
     * Number of CPU cores.
     *
     * @generated from field: uint32 cpu = 6;
     */
    cpu: number;
    /**
     * RAM in GiB.
     *
     * @generated from field: uint32 ram_gb = 7;
     */
    ramGb: number;
    /**
     * Customer reference for this operation, e.g. a ticket ID.
     *
     * @generated from field: string order_reference = 8;
     */
    orderReference: string;
    /**
     * Optional key-value labels for this MVMC.
     *
     * @generated from field: fits.api.v1.Labels labels = 9;
     */
    labels?: Labels | undefined;
    /**
     * Backup configuration of the MVMC.
     *
     * @generated from field: fits.api.mvmc.v1.Backup backup = 10;
     */
    backup?: Backup | undefined;
    /**
     * Availability level.
     *
     * @generated from field: fits.api.mvmc.v1.Availability availability = 11;
     */
    availability: Availability;
    /**
     * Service class; only certain combinations with availability are valid.
     *
     * @generated from field: fits.api.mvmc.v1.ServiceClass service_class = 12;
     */
    serviceClass: ServiceClass;
    /**
     * UUID of the LDAP directory the MVMC should integrate with.
     *
     * @generated from field: string ldap_uuid = 13;
     */
    ldapUuid: string;
    /**
     * Disks for the MVMC, excluding the OS disk; must contain exactly one
     * system disk plus any number of data disks (see DiskType).
     *
     * @generated from field: repeated fits.api.mvmc.v1.Disk disks = 14;
     */
    disks: Disk[];
    /**
     * Provides the target VLAN for the initial IP address.
     *
     * @generated from field: fits.api.mvmc.v1.InitialIPAddress initial_ip_address = 15;
     */
    initialIpAddress?: InitialIPAddress | undefined;
};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceCreateRequest.
 * Use `create(MVMCServiceCreateRequestSchema)` to create a new message.
 */
export declare const MVMCServiceCreateRequestSchema: GenMessage<MVMCServiceCreateRequest>;
/**
 * Response for MVMC create requests.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceCreateResponse
 */
export type MVMCServiceCreateResponse = Message<"fits.api.mvmc.v1.MVMCServiceCreateResponse"> & {
    /**
     * UUID of the created MVMC.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceCreateResponse.
 * Use `create(MVMCServiceCreateResponseSchema)` to create a new message.
 */
export declare const MVMCServiceCreateResponseSchema: GenMessage<MVMCServiceCreateResponse>;
/**
 * Request to validate a MVMC create without creating anything.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceValidateCreateRequest
 */
export type MVMCServiceValidateCreateRequest = Message<"fits.api.mvmc.v1.MVMCServiceValidateCreateRequest"> & {
    /**
     * The create request to validate.
     *
     * @generated from field: fits.api.mvmc.v1.MVMCServiceCreateRequest create = 1;
     */
    create?: MVMCServiceCreateRequest | undefined;
};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceValidateCreateRequest.
 * Use `create(MVMCServiceValidateCreateRequestSchema)` to create a new message.
 */
export declare const MVMCServiceValidateCreateRequestSchema: GenMessage<MVMCServiceValidateCreateRequest>;
/**
 * Response for ValidateCreate; violations are returned as an InvalidArgument error.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceValidateCreateResponse
 */
export type MVMCServiceValidateCreateResponse = Message<"fits.api.mvmc.v1.MVMCServiceValidateCreateResponse"> & {};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceValidateCreateResponse.
 * Use `create(MVMCServiceValidateCreateResponseSchema)` to create a new message.
 */
export declare const MVMCServiceValidateCreateResponseSchema: GenMessage<MVMCServiceValidateCreateResponse>;
/**
 * Request to delete a MVMC instance.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceDeleteRequest
 */
export type MVMCServiceDeleteRequest = Message<"fits.api.mvmc.v1.MVMCServiceDeleteRequest"> & {
    /**
     * UUID of the MVMC to delete.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * UUID of the project the MVMC belongs to.
     *
     * @generated from field: string project_uuid = 2;
     */
    projectUuid: string;
    /**
     * Customer reference for this operation, e.g. a ticket ID.
     *
     * @generated from field: string order_reference = 3;
     */
    orderReference: string;
};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceDeleteRequest.
 * Use `create(MVMCServiceDeleteRequestSchema)` to create a new message.
 */
export declare const MVMCServiceDeleteRequestSchema: GenMessage<MVMCServiceDeleteRequest>;
/**
 * Response for Delete; an empty response means the deletion was accepted.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceDeleteResponse
 */
export type MVMCServiceDeleteResponse = Message<"fits.api.mvmc.v1.MVMCServiceDeleteResponse"> & {};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceDeleteResponse.
 * Use `create(MVMCServiceDeleteResponseSchema)` to create a new message.
 */
export declare const MVMCServiceDeleteResponseSchema: GenMessage<MVMCServiceDeleteResponse>;
/**
 * Request to validate a MVMC delete without deleting anything.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceValidateDeleteRequest
 */
export type MVMCServiceValidateDeleteRequest = Message<"fits.api.mvmc.v1.MVMCServiceValidateDeleteRequest"> & {
    /**
     * The delete request to validate.
     *
     * @generated from field: fits.api.mvmc.v1.MVMCServiceDeleteRequest delete = 1;
     */
    delete?: MVMCServiceDeleteRequest | undefined;
};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceValidateDeleteRequest.
 * Use `create(MVMCServiceValidateDeleteRequestSchema)` to create a new message.
 */
export declare const MVMCServiceValidateDeleteRequestSchema: GenMessage<MVMCServiceValidateDeleteRequest>;
/**
 * Response for ValidateDelete; violations are returned as an InvalidArgument error.
 *
 * @generated from message fits.api.mvmc.v1.MVMCServiceValidateDeleteResponse
 */
export type MVMCServiceValidateDeleteResponse = Message<"fits.api.mvmc.v1.MVMCServiceValidateDeleteResponse"> & {};
/**
 * Describes the message fits.api.mvmc.v1.MVMCServiceValidateDeleteResponse.
 * Use `create(MVMCServiceValidateDeleteResponseSchema)` to create a new message.
 */
export declare const MVMCServiceValidateDeleteResponseSchema: GenMessage<MVMCServiceValidateDeleteResponse>;
/**
 * Availability specifies the availability level of a MVMC; higher value = higher availability.
 *
 * @generated from enum fits.api.mvmc.v1.Availability
 */
export declare enum Availability {
    /**
     * AVAILABILITY_UNSPECIFIED is not specified.
     *
     * @generated from enum value: AVAILABILITY_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * AVAILABILITY_V0 is availability level V0.
     *
     * @generated from enum value: AVAILABILITY_V0 = 1;
     */
    V0 = 1,
    /**
     * AVAILABILITY_V1 is availability level V1.
     *
     * @generated from enum value: AVAILABILITY_V1 = 2;
     */
    V1 = 2,
    /**
     * AVAILABILITY_V2 is availability level V2.
     *
     * @generated from enum value: AVAILABILITY_V2 = 3;
     */
    V2 = 3,
    /**
     * AVAILABILITY_V3 is availability level V3.
     *
     * @generated from enum value: AVAILABILITY_V3 = 4;
     */
    V3 = 4
}
/**
 * Describes the enum fits.api.mvmc.v1.Availability.
 */
export declare const AvailabilitySchema: GenEnum<Availability>;
/**
 * ServiceClass specifies the service tier of a MVMC; higher value = higher tier.
 * Only certain combinations with Availability are valid.
 *
 * @generated from enum fits.api.mvmc.v1.ServiceClass
 */
export declare enum ServiceClass {
    /**
     * SERVICE_CLASS_UNSPECIFIED is not specified.
     *
     * @generated from enum value: SERVICE_CLASS_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * SERVICE_CLASS_SZ1 is service class SZ1.
     *
     * @generated from enum value: SERVICE_CLASS_SZ1 = 1;
     */
    SZ1 = 1,
    /**
     * SERVICE_CLASS_SZ2 is service class SZ2.
     *
     * @generated from enum value: SERVICE_CLASS_SZ2 = 2;
     */
    SZ2 = 2,
    /**
     * SERVICE_CLASS_SZ3 is service class SZ3.
     *
     * @generated from enum value: SERVICE_CLASS_SZ3 = 3;
     */
    SZ3 = 3
}
/**
 * Describes the enum fits.api.mvmc.v1.ServiceClass.
 */
export declare const ServiceClassSchema: GenEnum<ServiceClass>;
/**
 * State specifies the current state of a MVMC.
 *
 * @generated from enum fits.api.mvmc.v1.State
 */
export declare enum State {
    /**
     * STATE_UNSPECIFIED is not specified.
     *
     * @generated from enum value: STATE_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * STATE_CREATING: the MVMC hostname is reserved and provisioning has started.
     *
     * @generated from enum value: STATE_CREATING = 1;
     */
    CREATING = 1,
    /**
     * STATE_ACTIVE: the MVMC is active.
     *
     * @generated from enum value: STATE_ACTIVE = 2;
     */
    ACTIVE = 2,
    /**
     * STATE_UPDATING: there is an ongoing operation for the MVMC.
     *
     * @generated from enum value: STATE_UPDATING = 3;
     */
    UPDATING = 3,
    /**
     * STATE_DELETED: the MVMC is deleted.
     *
     * @generated from enum value: STATE_DELETED = 4;
     */
    DELETED = 4,
    /**
     * STATE_ERROR: the exact error status is derived from the request type.
     *
     * @generated from enum value: STATE_ERROR = 5;
     */
    ERROR = 5
}
/**
 * Describes the enum fits.api.mvmc.v1.State.
 */
export declare const StateSchema: GenEnum<State>;
/**
 * DiskType classifies a MVMC disk by its lifecycle rules.
 * The upstream API returns every disk of a MVMC, including the
 * backend-provisioned OS disk, so that oversized OS disks stay billable.
 *
 * Lifecycle per kind:
 *   - OS: provisioned by the backend and never part of a create request;
 *     never deletable.
 *   - SYSTEM: exactly one per MVMC, with the fixed mount point /appdata; must
 *     be included in the create request; never deletable.
 *   - DATA: fully controllable (mount point, size, auto-extend); may be
 *     included in the create request.
 *
 * These rules are enforced by the upstream API (e.g. duplicate mount points,
 * deleting a system disk); fco-api does not re-validate them locally and
 * surfaces upstream violations as InvalidArgument errors. Use the Validate*
 * RPCs to pre-check a request against the upstream rules.
 *
 * @generated from enum fits.api.mvmc.v1.DiskType
 */
export declare enum DiskType {
    /**
     * DISK_TYPE_UNSPECIFIED is not specified.
     *
     * @generated from enum value: DISK_TYPE_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * DISK_TYPE_OS is the operating system disk; provisioned by the backend,
     * never deletable.
     *
     * @generated from enum value: DISK_TYPE_OS = 1;
     */
    OS = 1,
    /**
     * DISK_TYPE_SYSTEM is the additional system disk (/appdata); the mount
     * point is fixed, never deletable.
     *
     * @generated from enum value: DISK_TYPE_SYSTEM = 2;
     */
    SYSTEM = 2,
    /**
     * DISK_TYPE_DATA is a user-managed data disk; fully controllable.
     *
     * @generated from enum value: DISK_TYPE_DATA = 3;
     */
    DATA = 3
}
/**
 * Describes the enum fits.api.mvmc.v1.DiskType.
 */
export declare const DiskTypeSchema: GenEnum<DiskType>;
/**
 * MVMCService provides managed VM container (MVMC) operations.
 *
 * A MVMC is a managed Linux host that runs containers. It is its own product
 * with its own types. The lookup services for OS images, locations, VLANs,
 * LDAP directories and contacts are shared with the managed VM (MVM) API in
 * fits.api.mvm.v1, and so are its predefined validation rules.
 *
 * @generated from service fits.api.mvmc.v1.MVMCService
 */
export declare const MVMCService: GenService<{
    /**
     * Creates a new MVMC.
     *
     * @generated from rpc fits.api.mvmc.v1.MVMCService.Create
     */
    create: {
        methodKind: "unary";
        input: typeof MVMCServiceCreateRequestSchema;
        output: typeof MVMCServiceCreateResponseSchema;
    };
    /**
     * Validates a MVMC create request without creating anything (dry-run).
     *
     * @generated from rpc fits.api.mvmc.v1.MVMCService.ValidateCreate
     */
    validateCreate: {
        methodKind: "unary";
        input: typeof MVMCServiceValidateCreateRequestSchema;
        output: typeof MVMCServiceValidateCreateResponseSchema;
    };
    /**
     * Returns the MVMC with the specified UUID.
     *
     * @generated from rpc fits.api.mvmc.v1.MVMCService.Get
     */
    get: {
        methodKind: "unary";
        input: typeof MVMCServiceGetRequestSchema;
        output: typeof MVMCServiceGetResponseSchema;
    };
    /**
     * Returns the list of all MVMCs of a project.
     * Guests only get the MVMCs they hold a resource role on.
     *
     * @generated from rpc fits.api.mvmc.v1.MVMCService.List
     */
    list: {
        methodKind: "unary";
        input: typeof MVMCServiceListRequestSchema;
        output: typeof MVMCServiceListResponseSchema;
    };
    /**
     * Deletes a MVMC.
     *
     * @generated from rpc fits.api.mvmc.v1.MVMCService.Delete
     */
    delete: {
        methodKind: "unary";
        input: typeof MVMCServiceDeleteRequestSchema;
        output: typeof MVMCServiceDeleteResponseSchema;
    };
    /**
     * Validates a MVMC delete request without deleting anything (dry-run).
     *
     * @generated from rpc fits.api.mvmc.v1.MVMCService.ValidateDelete
     */
    validateDelete: {
        methodKind: "unary";
        input: typeof MVMCServiceValidateDeleteRequestSchema;
        output: typeof MVMCServiceValidateDeleteResponseSchema;
    };
}>;
