import type { UnknownAction } from "redux";
export type StoreScope = "session" | "app" | "route";
export type StoreActionGuard<Action extends UnknownAction> = (action: UnknownAction) => action is Action;
export type StoreStateGuard<State> = (state: unknown) => state is State;
export interface StoreDefinition<State, Action extends UnknownAction> {
    id: string;
    scope?: StoreScope;
    initialState: () => State;
    isState: StoreStateGuard<State>;
    isAction: StoreActionGuard<Action>;
    reducer: (state: State, action: Action) => State;
}
