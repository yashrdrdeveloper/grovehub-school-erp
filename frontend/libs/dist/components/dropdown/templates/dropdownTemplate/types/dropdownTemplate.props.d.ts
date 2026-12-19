import type { DropdownProps } from "../../../types/dropdown.props";
export interface DropdownTemplateProps extends DropdownProps {
    onOpenChange: (open: boolean) => void;
    open: boolean;
}
