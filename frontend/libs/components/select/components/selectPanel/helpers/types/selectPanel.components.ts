import type React from "react";
import type { SelectGroup } from "../../../../helpers/types/select.groups";
import type { SelectPanelProps } from "../../types/selectPanel.props";

export interface SelectPanelComponents {
  searchInput: React.ReactNode;
  statusMessage: React.ReactNode;
  groups: React.ReactNode[];
  loadingRows: React.ReactNode;
}

export type GetSelectPanelComponents = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
) => SelectPanelComponents;

export type GetSelectPanelGroups = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
) => React.ReactNode[];

export type GetSelectPanelSearchInput = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
) => React.ReactNode;

export type GetSelectPanelStatusMessage = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
) => React.ReactNode;

export type GetSelectPanelLoadingRows = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
) => React.ReactNode;

export type RenderSelectPanelMessage = (message: string) => React.ReactNode;

export type RenderSelectPanelGroup = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
  group: SelectGroup<TValue, TData>,
  index: number,
) => React.JSX.Element;
