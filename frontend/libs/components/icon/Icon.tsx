import type React from "react";
import { IconTemplate } from "./templates/iconTemplate/IconTemplate";
import type { IconProps } from "./types/icon.props";

export const Icon = (props: IconProps): React.JSX.Element => {
  return <IconTemplate {...props} />;
};
