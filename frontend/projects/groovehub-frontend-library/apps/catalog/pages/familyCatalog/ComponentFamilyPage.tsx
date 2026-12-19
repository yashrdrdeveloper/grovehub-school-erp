import type React from "react";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { Separator } from "@groovehub/frontend-libs/components/separator";
import { Text, TEXT_AS, TEXT_SIZE, TEXT_TONE } from "@groovehub/frontend-libs/components/text";
import { LibraryPreview } from "../../components/libraryPreview";
import type { LibraryEntry } from "../../constants/types/library.entry";
import styles from "./styles/ComponentFamilyPage.module.css";

export interface ComponentFamilyPageProps {
  family: string;
  entries: readonly LibraryEntry[];
}

export const ComponentFamilyPage: React.FC<ComponentFamilyPageProps> = (props) => {
  const { entries, family } = props;

  return (
    <Container className={styles.page} gap="lg" type={CONTAINER_TYPE.STACK}>
      <Container className={styles.heading} gap="xs" type={CONTAINER_TYPE.STACK}>
        <Text as={TEXT_AS.H1} size={TEXT_SIZE.LARGE}>{__(family)}</Text>
        <Text tone={TEXT_TONE.MUTE}>{__("Interactive examples for every {{family}} component in this group.", { family: __(family) })}</Text>
      </Container>
      <Container className={styles.examples} gap="lg" type={CONTAINER_TYPE.GRID} columns={2}>
        {entries.map((entry) => (
          <Container className={styles.example} gap="sm" key={entry.id} type={CONTAINER_TYPE.STACK}>
            <Container className={styles.exampleHeading} gap="xs" type={CONTAINER_TYPE.STACK}>
              <Text as={TEXT_AS.H2} size={TEXT_SIZE.MEDIUM}>{__(entry.name)}</Text>
              <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__(entry.description)}</Text>
            </Container>
            <LibraryPreview entry={entry} />
            <Separator decorative />
          </Container>
        ))}
      </Container>
    </Container>
  );
};
