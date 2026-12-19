import { TEXT_SIZE } from "../../../constants/text.size";
import { TEXT_AS } from "../../../constants/text.as";
import type { TextHeadingLevel } from "../../../constants/types/text.headingLevel";
import type { TextSize } from "../../../constants/types/text.size";

export const TEXT_TEMPLATE_DESKTOP_SIZE_CLASSES: Record<TextSize, string> = {
  [TEXT_SIZE.SMALL]: "text-sm leading-5",
  [TEXT_SIZE.MEDIUM]: "text-sm leading-5",
  [TEXT_SIZE.LARGE]: "text-base leading-6",
};

export const TEXT_TEMPLATE_DESKTOP_HEADING_CLASSES: Record<TextHeadingLevel, string> = {
  [TEXT_AS.H1]: "text-3xl leading-tight font-semibold",
  [TEXT_AS.H2]: "text-2xl leading-tight font-semibold",
  [TEXT_AS.H3]: "text-xl leading-6 font-semibold",
  [TEXT_AS.H4]: "text-lg leading-6 font-semibold",
  [TEXT_AS.H5]: "text-base leading-5 font-semibold",
  [TEXT_AS.H6]: "text-sm leading-5 font-semibold",
};
