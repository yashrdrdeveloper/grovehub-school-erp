import type React from "react";
import { useEffect, useState } from "react";
import _find from "lodash/find";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { LibraryPreview } from "../../components/libraryPreview";
import { LIBRARY_ENTRIES } from "../../constants/library.entries";
import { getPlaygroundCodeStorageKey } from "../../helpers/playground.codeStorageKey";
import styles from "./styles/DevicePreviewPage.module.css";

export const DevicePreviewPage: React.FC = () => {
  const query = new URLSearchParams(window.location.search);
  const entryId = query.get("devicePreview") ?? "button";
  const entry = _find(LIBRARY_ENTRIES, { id: entryId }) ?? LIBRARY_ENTRIES[0];
  const storageKey = getPlaygroundCodeStorageKey(entryId);
  const [code, setCode] = useState(() => window.localStorage.getItem(storageKey) ?? entry?.code ?? "");

  useEffect(() => {
    const handleCodeStorage = (event: StorageEvent): void => {
      if (event.key !== storageKey) return;
      setCode(event.newValue ?? entry?.code ?? "");
    };

    window.addEventListener("storage", handleCodeStorage);
    return () => window.removeEventListener("storage", handleCodeStorage);
  }, [entry?.code, storageKey]);

  if (entry === undefined) return <Container type={CONTAINER_TYPE.SECTION} />;

  return (
    <Container className={styles.page} type={CONTAINER_TYPE.SECTION}>
      <LibraryPreview code={code} entry={entry} />
    </Container>
  );
};
