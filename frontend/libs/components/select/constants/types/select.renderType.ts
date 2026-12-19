import type { SELECT_RENDER_TYPE } from "../select.renderType";

export type SelectRenderType =
  (typeof SELECT_RENDER_TYPE)[keyof typeof SELECT_RENDER_TYPE];
