import type { Meta, StoryObj } from "@storybook/react-vite";
import { Container, CONTAINER_TYPE } from "../../container";
import { Spinner } from "../Spinner";
import { SPINNER_SIZE } from "../constants/spinner.size";

const meta = {
  title: "Foundation/Components/Spinner",
  component: Spinner,
  tags: ["autodocs"],
} satisfies Meta<typeof Spinner>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: { label: "Loading" } };

export const Sizes: Story = {
  render: () => (
    <Container align="start" gap="md" type={CONTAINER_TYPE.STACK}>
      <Spinner label="Small loading state" size={SPINNER_SIZE.SM} />
      <Spinner label="Medium loading state" size={SPINNER_SIZE.MD} />
      <Spinner label="Large loading state" size={SPINNER_SIZE.LG} />
    </Container>
  ),
};
