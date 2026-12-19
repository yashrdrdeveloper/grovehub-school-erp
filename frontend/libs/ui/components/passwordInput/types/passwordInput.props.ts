import type { InputProps } from "../../input/types/input.props";

export type PasswordInputProps = Omit<InputProps, "type" | "suffix" | "clearable">;
