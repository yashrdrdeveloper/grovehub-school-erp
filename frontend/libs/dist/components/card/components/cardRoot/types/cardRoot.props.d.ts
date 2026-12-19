import type React from "react";
import type { CardRootSize } from "../../../constants/types/card.root";
export interface CardRootProps extends Omit<React.ComponentProps<"div">, "title" | "content"> {
    size?: CardRootSize;
}
