export type LibraryNavPage = "initialization" | "components" | "hooks" | "helpers" | "playground" | "family";

export interface LibraryNavProps {
  activePage: LibraryNavPage;
  activeEntryId: string;
  activeFamily?: string;
  activeResourceName?: string | undefined;
  searchText?: string;
  onEntryChange: (entryId: string) => void;
  onFamilyChange: (family: string) => void;
  onPageChange: (page: LibraryNavPage, resourceName?: string) => void;
}
