import type React from "react";

export interface SelectInputClearActionInput {
  value: string;
  clearSearch: () => void;
}

export type GetSelectInputClearAction = (
  input: SelectInputClearActionInput,
) => React.ReactNode;
