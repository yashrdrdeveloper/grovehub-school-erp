import { cn } from "../../../../../../../helpers/cn";
import { TEXT_AS } from "../../../../../constants/text.as";
import type { GetTextElementConfig } from "./types/textTemplate.typeConfig";

export const getTextH3Config: GetTextElementConfig = (input) => {
  const { className, deviceConfig, restProps } = input;
  const headingClassName = deviceConfig.headingClassNames[TEXT_AS.H3];
  const resolvedClassName = cn(headingClassName, className);
  const rendererProps = { ...restProps, className: resolvedClassName };

  return { renderer: TEXT_AS.H3, rendererProps };
};
