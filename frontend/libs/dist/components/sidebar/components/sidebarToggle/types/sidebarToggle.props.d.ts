export interface SidebarToggleProps {
    className: string;
    collapsed: boolean;
    collapseLabel: string | undefined;
    expandLabel: string | undefined;
    label: string;
    onToggle: (() => void) | undefined;
}
