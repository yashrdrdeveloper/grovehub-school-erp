import type React from "react";
import type { CardType } from "../../../constants/types/card.type";
import type { CardTemplateRendererProps } from "../types/cardTemplate.rendererProps";
import type { GetCardTemplateRenderer } from "./types/cardTemplate.layout";
export declare const CARD_TYPE_VS_RENDERER: Record<CardType, React.ComponentType<CardTemplateRendererProps>>;
export declare const getCardTemplateRenderer: GetCardTemplateRenderer;
