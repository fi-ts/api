import { describe, it, expect } from "bun:test";
import { readFileSync } from "node:fs";
import { RoleContext } from "./fits/api/v1/common_pb.js";
import { methods, permissions as allPermissions, roles } from "./permissions.js";
import { allowed, configPath, contextMatches, covers, coversFromBelow, formatPath, grantsFor, intersect, parseScope, projectPath, resourcePath, tenantPath, } from "./permissions-check.js";
// The test vectors are shared with go/permissions/check_test.go, both implementations must pass the same ones.
const vectors = JSON.parse(readFileSync(new URL("../testdata/permission_check.json", import.meta.url), "utf8"));
function context(name) {
    const value = RoleContext[name];
    if (typeof value !== "number")
        throw new Error(`unknown context ${name}`);
    return value;
}
const toGrant = (g) => ({ scope: g.scope, permissions: g.permissions, context: context(g.context) });
const toBinding = (b) => ({
    role: b.role,
    scope: b.scope,
    context: context(b.context),
    grantedBy: b.granted_by,
});
const normalize = (grants) => grants.map((g) => ({ scope: g.scope, permissions: [...g.permissions].sort(), context: g.context }));
describe("permission check vectors", () => {
    it("has vectors", () => {
        expect(vectors.cases.length).toBeGreaterThan(0);
    });
    for (const tt of vectors.cases) {
        it(`${tt.type}/${tt.name}`, () => {
            switch (tt.type) {
                case "allowed": {
                    let grants = grantsFor(tt.bindings.map(toBinding));
                    if (tt.restrictions)
                        grants = intersect(grants, tt.restrictions.map(toGrant));
                    expect(allowed(grants, tt.method, tt.path)).toBe(tt.want);
                    break;
                }
                case "path": {
                    const build = () => {
                        const a = tt.args;
                        switch (tt.builder) {
                            case "tenant":
                                return tenantPath(a[0]);
                            case "project":
                                return projectPath(a[0], a[1]);
                            case "resource":
                                return resourcePath(a[0], a[1], a[2], a[3]);
                            case "config":
                                return configPath(a[0], a[1], a[2]);
                        }
                        throw new Error(`unknown builder ${tt.builder}`);
                    };
                    if (tt.want === null) {
                        expect(build).toThrow();
                    }
                    else {
                        expect(build()).toBe(tt.want);
                    }
                    break;
                }
                case "parse": {
                    if (tt.want) {
                        expect(formatPath(parseScope(tt.path))).toBe(tt.path);
                    }
                    else {
                        expect(() => parseScope(tt.path)).toThrow();
                    }
                    break;
                }
                case "covers":
                    expect(covers(tt.binding_scope, context(tt.context), tt.path)).toBe(tt.want);
                    break;
                case "covers_from_below":
                    expect(coversFromBelow(tt.binding_scope, context(tt.context), tt.path)).toBe(tt.want);
                    break;
                case "context":
                    expect(contextMatches(context(tt.binding_context), tt.granted_by, context(tt.method_context), tt.provider_tenant, tt.visible_from_below)).toBe(tt.want);
                    break;
                case "intersect":
                    expect(normalize(intersect(tt.grants.map(toGrant), tt.restrictions.map(toGrant)))).toEqual(normalize(tt.want.map(toGrant)));
                    break;
                case "grants_for":
                    expect(normalize(grantsFor(tt.bindings.map(toBinding)))).toEqual(normalize(tt.want.map(toGrant)));
                    break;
                default:
                    throw new Error(`unknown vector type ${tt.type}`);
            }
        });
    }
});
describe("generated permissions", () => {
    it("has a permission for every method which is neither public nor self", () => {
        for (const [name, method] of Object.entries(methods)) {
            if (method.visibility) {
                expect(method.permission).toBeUndefined();
            }
            else {
                expect(method.permission, name).toBeDefined();
                expect(method.scope, name).toBeDefined();
            }
        }
    });
    it("has all permissions in fco.admin", () => {
        var _a;
        expect([...((_a = roles["fco.admin"]) !== null && _a !== void 0 ? _a : [])].sort()).toEqual([...allPermissions].sort());
    });
    it("is fail closed for inputs the vectors do not express", () => {
        const grant = { scope: "tenants/abc", permissions: allPermissions, context: RoleContext.UNSPECIFIED };
        expect(allowed([grant], "/fits.api.v1.ProjectService/Get", "tenants/abc")).toBe(false);
        expect(allowed([grant], "/fits.api.v1.ProjectService/Get", "tenants/abc/projects/1a1a1a1a-1111-4111-8111-11111111111a")).toBe(true);
        expect(allowed([grant], "constructor", "tenants/abc")).toBe(false);
        expect(grantsFor([{ role: "constructor", scope: "tenants/abc", context: RoleContext.UNSPECIFIED }])).toEqual([]);
    });
});
