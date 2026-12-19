import type React from "react";
import { SELECT_RENDER_TYPE } from "./constants/select.renderType";
import { getSelectRenderTypeConfig } from "./helpers/renderTypeConfig";
import type { SelectProps } from "./types/select.props";

export const Select = <TData = unknown, TValue = string>(
  props: SelectProps<TData, TValue>,
): React.JSX.Element => {
  const { renderType: requestedRenderType = SELECT_RENDER_TYPE.DEFAULT } =
    props;
  const renderTypeConfig = getSelectRenderTypeConfig(requestedRenderType);
  const Renderer = renderTypeConfig.renderer;

  return <Renderer {...props} />;
};
