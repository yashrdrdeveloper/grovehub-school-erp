import type { InputRendererProps } from "../../../../templates/inputTemplate/types/inputRenderer.props";
import type {
  DateInputProps,
  DateTimeInputProps,
} from "../../../../types/input.props";

export type GetDateInputProps = (
  props: InputRendererProps["inputProps"],
) => DateInputProps | undefined;

export type GetDateTimeInputProps = (
  props: InputRendererProps["inputProps"],
) => DateTimeInputProps | undefined;
