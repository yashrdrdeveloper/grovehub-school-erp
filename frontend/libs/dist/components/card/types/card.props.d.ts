import type React from "react";
import type { CardDensity } from "../constants/types/card.density";
import type { CARD_TYPE } from "../constants/card.type";
export interface CardBaseProps extends Omit<React.ComponentProps<"div">, "children" | "title" | "content"> {
    density?: CardDensity;
}
export interface CustomCardProps extends CardBaseProps {
    type?: typeof CARD_TYPE.CUSTOM;
    children: React.ReactNode;
    header?: never;
    title?: never;
    description?: never;
    action?: never;
    content?: never;
    footer?: never;
}
export interface StructuredCardProps extends CardBaseProps {
    type: typeof CARD_TYPE.STRUCTURED;
    header?: React.ReactNode;
    title?: React.ReactNode;
    description?: React.ReactNode;
    action?: React.ReactNode;
    content: React.ReactNode;
    footer?: React.ReactNode;
    children?: never;
}
export type CardProps = CustomCardProps | StructuredCardProps;
