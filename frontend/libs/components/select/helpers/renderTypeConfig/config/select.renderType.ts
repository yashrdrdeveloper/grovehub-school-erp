import React from "react";
import { AsyncSelectWrapper } from "../../../components/asyncSelectWrapper";
import { DefaultSelectWrapper } from "../../../components/defaultSelectWrapper";
import { SELECT_RENDER_TYPE } from "../../../constants/select.renderType";
import type { SelectRenderType } from "../../../constants/types/select.renderType";
import type { SelectProps } from "../../../types/select.props";
import type {
  SelectRenderTypeConfig,
  SelectRenderTypeRenderer,
} from "../types/select.renderTypeConfig";

const renderSelect: SelectRenderTypeRenderer = <TData, TValue>(
  props: SelectProps<TData, TValue>,
): React.JSX.Element => {
  const { renderType } = props;

  if (renderType === SELECT_RENDER_TYPE.ASYNC) {
    return React.createElement(AsyncSelectWrapper<TData, TValue>, props);
  }

  return React.createElement(DefaultSelectWrapper<TData, TValue>, props);
};

export const SELECT_RENDER_TYPE_CONFIG: Record<
  SelectRenderType,
  SelectRenderTypeConfig
> = {
  [SELECT_RENDER_TYPE.DEFAULT]: { renderer: renderSelect },
  [SELECT_RENDER_TYPE.ASYNC]: { renderer: renderSelect },
};
