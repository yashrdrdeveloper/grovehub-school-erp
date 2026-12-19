import type { ActionMap, ActionMapReducer } from "./types/actionMapFunction";
export declare const actionMapFunction: <State, Payloads extends object>(handlers: ActionMap<State, Payloads>) => ActionMapReducer<State, Payloads>;
