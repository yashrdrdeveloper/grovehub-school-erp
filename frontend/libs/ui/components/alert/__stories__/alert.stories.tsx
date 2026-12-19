import map from "lodash/map";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Alert } from "../Alert";
import { ALERT_VARIANT } from "../constants/alert.variant";
import { ALERT_STORY_CASES } from "./constants/alert.stories.cases";

const meta = {
  title: "Foundation/Components/Alert",
  component: Alert,
  tags: ["autodocs"],
} satisfies Meta<typeof Alert>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: { title: "Changes saved", description: "Your settings are up to date." } };
export const Destructive: Story = { args: { title: "Unable to save", description: "Check the highlighted fields and try again.", variant: ALERT_VARIANT.DESTRUCTIVE } };

export const ResponsiveCases: Story = {
  args: { title: "Responsive alerts", description: "Alert layouts across breakpoints." },
  render: () => <div className="grid w-full gap-4">{map(ALERT_STORY_CASES, (storyCase) => <Alert description={storyCase.description} key={storyCase.id} title={storyCase.title} variant={storyCase.variant} />)}</div>,
};
