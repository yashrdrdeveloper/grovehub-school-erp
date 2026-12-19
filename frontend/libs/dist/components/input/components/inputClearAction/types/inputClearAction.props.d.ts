export interface InputClearActionProps {
    clearable: boolean;
    onClear: (() => void) | undefined;
    label: string;
    disabled: boolean;
}
