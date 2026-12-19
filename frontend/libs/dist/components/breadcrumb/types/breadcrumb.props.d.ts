export interface BreadcrumbItem {
    label: string;
    href?: string;
    current?: boolean;
}
export interface BreadcrumbProps {
    items: readonly BreadcrumbItem[];
    label: string;
    className?: string;
}
