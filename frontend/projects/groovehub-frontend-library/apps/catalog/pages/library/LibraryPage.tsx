import type React from "react";
import { useState } from "react";
import { useTheme } from "next-themes";
import _filter from "lodash/filter";
import _find from "lodash/find";
import _omit from "lodash/omit";
import _toLower from "lodash/toLower";
import _trim from "lodash/trim";
import { Button, BUTTON_VARIANT } from "@groovehub/frontend-libs/components/button";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { Input, INPUT_TYPE } from "@groovehub/frontend-libs/components/input";
import { Separator } from "@groovehub/frontend-libs/components/separator";
import { Text, TEXT_AS, TEXT_SIZE, TEXT_TONE } from "@groovehub/frontend-libs/components/text";
import { Theme } from "@groovehub/frontend-libs/components/theme";
import { CodeWorkbench } from "../../components/codeWorkbench";
import { DevicePreview } from "../../components/devicePreview";
import { DeviceSelector } from "../../components/deviceSelector";
import { LibraryNav } from "../../components/libraryNav";
import type { LibraryNavPage } from "../../components/libraryNav/types/libraryNav.props";
import { LibraryPreview } from "../../components/libraryPreview";
import { PropsPanel } from "../../components/propsPanel";
import { ComponentFamilyPage } from "../familyCatalog/ComponentFamilyPage";
import { InitializationPage } from "../initialization/InitializationPage";
import { ResourcePage } from "../resources/ResourcePage";
import type { ResourceCatalogPage } from "../resources/resourceCatalog";
import { DEVICE } from "../../constants/device";
import type { Device } from "../../constants/types/device";
import { LIBRARY_ENTRIES, LIBRARY_FAMILY_PATH } from "../../constants/library.entries";
import { getPlaygroundCodeStorageKey } from "../../helpers/playground.codeStorageKey";
import { matchesLibraryEntry } from "./helpers/libraryPage.filter";
import styles from "./styles/LibraryPage.module.css";

const LIBRARY_VIEW = { PREVIEW: "preview", CODE: "code", PROPS: "props" } as const;
type LibraryView = (typeof LIBRARY_VIEW)[keyof typeof LIBRARY_VIEW];
const LIBRARY_PAGE = { INITIALIZATION: "initialization", COMPONENTS: "components", HOOKS: "hooks", HELPERS: "helpers", PLAYGROUND: "playground", FAMILY: "family" } as const;

export const LibraryPage: React.FC = () => {
  const { resolvedTheme } = useTheme();
  const theme = getTheme(resolvedTheme);
  const [activePage, setActivePage] = useState<LibraryNavPage>(LIBRARY_PAGE.COMPONENTS);
  const [activeFamily, setActiveFamily] = useState<string>("Input");
  const [activeResourceName, setActiveResourceName] = useState<string | undefined>(undefined);
  const [activeEntryId, setActiveEntryId] = useState(LIBRARY_ENTRIES[0]?.id ?? "input");
  const [device, setDevice] = useState<Device>(DEVICE.RESPONSIVE);
  const [searchText, setSearchText] = useState("");
  const [view, setView] = useState<LibraryView>(LIBRARY_VIEW.PREVIEW);
  const [previewVersion, setPreviewVersion] = useState(0);
  const [editedCodeByEntry, setEditedCodeByEntry] = useState<Record<string, string>>({});
  const searchNeedle = _toLower(_trim(searchText));
  const visibleEntries = _filter(LIBRARY_ENTRIES, (entry) => matchesLibraryEntry(entry, searchNeedle));
  const activeEntry = _find(visibleEntries, { id: activeEntryId }) ?? _find(visibleEntries, (entry) => entry.id === activeEntryId) ?? LIBRARY_ENTRIES[0];
  const familyEntries = _filter(LIBRARY_ENTRIES, (entry) => entry.family === activeFamily);

  if (activeEntry === undefined) return <Container type={CONTAINER_TYPE.SECTION} />;

  const code = editedCodeByEntry[activeEntry.id] ?? activeEntry.code;
  const handleCodeChange = (nextCode: string): void => {
    setEditedCodeByEntry((currentCodeByEntry) => ({ ...currentCodeByEntry, [activeEntry.id]: nextCode }));
    window.localStorage.setItem(getPlaygroundCodeStorageKey(activeEntry.id), nextCode);
  };
  const resetExample = (): void => {
    setEditedCodeByEntry((currentCodeByEntry) => _omit(currentCodeByEntry, activeEntry.id));
    window.localStorage.removeItem(getPlaygroundCodeStorageKey(activeEntry.id));
    setPreviewVersion((version) => version + 1);
  };
  const handlePageChange = (page: LibraryNavPage, resourceName?: string): void => {
    setActivePage(page);
    setActiveResourceName(resourceName);
  };
  const handleFamilyChange = (family: string): void => {
    setActiveFamily(family);
    setActiveResourceName(undefined);
    setActivePage(LIBRARY_PAGE.FAMILY);
  };
  const handleEntryChange = (entryId: string): void => {
    setActiveEntryId(entryId);
    setActiveResourceName(undefined);
    setView(LIBRARY_VIEW.PREVIEW);
    setActivePage(LIBRARY_PAGE.PLAYGROUND);
  };

  return (
    <Container className={styles.app} type={CONTAINER_TYPE.SECTION}>
      <Container className={styles.topbar} type={CONTAINER_TYPE.FLEX} align="center" justify="between">
        <Container className={styles.brand} type={CONTAINER_TYPE.FLEX} align="center" gap="sm">
          <Text as={TEXT_AS.H2} size={TEXT_SIZE.MEDIUM}>{__("GrooveHub")}</Text>
          <Separator decorative orientation="vertical" />
          <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("UI library")}</Text>
        </Container>
        <Container className={styles.topbarActions} type={CONTAINER_TYPE.FLEX} align="center" gap="sm">
          <Text size={TEXT_SIZE.SMALL}>{__("Components")}</Text>
          <Input
            aria-label={__("Search library")}
            className={styles.search}
            onChange={(event) => setSearchText(event.currentTarget.value)}
            placeholder={__("Search library")}
            type={INPUT_TYPE.SEARCH}
            value={searchText}
          />
          <Theme.Toggle />
        </Container>
      </Container>
      <Container className={styles.layout} type={CONTAINER_TYPE.GRID} columns={1} gap="xl">
        <Container className={styles.sidebar} gap="lg" type={CONTAINER_TYPE.STACK}>
          <LibraryNav
            activeEntryId={activeEntry.id}
            activeFamily={activeFamily}
            activePage={activePage}
            activeResourceName={activeResourceName}
            onEntryChange={handleEntryChange}
            onFamilyChange={handleFamilyChange}
            onPageChange={handlePageChange}
            searchText={searchText}
          />
        </Container>
        {activePage === LIBRARY_PAGE.INITIALIZATION && <Container className={styles.content} gap="lg" type={CONTAINER_TYPE.STACK}><InitializationPage /></Container>}
        {isResourcePage(activePage) && <Container className={styles.content} gap="lg" type={CONTAINER_TYPE.STACK}><ResourcePage activeResourceName={activeResourceName} page={activePage} searchText={searchText} /></Container>}
        {activePage === LIBRARY_PAGE.FAMILY && <Container className={styles.content} gap="lg" type={CONTAINER_TYPE.STACK}><ComponentFamilyPage entries={familyEntries} family={activeFamily} /></Container>}
        {activePage === LIBRARY_PAGE.PLAYGROUND && <Container className={styles.content} gap="lg" type={CONTAINER_TYPE.STACK}>
          <Container className={styles.breadcrumb} type={CONTAINER_TYPE.FLEX} align="center" gap="sm">
            <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Components")}</Text>
            <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{"/"}</Text>
            <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__(activeEntry.group)}</Text>
          </Container>
          <Container className={styles.entryHeader} type={CONTAINER_TYPE.FLEX} align="start" justify="between">
            <Container className={styles.entryHeading} gap="xs" type={CONTAINER_TYPE.STACK}>
              <Text as={TEXT_AS.H1} size={TEXT_SIZE.LARGE}>{__(activeEntry.name)}</Text>
              <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__(activeEntry.description)}</Text>
            </Container>
            <Text className={styles.entryCount} size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("{{count}} components", { count: visibleEntries.length })}</Text>
          </Container>
          <Container className={styles.packageLine} type={CONTAINER_TYPE.FLEX} align="center" gap="md">
            <Text className={styles.packageName} size={TEXT_SIZE.SMALL}>{"@groovehub/frontend-libs"}</Text>
            <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__(getLibraryEntryPath(activeEntry.family))}</Text>
          </Container>
          <Container className={styles.previewTools} type={CONTAINER_TYPE.FLEX} align="center" justify="between" wrap>
            <Container className={styles.viewTabs} type={CONTAINER_TYPE.FLEX} gap="xs">
              <Button onClick={() => setView(LIBRARY_VIEW.PREVIEW)} size="sm" variant={getViewVariant(view, LIBRARY_VIEW.PREVIEW)}>{__("Preview")}</Button>
              <Button onClick={() => setView(LIBRARY_VIEW.CODE)} size="sm" variant={getViewVariant(view, LIBRARY_VIEW.CODE)}>{__("Code")}</Button>
              <Button onClick={() => setView(LIBRARY_VIEW.PROPS)} size="sm" variant={getViewVariant(view, LIBRARY_VIEW.PROPS)}>{__("Props")}</Button>
            </Container>
            <Container className={styles.previewActions} type={CONTAINER_TYPE.FLEX} align="center" gap="sm" wrap>
              <DeviceSelector onChange={setDevice} value={device} />
              <Button onClick={resetExample} size="sm" variant={BUTTON_VARIANT.GHOST}>{__("Reset")}</Button>
            </Container>
          </Container>
          <Container className={getPreviewStageClassName(view)} type={CONTAINER_TYPE.SECTION} label={__("Component preview")}>
            {view === LIBRARY_VIEW.PREVIEW && device === DEVICE.RESPONSIVE && <LibraryPreview code={code} entry={activeEntry} />}
            {view === LIBRARY_VIEW.PREVIEW && device !== DEVICE.RESPONSIVE && <DevicePreview device={device} entryId={activeEntry.id} theme={theme} version={previewVersion} />}
            {view === LIBRARY_VIEW.CODE && (
              <CodeWorkbench
                code={code}
                device={device}
                entry={activeEntry}
                onCodeChange={handleCodeChange}
                theme={theme}
                version={previewVersion}
              />
            )}
            {view === LIBRARY_VIEW.PROPS && <PropsPanel entry={activeEntry} />}
          </Container>
        </Container>}
      </Container>
    </Container>
  );
};

const getLibraryEntryPath = (family: string): string => {
  const familyPath = LIBRARY_FAMILY_PATH[family] ?? family;
  if (familyPath.startsWith("providers/")) return familyPath;
  return `components/${familyPath}`;
};

const getTheme = (resolvedTheme: string | undefined): "dark" | "light" => {
  if (resolvedTheme === "dark") return "dark";
  return "light";
};

const getViewVariant = (view: LibraryView, option: LibraryView) => {
  if (view === option) return BUTTON_VARIANT.SECONDARY;
  return BUTTON_VARIANT.GHOST;
};

const getPreviewStageClassName = (view: LibraryView): string => {
  const previewStageClassName = styles.previewStage ?? "";
  if (view === LIBRARY_VIEW.CODE) return `${previewStageClassName} ${styles.codeStage ?? ""}`;
  return previewStageClassName;
};

const isResourcePage = (page: LibraryNavPage): page is ResourceCatalogPage => {
  return page === LIBRARY_PAGE.COMPONENTS || page === LIBRARY_PAGE.HOOKS || page === LIBRARY_PAGE.HELPERS;
};

