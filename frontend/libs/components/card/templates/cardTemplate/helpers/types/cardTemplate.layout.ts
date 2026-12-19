import type React from "react";
import type { CardType } from "../../../../constants/types/card.type";
import type { CardTemplateRendererProps } from "../../types/cardTemplate.rendererProps";

export type GetCardTemplateRenderer = (type: CardType) => React.ComponentType<CardTemplateRendererProps>;
