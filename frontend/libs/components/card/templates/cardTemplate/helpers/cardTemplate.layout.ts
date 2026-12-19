import type React from "react";
import _get from "lodash/get";
import { CARD_TYPE } from "../../../constants/card.type";
import type { CardType } from "../../../constants/types/card.type";
import { CustomCardTemplate } from "../layout/customCardTemplate/CustomCardTemplate";
import { StructuredCardTemplate } from "../layout/structuredCardTemplate/StructuredCardTemplate";
import type { CardTemplateRendererProps } from "../types/cardTemplate.rendererProps";
import type { GetCardTemplateRenderer } from "./types/cardTemplate.layout";

export const CARD_TYPE_VS_RENDERER: Record<CardType, React.ComponentType<CardTemplateRendererProps>> = {
  [CARD_TYPE.CUSTOM]: CustomCardTemplate,
  [CARD_TYPE.STRUCTURED]: StructuredCardTemplate,
};

export const getCardTemplateRenderer: GetCardTemplateRenderer = (type) => {
  return _get(CARD_TYPE_VS_RENDERER, type, CustomCardTemplate);
};
