import type React from "react";
import { LiveError, LivePreview, LiveProvider } from "react-live";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { PLAYGROUND_SCOPE } from "./helpers/libraryPreview.scope";
import type { LibraryPreviewProps } from "./types/libraryPreview.props";
import styles from "./styles/LibraryPreview.module.css";

export const LibraryPreview: React.FC<LibraryPreviewProps> = (props) => {
  const { code, entry } = props;
  const previewCode = code ?? entry.code;

  return (
    <LiveProvider code={previewCode} scope={PLAYGROUND_SCOPE}>
      <Container className={styles.preview} type={CONTAINER_TYPE.SECTION}>
        <LivePreview className={styles.liveComponent} />
        <LiveError className={styles.error} />
      </Container>
    </LiveProvider>
  );
};
