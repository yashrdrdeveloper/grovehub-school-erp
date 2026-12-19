import type React from "react";
import { Code } from "@groovehub/frontend-libs/components/code";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { Separator } from "@groovehub/frontend-libs/components/separator";
import { Text, TEXT_AS, TEXT_SIZE, TEXT_TONE } from "@groovehub/frontend-libs/components/text";
import styles from "./InitializationPage.module.css";

const PROVIDER_EXAMPLE = `import { LibraryProvider } from "@groovehub/frontend-libs/providers";
import "@groovehub/frontend-libs/styles.css";

createRoot(root).render(
  <LibraryProvider
    loader={<AppLoader />}
    localization={{ locale: "en-US", timeZone: "UTC" }}
    theme={{ defaultTheme: "system" }}
  >
    <App />
  </LibraryProvider>,
);`;

const USAGE_EXAMPLE = `const label = __("Welcome, {{name}}", { name: "Ari" });
const amount = getFormattedCurrency(1250, { currency: "USD" });
const date = getFormattedDate(Date.now(), { dateStyle: "medium" });`;

export const InitializationPage: React.FC = () => (
  <Container className={styles.page} gap="xl" type={CONTAINER_TYPE.STACK}>
    <Container className={styles.heading} gap="xs" type={CONTAINER_TYPE.STACK}>
      <Text as={TEXT_AS.H1} size={TEXT_SIZE.LARGE}>{__("Initialize the library")}</Text>
      <Text tone={TEXT_TONE.MUTE}>{__("Mount LibraryProvider once at your application root before using GrooveHub components.")}</Text>
    </Container>

    <Container className={styles.section} gap="sm" type={CONTAINER_TYPE.STACK}>
      <Text as={TEXT_AS.H2} size={TEXT_SIZE.MEDIUM}>{__("1. Import the library styles")}</Text>
      <Text tone={TEXT_TONE.MUTE}>{__("Load the library stylesheet once in your app entry point.")}</Text>
      <CodeBlock code={`import "@groovehub/frontend-libs/styles.css";`} />
    </Container>

    <Container className={styles.section} gap="sm" type={CONTAINER_TYPE.STACK}>
      <Text as={TEXT_AS.H2} size={TEXT_SIZE.MEDIUM}>{__("2. Mount LibraryProvider")}</Text>
      <Text tone={TEXT_TONE.MUTE}>{__("It initializes theme and localization, then installs global translation and formatting functions. The optional loader is shown until setup is ready.")}</Text>
      <CodeBlock code={PROVIDER_EXAMPLE} />
    </Container>

    <Container className={styles.section} gap="sm" type={CONTAINER_TYPE.STACK}>
      <Text as={TEXT_AS.H2} size={TEXT_SIZE.MEDIUM}>{__("3. Use localization globals")}</Text>
      <Text tone={TEXT_TONE.MUTE}>{__("These functions are available after LibraryProvider initializes.")}</Text>
      <CodeBlock code={USAGE_EXAMPLE} />
      <Text className={styles.api} size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>
        {__("Global API: __, getFormattedNumber, getFormattedCurrency, getFormattedDate, getFormattedTime, getFormattedDateAndTime, getFormattedRelativeTime.")}
      </Text>
    </Container>

    <Separator decorative />
    <Text size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>{__("The provider is required for library components that use theme or localization context.")}</Text>
  </Container>
);

interface CodeBlockProps {
  code: string;
}

const CodeBlock = (props: CodeBlockProps): React.JSX.Element => (
  <Code className={styles.code}>{props.code}</Code>
);
