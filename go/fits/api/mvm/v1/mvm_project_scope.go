package mvmv1

// This file is HAND-WRITTEN and must NOT be deleted by code generation.
// It lives next to the generated *.pb.go files on purpose: the methods below
// have to be defined in the same Go package as the types they extend.
//
// Background: the authorization layer resolves the project of a request via a
// type assertion against interface{ GetProjectUuid() string } on the top-level
// request message (see fits/api/permissions.GetProjectFromRequest). The
// Validate* requests only wrap another request and therefore do not carry a
// top-level project_uuid field, so the generated code does not provide a
// GetProjectUuid method on them.
//
// GetProjectUuid returns the project of the wrapped create request so the
// request satisfies the project-scope resolution used by authorization.
func (x *MVMServiceValidateCreateRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetCreate().GetProjectUuid()
}

// GetProjectUuid returns the project of the wrapped add-disk request so the
// request satisfies the project-scope resolution used by authorization.
func (x *MVMServiceValidateAddDisksRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetAddDisks().GetProjectUuid()
}

// GetProjectUuid returns the project of the wrapped update-disk request so the
// request satisfies the project-scope resolution used by authorization.
func (x *MVMServiceValidateUpdateDiskRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetUpdateDisk().GetProjectUuid()
}

// GetProjectUuid returns the project of the wrapped reinstall request so the
// request satisfies the project-scope resolution used by authorization.
func (x *MVMServiceValidateReinstallRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetReinstall().GetProjectUuid()
}

// GetProjectUuid returns the project of the wrapped update request so the
// request satisfies the project-scope resolution used by authorization.
func (x *MVMServiceValidateUpdateRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetUpdate().GetProjectUuid()
}

// GetProjectUuid returns the project of the wrapped update-service-class
// request so the request satisfies the project-scope resolution used by authorization.
func (x *MVMServiceValidateUpdateServiceClassRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetUpdateServiceClass().GetProjectUuid()
}

// GetProjectUuid returns the project of the wrapped get request.
func (x *OnBehalfMVMServiceGetRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetRequest().GetProjectUuid()
}

// GetProjectUuid returns the project of the wrapped list request.
func (x *OnBehalfMVMServiceListRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetRequest().GetProjectUuid()
}

// GetProjectUuid returns the project of the wrapped create request.
func (x *OnBehalfMVMServiceCreateRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetRequest().GetProjectUuid()
}

// GetProjectUuid returns the project of the wrapped delete request.
func (x *OnBehalfMVMServiceDeleteRequest) GetProjectUuid() string {
	if x == nil {
		return ""
	}
	return x.GetRequest().GetProjectUuid()
}

// Resource scoped requests are resolved via interface{ GetUuid() string } on
// the top-level request message (see fits/api/permissions.GetResourceFromRequest).
// The wrapping requests below expose the uuid of the wrapped request.

// GetUuid returns the MVM uuid of the wrapped update request so the
// request satisfies the resource-scope resolution used by authorization.
func (x *MVMServiceValidateUpdateRequest) GetUuid() string {
	if x == nil {
		return ""
	}
	return x.GetUpdate().GetUuid()
}

// GetUuid returns the MVM uuid of the wrapped update-service-class request so the
// request satisfies the resource-scope resolution used by authorization.
func (x *MVMServiceValidateUpdateServiceClassRequest) GetUuid() string {
	if x == nil {
		return ""
	}
	return x.GetUpdateServiceClass().GetUuid()
}

// GetUuid returns the MVM uuid of the wrapped add-disks request so the
// request satisfies the resource-scope resolution used by authorization.
func (x *MVMServiceValidateAddDisksRequest) GetUuid() string {
	if x == nil {
		return ""
	}
	return x.GetAddDisks().GetUuid()
}

// GetUuid returns the MVM uuid of the wrapped update-disk request so the
// request satisfies the resource-scope resolution used by authorization.
func (x *MVMServiceValidateUpdateDiskRequest) GetUuid() string {
	if x == nil {
		return ""
	}
	return x.GetUpdateDisk().GetUuid()
}

// GetUuid returns the MVM uuid of the wrapped reinstall request so the
// request satisfies the resource-scope resolution used by authorization.
func (x *MVMServiceValidateReinstallRequest) GetUuid() string {
	if x == nil {
		return ""
	}
	return x.GetReinstall().GetUuid()
}

// GetUuid returns the MVM uuid of the wrapped get request so the
// request satisfies the resource-scope resolution used by authorization.
func (x *OnBehalfMVMServiceGetRequest) GetUuid() string {
	if x == nil {
		return ""
	}
	return x.GetRequest().GetUuid()
}

// GetUuid returns the MVM uuid of the wrapped delete request so the
// request satisfies the resource-scope resolution used by authorization.
func (x *OnBehalfMVMServiceDeleteRequest) GetUuid() string {
	if x == nil {
		return ""
	}
	return x.GetRequest().GetUuid()
}
