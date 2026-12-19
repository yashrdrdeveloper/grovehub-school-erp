import type { InputRendererProps } from "../../../../templates/inputTemplate/types/inputRenderer.props";
import type { TimeInputProps } from "../../../../types/input.props";

export type GetTimeInputProps = (
  props: InputRendererProps["inputProps"],
) => TimeInputProps | undefined;
