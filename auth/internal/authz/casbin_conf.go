package authz

const casbinModel = `
[request_definition]
r = user, permission, ctx

[policy_definition]
p = role, permission

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.user, "role:super_admin") || g(r.user, p.role) && keyMatch2(r.permission, p.permission) && ctxCheck(r.ctx)
`
