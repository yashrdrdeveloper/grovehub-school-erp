import map from "lodash/map";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Avatar } from "../Avatar";
import { AVATAR_SIZE } from "../constants/avatar.size";
import { AVATAR_STORY_CASES } from "./constants/avatar.stories.cases";

const meta = {
  title: "Foundation/Components/Avatar",
  component: Avatar,
  tags: ["autodocs"],
} satisfies Meta<typeof Avatar>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { firstName: "Jasmine", lastName: "Dawson" },
};

export const Sizes: Story = {
  args: { firstName: "Jasmine", lastName: "Dawson" },
  render: (args) => (
    <div className="flex items-center gap-4">
      <Avatar {...args} size={AVATAR_SIZE.SMALL} />
      <Avatar {...args} size={AVATAR_SIZE.MEDIUM} />
      <Avatar {...args} size={AVATAR_SIZE.LARGE} />
    </div>
  ),
};

export const IdentityGradients: Story = {
  args: { firstName: "Jasmine", lastName: "Dawson" },
  render: () => (
    <div className="flex items-center gap-4">
      {map(AVATAR_STORY_CASES, (storyCase) => (
        <Avatar firstName={storyCase.firstName} key={storyCase.id} lastName={storyCase.lastName} />
      ))}
    </div>
  ),
};
