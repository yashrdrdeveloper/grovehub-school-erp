export type ActionType<Payloads extends object> = Extract<keyof Payloads, string>;
export type MappedAction<Payloads extends object, Key extends ActionType<Payloads> = ActionType<Payloads>> = {
    [Current in Key]: {
        type: Current;
        payload: Payloads[Current];
    };
}[Key];
export type ActionMap<State, Payloads extends object> = {
    [Key in ActionType<Payloads>]: (state: State, payload: Payloads[Key]) => State;
};
export type ActionMapReducer<State, Payloads extends object> = <Key extends ActionType<Payloads>>(state: State, action: MappedAction<Payloads, Key>) => State;
export type ActionMapFunction = <State, Payloads extends object>(handlers: ActionMap<State, Payloads>) => ActionMapReducer<State, Payloads>;
