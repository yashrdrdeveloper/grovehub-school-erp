import type React from "react";
import { lazy, Suspense } from "react";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { Text, TEXT_SIZE, TEXT_TONE } from "@groovehub/frontend-libs/components/text";
import styles from "./styles/CodePanel.module.css";
import type { CodePanelProps } from "./types/codePanel.props";

const CodeEditor = lazy(() => import("./components/codeEditor").then((module) => ({ default: module.CodeEditor })));

export const CodePanel: React.FC<CodePanelProps> = (props) => {
  const { code, onChange, theme } = props;

  return (
    <Container className={styles.panel}>
      <Container className={styles.heading} type={CONTAINER_TYPE.FLEX} align="center" justify="between">
        <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Edit example")}</Text>
        <Text className={styles.language} size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("JSX")}</Text>
      </Container>
      <Suspense fallback={<Text className={styles.loading} size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Loading code editor")}</Text>}>
        <CodeEditor code={code} onChange={onChange} theme={theme} />
      </Suspense>
    </Container>
  );
};
