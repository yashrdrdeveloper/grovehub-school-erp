import { cn } from "../../../../../../../utils/cn";
import { TEXT_AS } from "../../../../../constants/text.as";
export const getTextH6Config = (input) => {
    const { className, deviceConfig, restProps } = input;
    const headingClassName = deviceConfig.headingClassNames[TEXT_AS.H6];
    const resolvedClassName = cn(headingClassName, className);
    const rendererProps = { ...restProps, className: resolvedClassName };
    return { renderer: TEXT_AS.H6, rendererProps };
};
