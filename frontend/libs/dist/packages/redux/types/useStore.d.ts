import type { UnknownAction } from "redux";
import type { StoreDefinition } from "./storeDefinition";
export interface StoreHookResult<State, Action> {
    state: State;
    dispatch: (action: Action) => void;
}
export type UseStore = <State, Action extends UnknownAction>(definition: StoreDefinition<State, Action>) => StoreHookResult<State, Action>;
