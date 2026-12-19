import type { FormatNumericInputValue, ParseNumericInputValue } from "./types/numericInput.value";
export declare const formatNumericInputValue: FormatNumericInputValue;
export declare const getNumericInputDecimalSeparator: (formatValue: (value: number) => string) => string;
export declare const formatNumericInputTypingValue: (value: number | undefined, input: string, formatValue: (value: number) => string) => string;
export declare const getNumericInputCopyValue: (value: number | undefined) => string;
export declare const parseNumericInputValue: ParseNumericInputValue;
