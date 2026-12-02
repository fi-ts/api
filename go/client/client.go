// Code generated generate_clients.go. DO NOT EDIT.
package client

import (
	"connectrpc.com/connect"
	compress "github.com/klauspost/connect-compress/v2"
	"github.com/redpanda-data/protoc-gen-go-mcp/pkg/runtime"

	"github.com/fi-ts/api/go/fits/api/mvm/v1/mvmv1connect"
	"github.com/fi-ts/api/go/fits/api/mvm/v1/mvmv1mcp"
	"github.com/fi-ts/api/go/fits/api/mvmc/v1/mvmcv1connect"
	"github.com/fi-ts/api/go/fits/api/mvmc/v1/mvmcv1mcp"
	"github.com/fi-ts/api/go/fits/api/pcvm/v1/pcvmv1connect"
	"github.com/fi-ts/api/go/fits/api/pcvm/v1/pcvmv1mcp"
	"github.com/fi-ts/api/go/fits/api/v1/apiv1connect"
	"github.com/fi-ts/api/go/fits/api/v1/apiv1mcp"
)

type (
	Client interface {
		Apimvmcv1() Apimvmcv1
		Apimvmv1() Apimvmv1
		Apipcvmv1() Apipcvmv1
		Apiv1() Apiv1
	}
	client struct {
		config *DialConfig

		interceptors []connect.Interceptor
	}
	Apimvmcv1 interface {
		MVMC() mvmcv1connect.MVMCServiceClient

		EnableMCP(mcps runtime.MCPServer, opts ...runtime.Option)
	}

	apimvmcv1 struct {
		mvmcservice mvmcv1connect.MVMCServiceClient
	}

	Apimvmv1 interface {
		Contact() mvmv1connect.ContactServiceClient
		Domain() mvmv1connect.DomainServiceClient
		LDAP() mvmv1connect.LDAPServiceClient
		Location() mvmv1connect.LocationServiceClient
		MVM() mvmv1connect.MVMServiceClient
		OnBehalfMVM() mvmv1connect.OnBehalfMVMServiceClient
		ProviderMVM() mvmv1connect.ProviderMVMServiceClient
		OS() mvmv1connect.OSServiceClient
		Stage() mvmv1connect.StageServiceClient
		VLAN() mvmv1connect.VLANServiceClient

		EnableMCP(mcps runtime.MCPServer, opts ...runtime.Option)
	}

	apimvmv1 struct {
		contactservice     mvmv1connect.ContactServiceClient
		domainservice      mvmv1connect.DomainServiceClient
		ldapservice        mvmv1connect.LDAPServiceClient
		locationservice    mvmv1connect.LocationServiceClient
		mvmservice         mvmv1connect.MVMServiceClient
		onbehalfmvmservice mvmv1connect.OnBehalfMVMServiceClient
		providermvmservice mvmv1connect.ProviderMVMServiceClient
		osservice          mvmv1connect.OSServiceClient
		stageservice       mvmv1connect.StageServiceClient
		vlanservice        mvmv1connect.VLANServiceClient
	}

	Apipcvmv1 interface {
		PublicCloudVM() pcvmv1connect.PublicCloudVMServiceClient

		EnableMCP(mcps runtime.MCPServer, opts ...runtime.Option)
	}

	apipcvmv1 struct {
		publiccloudvmservice pcvmv1connect.PublicCloudVMServiceClient
	}

	Apiv1 interface {
		ApiKey() apiv1connect.ApiKeyServiceClient
		Health() apiv1connect.HealthServiceClient
		Method() apiv1connect.MethodServiceClient
		Project() apiv1connect.ProjectServiceClient
		Tenant() apiv1connect.TenantServiceClient
		ProviderTenantConfig() apiv1connect.ProviderTenantConfigServiceClient
		Token() apiv1connect.TokenServiceClient
		Version() apiv1connect.VersionServiceClient

		EnableMCP(mcps runtime.MCPServer, opts ...runtime.Option)
	}

	apiv1 struct {
		apikeyservice               apiv1connect.ApiKeyServiceClient
		healthservice               apiv1connect.HealthServiceClient
		methodservice               apiv1connect.MethodServiceClient
		projectservice              apiv1connect.ProjectServiceClient
		tenantservice               apiv1connect.TenantServiceClient
		providertenantconfigservice apiv1connect.ProviderTenantConfigServiceClient
		tokenservice                apiv1connect.TokenServiceClient
		versionservice              apiv1connect.VersionServiceClient
	}
)

func (c *client) Apimvmcv1() Apimvmcv1 {
	a := &apimvmcv1{
		mvmcservice: mvmcv1connect.NewMVMCServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
	}
	return a
}

func (c *apimvmcv1) MVMC() mvmcv1connect.MVMCServiceClient {
	return c.mvmcservice
}

func (c *client) Apimvmv1() Apimvmv1 {
	a := &apimvmv1{
		contactservice: mvmv1connect.NewContactServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		domainservice: mvmv1connect.NewDomainServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		ldapservice: mvmv1connect.NewLDAPServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		locationservice: mvmv1connect.NewLocationServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		mvmservice: mvmv1connect.NewMVMServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		onbehalfmvmservice: mvmv1connect.NewOnBehalfMVMServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		providermvmservice: mvmv1connect.NewProviderMVMServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		osservice: mvmv1connect.NewOSServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		stageservice: mvmv1connect.NewStageServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		vlanservice: mvmv1connect.NewVLANServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
	}
	return a
}

func (c *apimvmv1) Contact() mvmv1connect.ContactServiceClient {
	return c.contactservice
}
func (c *apimvmv1) Domain() mvmv1connect.DomainServiceClient {
	return c.domainservice
}
func (c *apimvmv1) LDAP() mvmv1connect.LDAPServiceClient {
	return c.ldapservice
}
func (c *apimvmv1) Location() mvmv1connect.LocationServiceClient {
	return c.locationservice
}
func (c *apimvmv1) MVM() mvmv1connect.MVMServiceClient {
	return c.mvmservice
}
func (c *apimvmv1) OnBehalfMVM() mvmv1connect.OnBehalfMVMServiceClient {
	return c.onbehalfmvmservice
}
func (c *apimvmv1) ProviderMVM() mvmv1connect.ProviderMVMServiceClient {
	return c.providermvmservice
}
func (c *apimvmv1) OS() mvmv1connect.OSServiceClient {
	return c.osservice
}
func (c *apimvmv1) Stage() mvmv1connect.StageServiceClient {
	return c.stageservice
}
func (c *apimvmv1) VLAN() mvmv1connect.VLANServiceClient {
	return c.vlanservice
}

func (c *client) Apipcvmv1() Apipcvmv1 {
	a := &apipcvmv1{
		publiccloudvmservice: pcvmv1connect.NewPublicCloudVMServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
	}
	return a
}

func (c *apipcvmv1) PublicCloudVM() pcvmv1connect.PublicCloudVMServiceClient {
	return c.publiccloudvmservice
}

func (c *client) Apiv1() Apiv1 {
	a := &apiv1{
		apikeyservice: apiv1connect.NewApiKeyServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		healthservice: apiv1connect.NewHealthServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		methodservice: apiv1connect.NewMethodServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		projectservice: apiv1connect.NewProjectServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		tenantservice: apiv1connect.NewTenantServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		providertenantconfigservice: apiv1connect.NewProviderTenantConfigServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		tokenservice: apiv1connect.NewTokenServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
		versionservice: apiv1connect.NewVersionServiceClient(
			c.config.HttpClient(),
			c.config.BaseURL,
			connect.WithInterceptors(c.interceptors...),
			compress.WithAll(compress.LevelBalanced),
		),
	}
	return a
}

func (c *apiv1) ApiKey() apiv1connect.ApiKeyServiceClient {
	return c.apikeyservice
}
func (c *apiv1) Health() apiv1connect.HealthServiceClient {
	return c.healthservice
}
func (c *apiv1) Method() apiv1connect.MethodServiceClient {
	return c.methodservice
}
func (c *apiv1) Project() apiv1connect.ProjectServiceClient {
	return c.projectservice
}
func (c *apiv1) Tenant() apiv1connect.TenantServiceClient {
	return c.tenantservice
}
func (c *apiv1) ProviderTenantConfig() apiv1connect.ProviderTenantConfigServiceClient {
	return c.providertenantconfigservice
}
func (c *apiv1) Token() apiv1connect.TokenServiceClient {
	return c.tokenservice
}
func (c *apiv1) Version() apiv1connect.VersionServiceClient {
	return c.versionservice
}

func (c *apimvmcv1) EnableMCP(mcps runtime.MCPServer, opts ...runtime.Option) {
	mvmcv1mcp.ForwardToMVMCServiceClient(mcps, c.MVMC(), opts...)
}

func (c *apimvmv1) EnableMCP(mcps runtime.MCPServer, opts ...runtime.Option) {
	mvmv1mcp.ForwardToContactServiceClient(mcps, c.Contact(), opts...)
	mvmv1mcp.ForwardToDomainServiceClient(mcps, c.Domain(), opts...)
	mvmv1mcp.ForwardToLDAPServiceClient(mcps, c.LDAP(), opts...)
	mvmv1mcp.ForwardToLocationServiceClient(mcps, c.Location(), opts...)
	mvmv1mcp.ForwardToMVMServiceClient(mcps, c.MVM(), opts...)
	mvmv1mcp.ForwardToOnBehalfMVMServiceClient(mcps, c.OnBehalfMVM(), opts...)
	mvmv1mcp.ForwardToProviderMVMServiceClient(mcps, c.ProviderMVM(), opts...)
	mvmv1mcp.ForwardToOSServiceClient(mcps, c.OS(), opts...)
	mvmv1mcp.ForwardToStageServiceClient(mcps, c.Stage(), opts...)
	mvmv1mcp.ForwardToVLANServiceClient(mcps, c.VLAN(), opts...)
}

func (c *apipcvmv1) EnableMCP(mcps runtime.MCPServer, opts ...runtime.Option) {
	pcvmv1mcp.ForwardToPublicCloudVMServiceClient(mcps, c.PublicCloudVM(), opts...)
}

func (c *apiv1) EnableMCP(mcps runtime.MCPServer, opts ...runtime.Option) {
	apiv1mcp.ForwardToApiKeyServiceClient(mcps, c.ApiKey(), opts...)
	apiv1mcp.ForwardToHealthServiceClient(mcps, c.Health(), opts...)
	apiv1mcp.ForwardToMethodServiceClient(mcps, c.Method(), opts...)
	apiv1mcp.ForwardToProjectServiceClient(mcps, c.Project(), opts...)
	apiv1mcp.ForwardToTenantServiceClient(mcps, c.Tenant(), opts...)
	apiv1mcp.ForwardToProviderTenantConfigServiceClient(mcps, c.ProviderTenantConfig(), opts...)
	apiv1mcp.ForwardToTokenServiceClient(mcps, c.Token(), opts...)
	apiv1mcp.ForwardToVersionServiceClient(mcps, c.Version(), opts...)
}
