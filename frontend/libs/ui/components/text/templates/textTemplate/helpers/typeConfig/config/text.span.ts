import { cn } from "../../../../../../../helpers/cn";
import { TEXT_AS } from "../../../../../constants/text.as";
import type { GetTextElementConfig } from "./types/textTemplate.typeConfig";

export const getTextSpanConfig: GetTextElementConfig = (input) => {
  const { className, deviceConfig, restProps, size } = input;
  const sizeClassName = deviceConfig.sizeClassNames[size];
  const resolvedClassName = cn(sizeClassName, className);
  const rendererProps = { ...restProps, className: resolvedClassName };

  return { renderer: TEXT_AS.SPAN, rendererProps };
};
