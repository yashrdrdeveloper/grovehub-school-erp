import type { InputRendererProps } from "../../../../templates/inputTemplate/types/inputRenderer.props";
import type { PhoneNumberInputProps } from "../../../../types/input.props";

export type GetPhoneNumberInputProps = (
  props: InputRendererProps["inputProps"],
) => PhoneNumberInputProps | undefined;
