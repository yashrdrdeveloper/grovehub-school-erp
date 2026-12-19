import type { Meta, StoryObj } from "@storybook/react-vite";
import { TEXT_AS } from "../constants/text.as";
import { TEXT_TONE } from "../constants/text.tone";
import { Text } from "../Text";

const meta = {
  title: "Foundation/Components/Text",
  component: Text,
  tags: ["autodocs"],
} satisfies Meta<typeof Text>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    children: "Supporting content for a control or section.",
    tone: TEXT_TONE.SECONDARY,
  } };

export const HeadingLevels: Story = {
  args: {},
  render: () => (
    <>
      <Text as={TEXT_AS.H1}>Heading level one</Text>
      <Text as={TEXT_AS.H2}>Heading level two</Text>
      <Text as={TEXT_AS.H3}>Heading level three</Text>
      <Text as={TEXT_AS.H4}>Heading level four</Text>
      <Text as={TEXT_AS.H5}>Heading level five</Text>
      <Text as={TEXT_AS.H6}>Heading level six</Text>
    </>
  ),
};

export const FormLabel: Story = {
  args: {
    as: TEXT_AS.LABEL,
    children: __("Email address"),
    htmlFor: "email-address",
  },
};
