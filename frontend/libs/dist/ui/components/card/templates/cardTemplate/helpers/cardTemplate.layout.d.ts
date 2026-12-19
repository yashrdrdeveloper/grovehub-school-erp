import type React from "react";
import type { CardType } from "../../../constants/types/card.type";
import type { CardTemplateProps } from "../types/cardTemplate.props";
import type { GetCardTemplateRenderer } from "./types/cardTemplate.layout";
export declare const CARD_TYPE_VS_RENDERER: Record<CardType, React.ComponentType<CardTemplateProps>>;
export declare const getCardTemplateRenderer: GetCardTemplateRenderer;
