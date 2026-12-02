import { Interceptor } from "@connectrpc/connect";
import type { Client as ConnectClient } from "@connectrpc/connect";
import { MVMCService as Apimvmcv1MVMCService } from "./fits/api/mvmc/v1/mvmc_pb";
import { ContactService as Apimvmv1ContactService } from "./fits/api/mvm/v1/contact_pb";
import { DomainService as Apimvmv1DomainService } from "./fits/api/mvm/v1/domain_pb";
import { LDAPService as Apimvmv1LDAPService } from "./fits/api/mvm/v1/ldap_pb";
import { LocationService as Apimvmv1LocationService } from "./fits/api/mvm/v1/location_pb";
import { MVMService as Apimvmv1MVMService } from "./fits/api/mvm/v1/mvm_pb";
import { OnBehalfMVMService as Apimvmv1OnBehalfMVMService } from "./fits/api/mvm/v1/mvm_on_behalf_pb";
import { ProviderMVMService as Apimvmv1ProviderMVMService } from "./fits/api/mvm/v1/mvm_provider_pb";
import { OSService as Apimvmv1OSService } from "./fits/api/mvm/v1/os_pb";
import { StageService as Apimvmv1StageService } from "./fits/api/mvm/v1/stage_pb";
import { VLANService as Apimvmv1VLANService } from "./fits/api/mvm/v1/vlan_pb";
import { PublicCloudVMService as Apipcvmv1PublicCloudVMService } from "./fits/api/pcvm/v1/pcvm_pb";
import { ApiKeyService as Apiv1ApiKeyService } from "./fits/api/v1/apikey_pb";
import { HealthService as Apiv1HealthService } from "./fits/api/v1/health_pb";
import { MethodService as Apiv1MethodService } from "./fits/api/v1/method_pb";
import { ProjectService as Apiv1ProjectService } from "./fits/api/v1/project_pb";
import { TenantService as Apiv1TenantService } from "./fits/api/v1/tenant_pb";
import { ProviderTenantConfigService as Apiv1ProviderTenantConfigService } from "./fits/api/v1/tenant_config_provider_pb";
import { TokenService as Apiv1TokenService } from "./fits/api/v1/token_pb";
import { VersionService as Apiv1VersionService } from "./fits/api/v1/version_pb";
export interface ClientConfig {
    baseUrl: string;
    token?: string;
    interceptors?: Interceptor[];
}
export interface Client {
    apimvmcv1(): Apimvmcv1;
    apimvmv1(): Apimvmv1;
    apipcvmv1(): Apipcvmv1;
    apiv1(): Apiv1;
}
export interface Apimvmcv1 {
    mvmc(): ConnectClient<typeof Apimvmcv1MVMCService>;
}
export interface Apimvmv1 {
    contact(): ConnectClient<typeof Apimvmv1ContactService>;
    domain(): ConnectClient<typeof Apimvmv1DomainService>;
    ldap(): ConnectClient<typeof Apimvmv1LDAPService>;
    location(): ConnectClient<typeof Apimvmv1LocationService>;
    mvm(): ConnectClient<typeof Apimvmv1MVMService>;
    onBehalfMVM(): ConnectClient<typeof Apimvmv1OnBehalfMVMService>;
    providerMVM(): ConnectClient<typeof Apimvmv1ProviderMVMService>;
    os(): ConnectClient<typeof Apimvmv1OSService>;
    stage(): ConnectClient<typeof Apimvmv1StageService>;
    vlan(): ConnectClient<typeof Apimvmv1VLANService>;
}
export interface Apipcvmv1 {
    publicCloudVM(): ConnectClient<typeof Apipcvmv1PublicCloudVMService>;
}
export interface Apiv1 {
    apiKey(): ConnectClient<typeof Apiv1ApiKeyService>;
    health(): ConnectClient<typeof Apiv1HealthService>;
    method(): ConnectClient<typeof Apiv1MethodService>;
    project(): ConnectClient<typeof Apiv1ProjectService>;
    tenant(): ConnectClient<typeof Apiv1TenantService>;
    providerTenantConfig(): ConnectClient<typeof Apiv1ProviderTenantConfigService>;
    token(): ConnectClient<typeof Apiv1TokenService>;
    version(): ConnectClient<typeof Apiv1VersionService>;
}
export declare function newClient(config: ClientConfig): Client;
