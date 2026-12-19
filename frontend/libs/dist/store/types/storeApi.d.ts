import type { UnknownAction } from "redux";
import type { StoreDefinition } from "./storeDefinition";
export interface StoreApi<State, Action> {
    getState: () => State;
    subscribe: (listener: () => void) => () => void;
    dispatch: (action: Action) => void;
}
export interface StoreRegistry {
    register: <State, Action extends UnknownAction>(definition: StoreDefinition<State, Action>) => void;
    unregister: (id: string) => void;
    getState: (id: string) => unknown;
    subscribe: (id: string, listener: () => void) => () => void;
    dispatch: (action: UnknownAction) => void;
    resetSessionStores: () => void;
}
