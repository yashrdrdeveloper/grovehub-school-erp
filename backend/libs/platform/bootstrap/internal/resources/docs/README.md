# Platform bootstrap

`Bootstrap[D, R]` is the shared typed runtime construction contract. A service runtime exposes generated `Routes()` plus `Start`, `Ready` and `Close`; Launcher stores the six typed builders in its explicit composition table and iterates them through `Entry`.

`Service[D]` is the separate operator contract for commands and migrations. Operator registration must not start HTTP runtimes or workers. Runtime construction and operator registration are intentionally separate contracts.

`Route` carries service, HTTP method and pattern, handler, access tier, exposure and policy metadata. `CollectRoutes` validates the combined route set before Gateway starts. Restricted routes must be internal, and duplicate method-pattern pairs fail bootstrap.
