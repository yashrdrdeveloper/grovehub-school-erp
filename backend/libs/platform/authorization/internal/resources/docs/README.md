# Platform authorization

This library owns provider-side workload authorization contracts, request policy resolution, and HTTP credential transport. It does not own credential storage or grant verification.

Use `authorization.Verifier` to depend on live verification without coupling providers to Registry. Use `RoutePolicy` and `Protect` for explicitly registered restricted routes. Use `AuthenticatedHandler` to attach a fresh exact-request credential to an in-process client call. User delegation remains a distinct authentication path.

Registry supplies the live verifier and retains its tenant directory and remote Registry route policies. The provider determines the operation capability and scope; neither an unverified header nor a request body establishes authority.

Generic policy tests live under internal/resources/tests/unit-test.
