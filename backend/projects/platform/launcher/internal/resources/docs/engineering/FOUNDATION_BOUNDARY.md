# Foundation authorization boundary

Foundation persons are global identities, not tenant-owned records. The five restricted person operations require explicit PLATFORM-scoped Registry capabilities. Registry verifies live workload keys, exact grants, target scope, method and request URI. No project name, browser cookie or asserted actor can authorize Foundation access.

Apply Registry migration 000003, provision an active workload with a public key, and grant only the required foundation.persons.* capabilities at PLATFORM scope. No grant is seeded. Sign requests for the configured Registry audience, exact method and URI, and PLATFORM target. The former static school-foundation route configuration is rejected; remove its routes from PLATFORM_WORKLOAD_CONFIG.

A future membership/use-case service must establish tenant-specific authorization before exposing browser wrappers. A Foundation grant is not a tenant membership grant.
