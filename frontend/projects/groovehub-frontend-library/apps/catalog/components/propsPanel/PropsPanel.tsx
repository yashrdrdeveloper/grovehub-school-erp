import type React from "react";
import _map from "lodash/map";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { Text, TEXT_AS, TEXT_SIZE, TEXT_TONE } from "@groovehub/frontend-libs/components/text";
import type { LibraryEntry, LibraryProp } from "../../constants/types/library.entry";
import styles from "./styles/PropsPanel.module.css";

export interface PropsPanelProps {
  entry: LibraryEntry;
}

export const PropsPanel: React.FC<PropsPanelProps> = (props) => {
  const { entry } = props;
  const rows = _map(entry.props, renderProp);

  return (
    <Container aria-label={__("{{name}} props", { name: entry.name })} className={styles.panel} type={CONTAINER_TYPE.STACK}>
      <Container className={styles.heading} type={CONTAINER_TYPE.FLEX} align="center" justify="between">
        <Text as={TEXT_AS.H2} size={TEXT_SIZE.MEDIUM}>{__("{{name}} props", { name: entry.name })}</Text>
        <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("{{count}} props", { count: entry.props.length })}</Text>
      </Container>
      <Container className={styles.header} type={CONTAINER_TYPE.GRID} columns={4}>
        <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Prop")}</Text>
        <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Type")}</Text>
        <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Default")}</Text>
        <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Description")}</Text>
      </Container>
      {rows}
    </Container>
  );
};

const renderProp = (prop: LibraryProp): React.JSX.Element => (
  <Container className={styles.row} key={prop.name} type={CONTAINER_TYPE.GRID} columns={4}>
    <Text className={styles.name} size={TEXT_SIZE.SMALL}>{prop.name}</Text>
    <Text className={styles.value} size={TEXT_SIZE.SMALL}>
      {prop.type}
      {prop.acceptedValues !== undefined && prop.acceptedValues.length > 0 && (
        <span className={styles.acceptedValues}>({prop.acceptedValues.join(" | ")})</span>
      )}
    </Text>
    <Text className={styles.value} size={TEXT_SIZE.SMALL}>{prop.defaultValue}</Text>
    <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__(prop.description)}</Text>
  </Container>
);
