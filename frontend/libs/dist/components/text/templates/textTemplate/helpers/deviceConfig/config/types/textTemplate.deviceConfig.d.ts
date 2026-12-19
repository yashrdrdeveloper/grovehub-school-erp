import type { TextHeadingLevel } from "../../../../../../constants/types/text.headingLevel";
import type { TextSize } from "../../../../../../constants/types/text.size";
export interface TextTemplateDeviceConfig {
    headingClassNames: Record<TextHeadingLevel, string>;
    sizeClassNames: Record<TextSize, string>;
}
