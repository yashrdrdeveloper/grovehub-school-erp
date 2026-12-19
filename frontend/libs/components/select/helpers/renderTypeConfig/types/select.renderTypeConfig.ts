import type React from "react";
import type { SelectRenderType } from "../../../constants/types/select.renderType";
import type { SelectProps } from "../../../types/select.props";

export type SelectRenderTypeRenderer = <TData = unknown, TValue = string>(
  props: SelectProps<TData, TValue>,
) => React.JSX.Element;

export interface SelectRenderTypeConfig {
  renderer: SelectRenderTypeRenderer;
}

export type GetSelectRenderTypeConfig = (
  renderType: SelectRenderType | undefined,
) => SelectRenderTypeConfig;
