import type { InputRendererProps } from "../../../../templates/inputTemplate/types/inputRenderer.props";
import type { SecretInputProps } from "../../../../types/input.props";

export type GetSecretInputProps = (
  props: InputRendererProps["inputProps"],
) => SecretInputProps | undefined;
