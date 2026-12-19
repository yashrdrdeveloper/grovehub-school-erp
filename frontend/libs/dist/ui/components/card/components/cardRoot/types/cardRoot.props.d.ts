import type React from "react";
import type { CardRootSize } from "../../../constants/types/card.root";
export interface CardRootProps extends React.ComponentProps<"div"> {
    size?: CardRootSize;
}
