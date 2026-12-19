import type { InputRendererProps } from "../../../../../../templates/inputTemplate/types/inputRenderer.props";
import type { DateRangeInputProps } from "../../../../../../types/input.props";

export type GetDateRangeInputProps = (
  props: InputRendererProps["inputProps"],
) => DateRangeInputProps | undefined;
