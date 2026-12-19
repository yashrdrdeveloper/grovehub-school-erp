import type { DebouncedFunc } from "lodash";
import type { Dispatch, SetStateAction } from "react";

export type CreateDebouncedUpdater = <Value>(
  setValue: Dispatch<SetStateAction<Value>>,
  delayMs: number,
) => DebouncedFunc<(value: Value) => void>;
