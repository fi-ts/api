package validation

import (
	"testing"

	mvmcv1 "github.com/fi-ts/api/go/fits/api/mvmc/v1"
	"google.golang.org/protobuf/proto"
)

func validMVMCDisk() *mvmcv1.Disk {
	return &mvmcv1.Disk{
		Name:       "appdata",
		SizeGb:     50,
		MountPoint: proto.String("/appdata"),
		DiskType:   mvmcv1.DiskType_DISK_TYPE_SYSTEM.Enum(),
	}
}

func mvmcDisks(n int) []*mvmcv1.Disk {
	disks := make([]*mvmcv1.Disk, 0, n)
	for range n {
		disks = append(disks, validMVMCDisk())
	}
	return disks
}

func validMVMCCreateRequest(modify ...func(*mvmcv1.MVMCServiceCreateRequest)) *mvmcv1.MVMCServiceCreateRequest {
	req := &mvmcv1.MVMCServiceCreateRequest{
		ProjectUuid:      testUUID,
		NameCode:         "ab12",
		OsUuid:           testUUID,
		LocationUuid:     testUUID,
		ContactUuid:      testUUID,
		Cpu:              2,
		RamGb:            8,
		OrderReference:   "TICKET-1",
		Backup:           &mvmcv1.Backup{Enabled: true},
		Availability:     mvmcv1.Availability_AVAILABILITY_V1,
		ServiceClass:     mvmcv1.ServiceClass_SERVICE_CLASS_SZ1,
		LdapUuid:         testUUID,
		Disks:            []*mvmcv1.Disk{validMVMCDisk()},
		InitialIpAddress: &mvmcv1.InitialIPAddress{VlanUuid: testUUID},
	}
	for _, m := range modify {
		m(req)
	}
	return req
}

func TestValidateMVMCServiceCreateRequest(t *testing.T) {
	tests := prototests{
		{
			name:    "valid",
			msg:     validMVMCCreateRequest(),
			wantErr: false,
		},
		{
			name: "valid bounds",
			msg: validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) {
				r.Cpu = 64
				r.RamGb = 512
			}),
			wantErr: false,
		},
		{
			name:             "no project",
			msg:              validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.ProjectUuid = "" }),
			wantErr:          true,
			wantErrorMessage: "validation error: project_uuid: value is empty, which is not a valid UUID",
		},
		{
			name:             "invalid name code",
			msg:              validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.NameCode = "abc" }),
			wantErr:          true,
			wantErrorMessage: "validation error: name_code: " + msgNameCode,
		},
		{
			name:             "no cpu",
			msg:              validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.Cpu = 0 }),
			wantErr:          true,
			wantErrorMessage: "validation error: cpu: " + msgCpuCount,
		},
		{
			name:             "too little ram",
			msg:              validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.RamGb = 3 }),
			wantErr:          true,
			wantErrorMessage: "validation error: ram_gb: " + msgRamSize,
		},
		{
			name:             "invalid order reference",
			msg:              validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.OrderReference = "x" }),
			wantErr:          true,
			wantErrorMessage: "validation error: order_reference: " + msgOrderReference,
		},
		{
			name:             "missing backup",
			msg:              validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.Backup = nil }),
			wantErr:          true,
			wantErrorMessage: "validation error: backup: value is required",
		},
		{
			name: "unspecified availability",
			msg: validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) {
				r.Availability = mvmcv1.Availability_AVAILABILITY_UNSPECIFIED
			}),
			wantErr:          true,
			wantErrorMessage: "validation error: availability: " + msgNotUnspecified,
		},
		{
			name: "unspecified service class",
			msg: validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) {
				r.ServiceClass = mvmcv1.ServiceClass_SERVICE_CLASS_UNSPECIFIED
			}),
			wantErr:          true,
			wantErrorMessage: "validation error: service_class: " + msgNotUnspecified,
		},
		{
			name:             "invalid ldap uuid",
			msg:              validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.LdapUuid = "ldap" }),
			wantErr:          true,
			wantErrorMessage: "validation error: ldap_uuid: must be a valid UUID",
		},
		{
			name:             "no disks",
			msg:              validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.Disks = nil }),
			wantErr:          true,
			wantErrorMessage: "validation error: disks: must contain at least 1 item(s)",
		},
		{
			name: "too many disks",
			msg: validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) {
				r.Disks = mvmcDisks(9)
			}),
			wantErr:          true,
			wantErrorMessage: "validation error: disks: " + msgDiskCount,
		},
		{
			name: "invalid disk size",
			msg: validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) {
				r.Disks[0].SizeGb = 0
			}),
			wantErr:          true,
			wantErrorMessage: "validation error: disks[0].size_gb: " + msgDiskSize,
		},
		{
			name:             "missing initial ip address",
			msg:              validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.InitialIpAddress = nil }),
			wantErr:          true,
			wantErrorMessage: "validation error: initial_ip_address: value is required",
		},
	}
	validateProtos(t, tests)
}

func TestValidateMVMCServiceValidateCreateRequest(t *testing.T) {
	tests := prototests{
		{
			name:    "valid",
			msg:     &mvmcv1.MVMCServiceValidateCreateRequest{Create: validMVMCCreateRequest()},
			wantErr: false,
		},
		{
			name:             "missing create",
			msg:              &mvmcv1.MVMCServiceValidateCreateRequest{},
			wantErr:          true,
			wantErrorMessage: "validation error: create: value is required",
		},
		{
			name: "invalid nested create",
			msg: &mvmcv1.MVMCServiceValidateCreateRequest{
				Create: validMVMCCreateRequest(func(r *mvmcv1.MVMCServiceCreateRequest) { r.Cpu = 0 }),
			},
			wantErr:          true,
			wantErrorMessage: "validation error: create.cpu: " + msgCpuCount,
		},
	}
	validateProtos(t, tests)
}

func TestValidateMVMCServiceGetAndListRequest(t *testing.T) {
	tests := prototests{
		{
			name:    "valid get",
			msg:     &mvmcv1.MVMCServiceGetRequest{Uuid: testUUID, ProjectUuid: testUUID},
			wantErr: false,
		},
		{
			name:             "get without uuid",
			msg:              &mvmcv1.MVMCServiceGetRequest{ProjectUuid: testUUID},
			wantErr:          true,
			wantErrorMessage: "validation error: uuid: value is empty, which is not a valid UUID",
		},
		{
			name:             "get without project",
			msg:              &mvmcv1.MVMCServiceGetRequest{Uuid: testUUID},
			wantErr:          true,
			wantErrorMessage: "validation error: project_uuid: value is empty, which is not a valid UUID",
		},
		{
			name:    "valid list",
			msg:     &mvmcv1.MVMCServiceListRequest{ProjectUuid: testUUID},
			wantErr: false,
		},
		{
			name:             "list without project",
			msg:              &mvmcv1.MVMCServiceListRequest{},
			wantErr:          true,
			wantErrorMessage: "validation error: project_uuid: value is empty, which is not a valid UUID",
		},
	}
	validateProtos(t, tests)
}

func TestValidateMVMCServiceDeleteRequest(t *testing.T) {
	valid := func() *mvmcv1.MVMCServiceDeleteRequest {
		return &mvmcv1.MVMCServiceDeleteRequest{Uuid: testUUID, ProjectUuid: testUUID, OrderReference: "TICKET-1"}
	}
	tests := prototests{
		{
			name:    "valid",
			msg:     valid(),
			wantErr: false,
		},
		{
			name: "no uuid",
			msg: func() *mvmcv1.MVMCServiceDeleteRequest {
				r := valid()
				r.Uuid = ""
				return r
			}(),
			wantErr:          true,
			wantErrorMessage: "validation error: uuid: value is empty, which is not a valid UUID",
		},
		{
			name: "no project",
			msg: func() *mvmcv1.MVMCServiceDeleteRequest {
				r := valid()
				r.ProjectUuid = ""
				return r
			}(),
			wantErr:          true,
			wantErrorMessage: "validation error: project_uuid: value is empty, which is not a valid UUID",
		},
		{
			name: "invalid order reference",
			msg: func() *mvmcv1.MVMCServiceDeleteRequest {
				r := valid()
				r.OrderReference = " x"
				return r
			}(),
			wantErr:          true,
			wantErrorMessage: "validation error: order_reference: " + msgOrderReference,
		},
		{
			name:    "valid validate delete",
			msg:     &mvmcv1.MVMCServiceValidateDeleteRequest{Delete: valid()},
			wantErr: false,
		},
		{
			name:             "validate delete without delete",
			msg:              &mvmcv1.MVMCServiceValidateDeleteRequest{},
			wantErr:          true,
			wantErrorMessage: "validation error: delete: value is required",
		},
	}
	validateProtos(t, tests)
}

func TestValidateManagedVMContainer(t *testing.T) {
	valid := func() *mvmcv1.ManagedVMContainer {
		return &mvmcv1.ManagedVMContainer{
			Uuid:         testUUID,
			Fqdn:         "ctr-app01.example.com",
			Tenant:       "ftap",
			ProjectUuid:  testUUID,
			OsUuid:       testUUID,
			LocationUuid: proto.String(testUUID),
			ContactUuid:  testUUID,
			Cpu:          4,
			RamGb:        8,
			Availability: mvmcv1.Availability_AVAILABILITY_V2,
			ServiceClass: mvmcv1.ServiceClass_SERVICE_CLASS_SZ2,
			LdapUuid:     testUUID,
			LdapFqdn:     "ldap.example.com",
			IpAddresses: []*mvmcv1.IPAddress{{
				Uuid:      testUUID,
				IpAddress: "10.0.0.31",
				NetworkInterface: &mvmcv1.NetworkInterface{
					VlanUuid:   testUUID,
					MacAddress: proto.String("AA:BB:CC:DD:EE:01"),
				},
			}},
			OrderReference: "TICKET-1",
		}
	}
	tests := prototests{
		{
			name:    "valid",
			msg:     valid(),
			wantErr: false,
		},
		{
			name: "valid without location while in transition",
			msg: func() *mvmcv1.ManagedVMContainer {
				m := valid()
				m.LocationUuid = nil
				return m
			}(),
			wantErr: false,
		},
		{
			name: "invalid location uuid",
			msg: func() *mvmcv1.ManagedVMContainer {
				m := valid()
				m.LocationUuid = proto.String("location")
				return m
			}(),
			wantErr:          true,
			wantErrorMessage: "validation error: location_uuid: must be a valid UUID",
		},
		{
			name: "no ip address with mac address",
			msg: func() *mvmcv1.ManagedVMContainer {
				m := valid()
				m.IpAddresses[0].NetworkInterface.MacAddress = nil
				return m
			}(),
			wantErr:          true,
			wantErrorMessage: "validation error: ip_addresses: must contain at least one IP address with a MAC address",
		},
		{
			name: "invalid fqdn",
			msg: func() *mvmcv1.ManagedVMContainer {
				m := valid()
				m.Fqdn = "not a fqdn"
				return m
			}(),
			wantErr:          true,
			wantErrorMessage: "validation error: fqdn: " + msgFqdn,
		},
	}
	validateProtos(t, tests)
}
