import type React from "react";

export type RenderSelectFormValueItem = (
  name: string,
  value: unknown,
  index: number,
) => React.JSX.Element;

export type RenderSelectFormValueItems = (
  name: string,
  values: readonly unknown[],
) => React.ReactNode[];
