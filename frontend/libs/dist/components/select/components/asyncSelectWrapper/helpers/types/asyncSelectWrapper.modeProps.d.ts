import type { AsyncSelectOptionsState } from "../../hooks/useAsyncOptions/types/useAsyncOptions.props";
import type { AsyncSelectWrapperProps } from "../../types/asyncSelectWrapper.props";
import type { SelectOption } from "../../../../types/select.props";
import type { SelectModeRendererProps } from "../../../selectModeRenderer/types/selectModeRenderer.props";
export interface AsyncSelectWrapperModePropsOptions<TData, TValue> {
    options: readonly SelectOption<TValue, TData>[];
    searchText: string;
    onSearchChange: (searchText: string) => void;
    onOpenChange: (open: boolean) => void;
    asyncOptions: AsyncSelectOptionsState<TData>;
}
export type GetAsyncSelectWrapperModeProps = <TData, TValue>(props: AsyncSelectWrapperProps<TData, TValue>, options: AsyncSelectWrapperModePropsOptions<TData, TValue>) => SelectModeRendererProps<TData, TValue>;
