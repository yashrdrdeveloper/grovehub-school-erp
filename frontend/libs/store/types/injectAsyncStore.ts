import type { UnknownAction } from "redux";
import type { StoreRegistry } from "./storeApi";
import type { StoreDefinition } from "./storeDefinition";

export type InjectAsyncStore = <State, Action extends UnknownAction>(registry: StoreRegistry, definition: StoreDefinition<State, Action>) => () => void;
