export interface SelectOpenState {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export type UseSelectOpenState = (
  onOpenChange?: (open: boolean) => void,
) => SelectOpenState;
