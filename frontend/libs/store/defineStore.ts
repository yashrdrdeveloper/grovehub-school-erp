import type { UnknownAction } from "redux";
import type { StoreDefinition } from "./types/storeDefinition";

export const defineStore = <State, Action extends UnknownAction>(definition: StoreDefinition<State, Action>): StoreDefinition<State, Action> => {
  if (definition.id.trim() === "") throw new TypeError("Store id is required");
  return definition;
};
