import type React from "react";
import _filter from "lodash/filter";
import _map from "lodash/map";
import _uniq from "lodash/uniq";
import _includes from "lodash/includes";
import _toLower from "lodash/toLower";
import _trim from "lodash/trim";
import { Code } from "@groovehub/frontend-libs/components/code";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { Separator } from "@groovehub/frontend-libs/components/separator";
import { Text, TEXT_AS, TEXT_SIZE, TEXT_TONE } from "@groovehub/frontend-libs/components/text";
import { LIBRARY_RESOURCES } from "./resourceCatalog";
import type { ResourceCatalogPage } from "./resourceCatalog";
import styles from "./ResourcePage.module.css";

export interface ResourcePageProps {
  page: ResourceCatalogPage;
  searchText?: string;
  activeResourceName?: string | undefined;
}

const PAGE_CONTENT: Record<ResourceCatalogPage, { title: string; description: string }> = {
  components: { title: "Components", description: "Available component entry points in the GrooveHub frontend library." },
  hooks: { title: "Hooks", description: "Reusable state, responsive, and query hooks." },
  helpers: { title: "Helpers", description: "Public HTTP and formatting utilities available to applications." },
};

export const ResourcePage: React.FC<ResourcePageProps> = (props) => {
  const { activeResourceName, page, searchText = "" } = props;
  const content = PAGE_CONTENT[page];
  const needle = _toLower(_trim(searchText));
  const resources = _filter(LIBRARY_RESOURCES[page], (resource) => {
    const searchable = _toLower(`${resource.name} ${resource.path} ${resource.description}`);
    const matchesSearch = needle.length === 0 || _includes(searchable, needle);
    const matchesSelection =
      activeResourceName === undefined ||
      resource.group === activeResourceName ||
      resource.name === activeResourceName;
    return matchesSearch && matchesSelection;
  });
  const groups = _uniq(_map(resources, "group"));

  return (
    <Container className={styles.page} gap="lg" type={CONTAINER_TYPE.STACK}>
      <Container className={styles.headingRow} gap="md" type={CONTAINER_TYPE.FLEX} align="end" justify="between" wrap>
        <Container className={styles.heading} gap="xs" type={CONTAINER_TYPE.STACK}>
          <Text as={TEXT_AS.H1} size={TEXT_SIZE.LARGE}>{__(content.title)}</Text>
          <Text tone={TEXT_TONE.MUTE}>{__(content.description)}</Text>
        </Container>
        <Text className={styles.count} size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>
          {__("{{count}} entries", { count: resources.length })}
        </Text>
      </Container>
      {_map(groups, (group) => (
        <Container className={styles.group} gap="none" key={group} type={CONTAINER_TYPE.STACK}>
          <Text as={TEXT_AS.H2} className={styles.groupTitle} size={TEXT_SIZE.MEDIUM}>{__(group)}</Text>
          <Container className={styles.list} gap="none" type={CONTAINER_TYPE.STACK}>
            {_map(_filter(resources, { group }), (resource) => (
              <Container className={activeResourceName === resource.name ? `${styles.row} ${styles.activeRow}` : styles.row} gap="sm" key={`${resource.path}-${resource.name}`} type={CONTAINER_TYPE.STACK}>
                <Container className={styles.rowHeading} type={CONTAINER_TYPE.FLEX} align="start" justify="between" gap="md">
                  <Container className={styles.rowTitle} gap="xs" type={CONTAINER_TYPE.STACK}>
                    <Text as={TEXT_AS.H3} size={TEXT_SIZE.MEDIUM}>{__(resource.name)}</Text>
                    <Text className={styles.path} size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>@groovehub/frontend-libs/{resource.path}</Text>
                  </Container>
                </Container>
                <Text tone={TEXT_TONE.MUTE}>{__(resource.description)}</Text>
                <Container className={styles.contract} gap="md" type={CONTAINER_TYPE.GRID} columns={2}>
                  <Container className={styles.contractColumn} gap="xs" type={CONTAINER_TYPE.STACK}>
                    <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Input")}</Text>
                    <Text>{__(resource.input)}</Text>
                  </Container>
                  <Container className={styles.contractColumn} gap="xs" type={CONTAINER_TYPE.STACK}>
                    <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("Output")}</Text>
                    <Text>{__(resource.output)}</Text>
                  </Container>
                </Container>
                {resource.example !== undefined && <Code className={styles.example}>{resource.example}</Code>}
                <Separator decorative />
              </Container>
            ))}
          </Container>
        </Container>
      ))}
      {resources.length === 0 && <Text tone={TEXT_TONE.MUTE}>{__("No entries match your search.")}</Text>}
    </Container>
  );
};
