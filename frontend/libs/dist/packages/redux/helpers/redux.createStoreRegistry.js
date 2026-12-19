import { configureStore } from "@reduxjs/toolkit";
import { REDUX_ACTION } from "../constants/redux.action";
export const createStoreRegistry = () => {
    const entries = new Map();
    const subscribers = new Map();
    const rootReducer = (state = {}, action) => {
        const nextState = {};
        for (const [id, entry] of entries) {
            if (action.type === REDUX_ACTION.RESET_SESSION && entry.scope === "session") {
                nextState[id] = entry.reduce(undefined, { type: REDUX_ACTION.INITIALIZE });
                continue;
            }
            nextState[id] = entry.reduce(state[id], action);
        }
        return nextState;
    };
    const store = configureStore({ reducer: rootReducer });
    const register = (definition) => {
        const existing = entries.get(definition.id);
        if (existing) {
            if (existing.definition === definition)
                return;
            throw new Error(`A different store is already registered for ${definition.id}`);
        }
        const reduce = (previous, action) => {
            const current = previous === undefined ? definition.initialState() : definition.isState(previous) ? previous : undefined;
            if (current === undefined)
                throw new TypeError(`Store state is invalid for ${definition.id}`);
            return definition.isAction(action) ? definition.reducer(current, action) : current;
        };
        entries.set(definition.id, { definition, scope: definition.scope ?? "app", reduce });
        store.replaceReducer(rootReducer);
    };
    const unregister = (id) => {
        if ((subscribers.get(id) ?? 0) > 0)
            throw new Error(`Cannot remove subscribed store ${id}`);
        if (!entries.delete(id))
            return;
        store.replaceReducer(rootReducer);
    };
    const subscribe = (id, listener) => {
        if (!entries.has(id))
            throw new Error(`Store ${id} must be injected before it is used`);
        subscribers.set(id, (subscribers.get(id) ?? 0) + 1);
        const unsubscribe = store.subscribe(listener);
        return () => {
            unsubscribe();
            const count = subscribers.get(id) ?? 0;
            if (count <= 1)
                subscribers.delete(id);
            else
                subscribers.set(id, count - 1);
        };
    };
    return {
        register,
        unregister,
        getState: (id) => store.getState()[id],
        subscribe,
        dispatch: (action) => { store.dispatch(action); },
        resetSessionStores: () => { store.dispatch({ type: "groovehub/store/RESET_SESSION" }); },
    };
};
