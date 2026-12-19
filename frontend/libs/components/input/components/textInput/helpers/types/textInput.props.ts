import type { InputRendererProps } from "../../../../templates/inputTemplate/types/inputRenderer.props";
import type { StandardInputProps } from "../../../../types/input.props";

export type GetTextInputProps = (
  props: InputRendererProps["inputProps"],
) => StandardInputProps | undefined;
