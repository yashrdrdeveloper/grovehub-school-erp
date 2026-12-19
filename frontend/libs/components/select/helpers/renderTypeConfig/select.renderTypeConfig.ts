import { SELECT_RENDER_TYPE } from "../../constants/select.renderType";
import { SELECT_RENDER_TYPE_CONFIG } from "./config/select.renderType";
import type { GetSelectRenderTypeConfig } from "./types/select.renderTypeConfig";

export const getSelectRenderTypeConfig: GetSelectRenderTypeConfig = (
  renderType,
) => {
  const resolvedRenderType = renderType ?? SELECT_RENDER_TYPE.DEFAULT;
  return (
    SELECT_RENDER_TYPE_CONFIG[resolvedRenderType] ??
    SELECT_RENDER_TYPE_CONFIG[SELECT_RENDER_TYPE.DEFAULT]
  );
};
