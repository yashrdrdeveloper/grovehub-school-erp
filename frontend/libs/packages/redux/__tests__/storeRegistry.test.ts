import { describe, expect, it } from "vitest";
import { createStoreRegistry } from "../helpers/redux.createStoreRegistry";
import type { StoreDefinition } from "../types/storeDefinition";

interface CounterState { count: number }
type CounterAction = { type: "counter/increment" };
const counter: StoreDefinition<CounterState, CounterAction> = {
  id: "counter",
  scope: "session",
  initialState: () => ({ count: 0 }),
  isState: (state): state is CounterState => typeof state === "object" && state !== null && "count" in state && typeof state.count === "number",
  isAction: (action): action is CounterAction => action.type === "counter/increment",
  reducer: (state) => ({ count: state.count + 1 }),
};

describe("store registry", () => {
  it("registers idempotently, reduces actions, and resets session scope", () => {
    const registry = createStoreRegistry();
    registry.register(counter);
    registry.register(counter);
    registry.dispatch({ type: "counter/increment" });
    expect(registry.getState("counter")).toEqual({ count: 1 });
    registry.resetSessionStores();
    expect(registry.getState("counter")).toEqual({ count: 0 });
  });

  it("rejects a different definition with an existing id", () => {
    const registry = createStoreRegistry();
    registry.register(counter);
    expect(() => registry.register({ ...counter, initialState: () => ({ count: 5 }) })).toThrow("A different store is already registered");
  });

  it("blocks removal while a store has a subscriber and allows it after cleanup", () => {
    const registry = createStoreRegistry();
    registry.register(counter);
    const unsubscribe = registry.subscribe("counter", () => undefined);
    expect(() => registry.unregister("counter")).toThrow("Cannot remove subscribed store");
    unsubscribe();
    registry.unregister("counter");
    expect(registry.getState("counter")).toBeUndefined();
  });
});
