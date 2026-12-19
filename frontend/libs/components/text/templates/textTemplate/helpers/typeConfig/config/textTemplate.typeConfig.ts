import { TEXT_AS } from "../../../../../constants/text.as";
import type { TextAs } from "../../../../../constants/types/text.as";
import { getTextH1Config } from "./text.h1";
import { getTextH2Config } from "./text.h2";
import { getTextH3Config } from "./text.h3";
import { getTextH4Config } from "./text.h4";
import { getTextH5Config } from "./text.h5";
import { getTextH6Config } from "./text.h6";
import { getTextLabelConfig } from "./text.label";
import { getTextParagraphConfig } from "./text.paragraph";
import { getTextSpanConfig } from "./text.span";
import type { GetTextElementConfig } from "./types/textTemplate.typeConfig";

export const TEXT_TEMPLATE_TYPE_CONFIG: Record<TextAs, GetTextElementConfig> = {
  [TEXT_AS.PARAGRAPH]: getTextParagraphConfig,
  [TEXT_AS.SPAN]: getTextSpanConfig,
  [TEXT_AS.LABEL]: getTextLabelConfig,
  [TEXT_AS.H1]: getTextH1Config,
  [TEXT_AS.H2]: getTextH2Config,
  [TEXT_AS.H3]: getTextH3Config,
  [TEXT_AS.H4]: getTextH4Config,
  [TEXT_AS.H5]: getTextH5Config,
  [TEXT_AS.H6]: getTextH6Config,
};
