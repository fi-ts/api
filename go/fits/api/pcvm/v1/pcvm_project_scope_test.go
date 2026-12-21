package pcvmv1

import "testing"

// projectGetter mirrors the interface the authorization layer type-asserts
// against in permissions.GetProjectFromRequest. If a Validate* request stops
// satisfying it, project-scoped authorization breaks with "no project found in
// project scoped request", so we assert it here at compile and run time.
type projectGetter interface {
	GetProjectUuid() string
}

func TestValidateRequestsExposeProjectUuid(t *testing.T) {
	const project = "11111111-1111-1111-1111-111111111111"

	tests := []struct {
		name string
		req  projectGetter
		want string
	}{
		{
			name: "validate create forwards nested project",
			req: &PublicCloudVMServiceValidateCreateRequest{
				Create: &PublicCloudVMServiceCreateRequest{ProjectUuid: project},
			},
			want: project,
		},
		{
			name: "validate update forwards nested project",
			req: &PublicCloudVMServiceValidateUpdateRequest{
				Update: &PublicCloudVMServiceUpdateRequest{ProjectUuid: project},
			},
			want: project,
		},
		{
			name: "validate create without nested request yields empty",
			req:  &PublicCloudVMServiceValidateCreateRequest{},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.req.GetProjectUuid(); got != tt.want {
				t.Errorf("GetProjectUuid() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateRequestsNilReceiver(t *testing.T) {
	var (
		create *PublicCloudVMServiceValidateCreateRequest
		update *PublicCloudVMServiceValidateUpdateRequest
	)
	// A nil receiver must not panic; it simply has no project.
	for _, got := range []string{
		create.GetProjectUuid(),
		update.GetProjectUuid(),
	} {
		if got != "" {
			t.Errorf("GetProjectUuid() on nil receiver = %q, want empty", got)
		}
	}
}

// uuidGetter mirrors the interface the authorization layer type-asserts
// against in permissions.GetResourceFromRequest.
type uuidGetter interface {
	GetUuid() string
}

func TestWrappingRequestsExposeUuid(t *testing.T) {
	const uuid = "22222222-2222-2222-2222-222222222222"

	tests := []struct {
		name string
		req  uuidGetter
		want string
	}{
		{name: "validate update", req: &PublicCloudVMServiceValidateUpdateRequest{Update: &PublicCloudVMServiceUpdateRequest{Uuid: uuid}}, want: uuid},
		{name: "without nested request yields empty", req: &PublicCloudVMServiceValidateUpdateRequest{}, want: ""},
		{name: "nil receiver yields empty", req: (*PublicCloudVMServiceValidateUpdateRequest)(nil), want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.req.GetUuid(); got != tt.want {
				t.Errorf("GetUuid() = %q, want %q", got, tt.want)
			}
		})
	}
}
