# Platform command

`Command.Run(ctx, ...)` forwards the active process/operator context, isolated arguments and streams, then returns a process exit code. Implementations derive bounded operation contexts from `ctx` so signal cancellation reaches database and service work. `Database[D]` abstracts business and Audit database acquisition and name verification. Concrete adapters belong to the launcher.
