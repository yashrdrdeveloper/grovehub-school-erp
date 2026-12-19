import type React from "react";
import type { CardType } from "../../../constants/types/card.type";
export interface CardTemplateRendererProps extends Omit<React.ComponentProps<"div">, "children" | "content" | "title"> {
    action?: React.ReactNode;
    children?: React.ReactNode;
    content?: React.ReactNode;
    description?: React.ReactNode;
    deviceClassName: string;
    footer?: React.ReactNode;
    header?: React.ReactNode;
    title?: React.ReactNode;
    type?: CardType;
}
