import type React from "react";
import { useState } from "react";
import _filter from "lodash/filter";
import _find from "lodash/find";
import _map from "lodash/map";
import _toLower from "lodash/toLower";
import _trim from "lodash/trim";
import { ChevronDown } from "lucide-react";
import { Button, BUTTON_VARIANT } from "@groovehub/frontend-libs/components/button";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { Text, TEXT_SIZE, TEXT_TONE } from "@groovehub/frontend-libs/components/text";
import { LIBRARY_ENTRIES } from "../../constants/library.entries";
import { LIBRARY_RESOURCES } from "../../pages/resources/resourceCatalog";
import type { LibraryResourceGroup } from "../../pages/resources/resourceCatalog";
import type { LibraryNavPage, LibraryNavProps } from "./types/libraryNav.props";
import styles from "./styles/LibraryNav.module.css";

const COMPONENT_GROUPS: readonly LibraryResourceGroup[] = ["Input", "Select", "Button", "Avatar", "Text", "Forms", "Structure", "Workflow", "Navigation", "Appearance", "Foundation", "Packages"];

export const LibraryNav: React.FC<LibraryNavProps> = (props) => {
  const { activeEntryId, activeFamily, activePage, activeResourceName, onEntryChange, onFamilyChange, onPageChange, searchText = "" } = props;
  const [expanded, setExpanded] = useState<Record<string, boolean>>({ components: true, hooks: false, helpers: false, "group:Input": false, "group:Select": false });
  const needle = _toLower(_trim(searchText));

  return (
    <Container className={styles.nav} gap="md" type={CONTAINER_TYPE.STACK}>
      <Container className={styles.rootSection} gap="xs" type={CONTAINER_TYPE.STACK}>
        <Text className={styles.sectionLabel} size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Getting started")}</Text>
        <Button className={styles.navButton} onClick={() => onPageChange("initialization")} size="sm" variant={activePage === "initialization" ? BUTTON_VARIANT.SECONDARY : BUTTON_VARIANT.GHOST}>{__("Initialization")}</Button>
      </Container>

      <NavSection expanded={expanded.components ?? false} label={__("Components")} onToggle={() => setExpanded((current) => ({ ...current, components: !(current.components ?? false) }))}>
        <Button className={styles.navButton} onClick={() => onPageChange("components")} size="sm" variant={activePage === "components" ? BUTTON_VARIANT.SECONDARY : BUTTON_VARIANT.GHOST}>{__("All components")}</Button>
        {_map(COMPONENT_GROUPS, (group) => renderComponentGroup(group, needle, expanded[`group:${group}`] ?? false, activePage, activeFamily, activeEntryId, activeResourceName, () => toggleGroup(group, setExpanded, onFamilyChange, onPageChange), onEntryChange, onPageChange))}
      </NavSection>

      <NavSection expanded={expanded.hooks ?? false} label={__("Hooks")} onToggle={() => setExpanded((current) => ({ ...current, hooks: !(current.hooks ?? false) }))}>
        {_map(_filter(LIBRARY_RESOURCES.hooks, (resource) => matchesSearch(resource.name, needle)), (resource) => (
          <Button className={styles.navButton} key={resource.name} onClick={() => onPageChange("hooks", resource.name)} size="sm" variant={getResourceVariant(activePage, activeResourceName, "hooks", resource.name)}>{__(resource.name)}</Button>
        ))}
      </NavSection>

      <NavSection expanded={expanded.helpers ?? false} label={__("Helpers")} onToggle={() => setExpanded((current) => ({ ...current, helpers: !(current.helpers ?? false) }))}>
        {_map(_filter(LIBRARY_RESOURCES.helpers, (resource) => matchesSearch(resource.name, needle)), (resource) => (
          <Button className={styles.navButton} key={resource.name} onClick={() => onPageChange("helpers", resource.name)} size="sm" variant={getResourceVariant(activePage, activeResourceName, "helpers", resource.name)}>{__(resource.name)}</Button>
        ))}
      </NavSection>
    </Container>
  );
};

interface NavSectionProps {
  children: React.ReactNode;
  expanded: boolean;
  label: string;
  onToggle: () => void;
}

const NavSection: React.FC<NavSectionProps> = (props) => {
  const { children, expanded, label, onToggle } = props;
  const sectionId = `library-nav-${label.toLowerCase().replaceAll(" ", "-")}`;

  return (
    <Container className={styles.rootSection} gap="xs" type={CONTAINER_TYPE.STACK}>
      <Button aria-controls={sectionId} aria-expanded={expanded} className={styles.sectionButton} onClick={onToggle} size="sm" variant={BUTTON_VARIANT.GHOST}>
        <Text as="span">{label}</Text>
        <ChevronDown aria-hidden="true" className={expanded ? styles.chevronOpen : styles.chevron} size={16} />
      </Button>
      {expanded && <Container className={styles.sectionItems} gap="xs" id={sectionId} type={CONTAINER_TYPE.STACK}>{children}</Container>}
    </Container>
  );
};

const renderComponentGroup = (group: LibraryResourceGroup, needle: string, expanded: boolean, activePage: LibraryNavPage, activeFamily: string | undefined, activeEntryId: string, activeResourceName: string | undefined, onToggle: () => void, onEntryChange: LibraryNavProps["onEntryChange"], onPageChange: LibraryNavProps["onPageChange"]): React.JSX.Element | null => {
  const resources = _filter(LIBRARY_RESOURCES.components, (resource) => resource.group === group && matchesSearch(resource.name, needle));
  if (resources.length === 0) return null;
  const entries = _filter(LIBRARY_ENTRIES, (entry) => entry.family === group && matchesSearch(entry.name, needle));
  const isFamily = group === "Input" || group === "Select";
  const isActive = activePage === "family" && activeFamily === group;
  const children = isFamily
    ? _map(entries, (entry) => <Button className={styles.childButton} key={entry.id} onClick={() => onEntryChange(entry.id)} size="sm" variant={entry.id === activeEntryId ? BUTTON_VARIANT.SECONDARY : BUTTON_VARIANT.GHOST}>{__(entry.name)}</Button>)
    : _map(resources, (resource) => renderResource(resource.name, group, activeEntryId, activeResourceName, onEntryChange, onPageChange));

  return (
    <Container className={styles.group} gap="xs" key={group} type={CONTAINER_TYPE.STACK}>
      <Button aria-expanded={expanded} className={styles.groupButton} onClick={onToggle} size="sm" variant={isActive || activeResourceName === group ? BUTTON_VARIANT.SECONDARY : BUTTON_VARIANT.GHOST}>
        <Text as="span">{__(group)}</Text>
        <ChevronDown aria-hidden="true" className={expanded ? styles.chevronOpen : styles.chevron} size={15} />
      </Button>
      {expanded && <Container className={styles.groupItems} gap="xs" type={CONTAINER_TYPE.STACK}>{children}</Container>}
    </Container>
  );
};

const renderResource = (name: string, group: LibraryResourceGroup, activeEntryId: string, activeResourceName: string | undefined, onEntryChange: LibraryNavProps["onEntryChange"], onPageChange: LibraryNavProps["onPageChange"]): React.JSX.Element => {
  const entry = _find(LIBRARY_ENTRIES, { name });
  const handleClick = (): void => {
    if (entry !== undefined) {
      onEntryChange(entry.id);
      return;
    }
    onPageChange("components", name);
  };
  const variant = activeResourceName === name || (entry !== undefined && entry.id === activeEntryId && activeResourceName === undefined) ? BUTTON_VARIANT.SECONDARY : BUTTON_VARIANT.GHOST;

  return <Button className={styles.childButton} key={`${group}-${name}`} onClick={handleClick} size="sm" variant={variant}>{__(name)}</Button>;
};

const toggleGroup = (group: LibraryResourceGroup, setExpanded: React.Dispatch<React.SetStateAction<Record<string, boolean>>>, onFamilyChange: LibraryNavProps["onFamilyChange"], onPageChange: LibraryNavProps["onPageChange"]): void => {
  setExpanded((current) => ({ ...current, [`group:${group}`]: !(current[`group:${group}`] ?? false) }));
  if (group === "Input" || group === "Select") onFamilyChange(group);
  else onPageChange("components", group);
};

const matchesSearch = (value: string, needle: string): boolean => {
  return needle.length === 0 || _toLower(value).includes(needle);
};

const getResourceVariant = (activePage: LibraryNavPage, activeResourceName: string | undefined, page: LibraryNavPage, resourceName: string) => {
  if (activePage === page && activeResourceName === resourceName) return BUTTON_VARIANT.SECONDARY;
  return BUTTON_VARIANT.GHOST;
};
