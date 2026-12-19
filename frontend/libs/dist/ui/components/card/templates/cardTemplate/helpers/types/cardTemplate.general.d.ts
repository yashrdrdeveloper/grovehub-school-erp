import type { CardTemplateProps } from "../../types/cardTemplate.props";
import type { CustomCardProps } from "../../../../types/card.props";
export type IsCustomCard = (props: CardTemplateProps) => props is CustomCardProps;
