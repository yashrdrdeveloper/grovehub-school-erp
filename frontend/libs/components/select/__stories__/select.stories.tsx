import type { Meta, StoryObj } from "@storybook/react-vite";
import _filter from "lodash/filter";
import _includes from "lodash/includes";
import _toLower from "lodash/toLower";
import { SELECT_RENDER_TYPE, SELECT_TYPE, Select } from "../index";
import type { SelectAsyncSearch } from "../types/select.props";

interface DirectoryUser {
  id: string;
  name: string;
  department: string;
}

const directoryUsers: readonly DirectoryUser[] = [
  { id: "user-1", name: "Ananya Sharma", department: "Academic" },
  { id: "user-2", name: "Rahul Mehta", department: "Academic" },
  { id: "user-3", name: "Neha Kapoor", department: "Administration" },
];

const loadDirectoryUsers: SelectAsyncSearch<DirectoryUser> = async (
  request,
) => {
  const searchText = _toLower(request.searchText);
  const items = _filter(directoryUsers, (user) =>
    _includes(_toLower(user.name), searchText),
  );

  return {
    items,
    pageInfo: {
      rows: items.length,
      pageNumber: request.pageInfo.pageNumber,
      rowSize: request.pageInfo.rowSize,
      hasPrevious: false,
      hasNext: false,
    },
  };
};

const meta = {
  title: "Foundation/Components/Select",
  component: Select,
  tags: ["autodocs"],
} satisfies Meta<typeof Select>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Single: Story = {
  render: () => (
    <Select
      label="Role"
      onValueChange={() => undefined}
      options={[
        { value: "principal", label: "Principal", group: "Leadership" },
        { value: "teacher", label: "Teacher", group: "Staff" },
        { value: "accountant", label: "Accountant", group: "Staff" },
      ]}
      type={SELECT_TYPE.SINGLE_SELECT}
      value="teacher"
    />
  ),
};

export const Multi: Story = {
  render: () => (
    <Select
      label="Departments"
      onValueChange={() => undefined}
      options={[
        { value: "academic", label: "Academic" },
        { value: "administration", label: "Administration" },
        { value: "finance", label: "Finance" },
      ]}
      type={SELECT_TYPE.MULTI_SELECT}
      value={["academic"]}
    />
  ),
};

export const AsyncSearch: Story = {
  render: () => (
    <Select
      fieldOptionMapper={{
        group: (user) => user.department,
        label: (user) => user.name,
        value: (user) => user.id,
      }}
      label="Find a user"
      loadOptions={loadDirectoryUsers}
      onValueChange={() => undefined}
      renderType={SELECT_RENDER_TYPE.ASYNC}
      type={SELECT_TYPE.SINGLE_SELECT}
    />
  ),
};
