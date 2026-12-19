import type { ActionMap, ActionMapReducer, ActionType, MappedAction } from "./types/actionMapFunction";

export const actionMapFunction = <State, Payloads extends object>(handlers: ActionMap<State, Payloads>): ActionMapReducer<State, Payloads> => {
  return <Key extends ActionType<Payloads>>(state: State, action: MappedAction<Payloads, Key>): State => handlers[action.type](state, action.payload);
};
