import { cn } from "../../../../../../../utils/cn";
import { TEXT_AS } from "../../../../../constants/text.as";
export const getTextParagraphConfig = (input) => {
    const { className, deviceConfig, restProps, size } = input;
    const sizeClassName = deviceConfig.sizeClassNames[size];
    const resolvedClassName = cn(sizeClassName, className);
    const rendererProps = { ...restProps, className: resolvedClassName };
    return { renderer: TEXT_AS.PARAGRAPH, rendererProps };
};
