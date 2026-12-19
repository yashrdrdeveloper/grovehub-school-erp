import type React from "react";
import type { CardTemplateProps } from "../../types/cardTemplate.props";
export type GetCardTemplateRenderer = (props: CardTemplateProps) => React.ComponentType<CardTemplateProps>;
