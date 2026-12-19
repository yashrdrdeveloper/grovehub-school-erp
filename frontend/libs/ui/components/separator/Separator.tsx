import type React from "react";
import { Separator as SeparatorBase } from "./components/separatorBase/SeparatorBase";
import type { SeparatorProps } from "./types/separator.props";

export const Separator: React.FC<SeparatorProps> = (props) => {
  const { decorative = true, orientation = "horizontal", className } = props;
  return <SeparatorBase className={className} decorative={decorative} orientation={orientation} />;
};
