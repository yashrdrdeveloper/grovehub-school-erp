import type React from "react";
import { LiveError, LivePreview, LiveProvider } from "react-live";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { Text, TEXT_SIZE, TEXT_TONE } from "@groovehub/frontend-libs/components/text";
import { DevicePreview } from "../devicePreview";
import { CodePanel } from "../codePanel";
import { DEVICE } from "../../constants/device";
import { PLAYGROUND_SCOPE } from "../libraryPreview/helpers/libraryPreview.scope";
import type { CodeWorkbenchProps } from "./types/codeWorkbench.props";
import styles from "./styles/CodeWorkbench.module.css";

export const CodeWorkbench: React.FC<CodeWorkbenchProps> = (props) => {
  const { code, device, entry, onCodeChange, theme, version } = props;
  let preview: React.JSX.Element;

  if (device === DEVICE.RESPONSIVE) {
    preview = (
      <Container className={styles.livePreview} type={CONTAINER_TYPE.SECTION} label={entry.name}>
        <LivePreview />
        <LiveError className={styles.error} />
      </Container>
    );
  } else {
    preview = <DevicePreview compact device={device} entryId={entry.id} theme={theme} version={version} />;
  }

  return (
    <LiveProvider code={code} scope={PLAYGROUND_SCOPE}>
      <Container className={styles.workbench} type={CONTAINER_TYPE.GRID} columns={2} gap="md">
        <CodePanel code={code} onChange={onCodeChange} theme={theme} />
        <Container className={styles.previewPane} type={CONTAINER_TYPE.SECTION} label={`${entry.name} live preview`}>
          <Container className={styles.previewLabel} type={CONTAINER_TYPE.FLEX} align="center" justify="between">
            <Text size={TEXT_SIZE.SMALL}>{__(entry.name)}</Text>
            <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{getPreviewModeLabel(device)}</Text>
          </Container>
          {preview}
        </Container>
      </Container>
    </LiveProvider>
  );
};

const getPreviewModeLabel = (device: CodeWorkbenchProps["device"]): string => {
  if (device === DEVICE.RESPONSIVE) return __("Responsive");
  return __("Fixed viewport");
};
