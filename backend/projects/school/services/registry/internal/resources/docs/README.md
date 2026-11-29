# School registry

School-owned service boundary. Keep implementation private and use supported public contracts across projects.

Platform Registry is the authority for authentication-time project and tenant access. School exposes directory lookup, rename and status operations only; it no longer exposes a Platform access-check route or accepts dedicated access-check credentials.

Registration requires a project-bound Platform tenant reader. The local ID must match the Platform-issued UUID and the local code must match its immutable externalReference. Disabled technical tenants can be prepared locally without granting access. Registry denial or unavailability prevents local persistence.
