import type { UnknownAction } from "redux";
import type { StoreDefinition } from "./types/storeDefinition";
export declare const defineStore: <State, Action extends UnknownAction>(definition: StoreDefinition<State, Action>) => StoreDefinition<State, Action>;
