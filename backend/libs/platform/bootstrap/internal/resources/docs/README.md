# Platform bootstrap

`Bootstrap[D, R]` is the shared typed runtime construction contract. A service runtime exposes generated `Routes()` plus `Start`, `Ready` and `Close`; Launcher stores the six typed builders in its explicit composition table and iterates them through `Entry`.

`Service[D]` is the separate operator contract for commands and migrations. Operator registration must not start HTTP runtimes or workers. Runtime construction and operator registration are intentionally separate contracts.

`Runtime.Start(startupCtx, workerCtx)` separates process-cancelable startup from the lifetime of workers. `BuildAll` returns any partial runtime set on construction failure so its application coordinator owns rollback; `StartAll` never starts a competing rollback owner. The application must drain HTTP before canceling workers and release database pools only after runtime cleanup completes.

`Route` carries service, HTTP method and pattern, handler, access tier, exposure and policy metadata. `CollectRoutes` validates the combined route set before Gateway starts. Restricted routes must be internal, and duplicate method-pattern pairs fail bootstrap.
