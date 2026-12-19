export type VisibilityResult = readonly [isVisible: boolean, show: () => void, hide: () => void];
export type UseVisibility = (initialVisibility?: boolean) => VisibilityResult;
