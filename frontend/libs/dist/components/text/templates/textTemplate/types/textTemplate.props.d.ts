import type { TextProps } from "../../../types/text.props";
export interface TextTemplateProps extends TextProps {
    as: NonNullable<TextProps["as"]>;
    size: NonNullable<TextProps["size"]>;
}
