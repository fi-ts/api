import { describe, it, expect } from "bun:test";
import { RoleContext, Scope } from "./fits/api/v1/common_pb.js";
import { allowed, parseScope, projectPath, resourcePath, tenantPath } from "./permissions-check.js";
// The console only uses the check to show or hide actions, the server checks every request again.
// So these tests only cover what the console needs, all rules are tested in go/permissions/check_test.go.
// They use a small invented api, never real methods.
const projectId = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";
const vmId = "11111111-1111-4111-8111-111111111111";
const tenant = "tenants/abc";
const projectA = `tenants/abc/projects/${projectId}`;
const projectB = "tenants/abc/projects/bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb";
const vm1 = `${projectA}/vm/${vmId}`;
const methods = {
    GetVM: { permission: "vm.items.get", scope: Scope.RESOURCE, auditable: true },
    CreateVM: { permission: "vm.items.create", scope: Scope.PROJECT, auditable: true },
    ListContacts: { permission: "vm.contacts.list", scope: Scope.TENANT, visibleFromBelow: true, auditable: true },
    CreateContact: { permission: "vm.contacts.create", scope: Scope.TENANT, auditable: true },
    OnBehalfCreateVM: {
        permission: "vm.items.create",
        scope: Scope.PROJECT,
        roleContext: RoleContext.ON_BEHALF,
        auditable: true,
    },
    UpdateConfig: {
        permission: "cfg.items.update",
        scope: Scope.NAMESPACE,
        roleContext: RoleContext.PROVIDER,
        deferredCheck: true,
        auditable: true,
    },
    Whoami: { visibility: "self", auditable: true },
};
/** can reports whether somebody with this permission on this scope may call the method on the path. */
function can(method, path, scope, permission, context = RoleContext.UNSPECIFIED) {
    return allowed([{ scope, permissions: [permission], context }], method, path, methods);
}
describe("allowed", () => {
    it("accepts a grant on the path or above it", () => {
        expect(can("CreateVM", projectA, projectA, "vm.items.create")).toBe(true);
        expect(can("GetVM", vm1, tenant, "vm.items.get")).toBe(true);
    });
    it("denies a grant on another project or tenant", () => {
        expect(can("CreateVM", projectA, projectB, "vm.items.create")).toBe(false);
        expect(can("CreateVM", projectA, "tenants/ab", "vm.items.create")).toBe(false);
    });
    it("denies a grant without the permission", () => {
        expect(can("CreateVM", projectA, tenant, "vm.items.get")).toBe(false);
    });
    it("accepts a grant below the path only for methods visible from below", () => {
        expect(can("ListContacts", tenant, projectA, "vm.contacts.list")).toBe(true);
        expect(can("CreateContact", tenant, projectA, "vm.contacts.create")).toBe(false);
    });
    it("keeps on-behalf and customer methods apart", () => {
        expect(can("OnBehalfCreateVM", projectA, "tenants/*", "vm.items.create", RoleContext.ON_BEHALF)).toBe(true);
        expect(can("OnBehalfCreateVM", projectA, tenant, "vm.items.create")).toBe(false);
        expect(can("CreateVM", projectA, tenant, "vm.items.create", RoleContext.ON_BEHALF)).toBe(false);
        expect(can("CreateVM", projectA, "tenants/*", "vm.items.create")).toBe(false);
    });
    it("accepts the tenant for provider methods with a deferred check", () => {
        const config = "tenants/abc/namespaces/fce/configs/settings";
        expect(can("UpdateConfig", tenant, config, "cfg.items.update", RoleContext.ON_BEHALF)).toBe(true);
        expect(can("UpdateConfig", tenant, config, "cfg.items.update")).toBe(false);
    });
    it("needs no grant for self methods and denies what it does not know", () => {
        expect(allowed([], "Whoami", "", methods)).toBe(true);
        expect(can("Unknown", tenant, tenant, "vm.items.get")).toBe(false);
        expect(can("CreateVM", tenant, tenant, "vm.items.create")).toBe(false);
    });
});
describe("paths", () => {
    it("are built and parsed", () => {
        expect(tenantPath("abc")).toBe(tenant);
        expect(projectPath("abc", projectId)).toBe(projectA);
        expect(resourcePath("abc", projectId, "vm", vmId)).toBe(vm1);
        expect(parseScope(vm1)).toEqual({ tenant: "abc", project: projectId, app: "vm", resource: vmId });
    });
    it("are rejected if they are invalid", () => {
        expect(() => tenantPath("*")).toThrow();
        expect(() => projectPath("abc", "staging")).toThrow();
        expect(() => parseScope("tenants/abc/")).toThrow();
    });
});
