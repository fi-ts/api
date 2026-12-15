package mvmcv1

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
			req: &MVMCServiceValidateCreateRequest{
				Create: &MVMCServiceCreateRequest{ProjectUuid: project},
			},
			want: project,
		},
		{
			name: "validate delete forwards nested project",
			req: &MVMCServiceValidateDeleteRequest{
				Delete: &MVMCServiceDeleteRequest{ProjectUuid: project},
			},
			want: project,
		},
		{
			name: "validate create without nested request",
			req:  &MVMCServiceValidateCreateRequest{},
			want: "",
		},
		{
			name: "validate delete without nested request",
			req:  &MVMCServiceValidateDeleteRequest{},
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

func TestNilValidateRequestsAreSafe(t *testing.T) {
	var create *MVMCServiceValidateCreateRequest
	var del *MVMCServiceValidateDeleteRequest
	if got := create.GetProjectUuid(); got != "" {
		t.Errorf("nil validate create: GetProjectUuid() = %q, want empty", got)
	}
	if got := del.GetProjectUuid(); got != "" {
		t.Errorf("nil validate delete: GetProjectUuid() = %q, want empty", got)
	}
}
