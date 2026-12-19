import type React from "react";
import { CardTemplate } from "./templates/cardTemplate";
import type { CardProps } from "./types/card.props";

export const Card: React.FC<CardProps> = (props) => {
  return <CardTemplate {...props} />;
};
