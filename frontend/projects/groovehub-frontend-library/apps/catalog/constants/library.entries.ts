import type { LibraryEntry } from "./types/library.entry";

export const LIBRARY_GROUP = {
  INPUTS: "Inputs",
  PRIMITIVES: "Primitives",
  STRUCTURE: "Structure",
  WORKFLOW: "Workflow",
  HOOKS: "Hooks",
} as const;

export const LIBRARY_GROUP_ORDER = [
  LIBRARY_GROUP.INPUTS,
  LIBRARY_GROUP.PRIMITIVES,
  LIBRARY_GROUP.STRUCTURE,
  LIBRARY_GROUP.WORKFLOW,
  LIBRARY_GROUP.HOOKS,
] as const;

export const LIBRARY_FAMILY_PATH: Record<string, string> = {
  Input: "input",
  Select: "select",
  Button: "button",
  Avatar: "avatar",
  Text: "text",
  Alert: "alert",
  Card: "card",
  Dropdown: "dropdown",
  Dialog: "dialog",
  Breadcrumb: "breadcrumb",
  Checkbox: "checkbox",
  Code: "code",
  CopyButton: "copyButton",
  CountryPicker: "countryPicker",
  Form: "form",
  Icon: "icon",
  Link: "link",
  Page: "page",
  Separator: "separator",
  Sidebar: "sidebar",
  Skeleton: "skeleton",
  Spinner: "spinner",
  Theme: "theme",
  Tooltip: "tooltip",
  Container: "container",
  FormField: "form",
  Localization: "providers/localizationProvider",
  LibraryProvider: "providers/libraryProvider",
  Breakpoint: "hooks/useBreakpoint",
};

const BASE_LIBRARY_ENTRIES: readonly LibraryEntry[] = [
  { id: "input", name: "Text Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Text input control for short freeform values.", props: [
    { name: "type", type: "InputType", acceptedValues: ["TEXT", "EMAIL", "NUMBER", "CURRENCY", "SEARCH", "URL", "SECRET", "PHONE_NUMBER", "DATE", "DATE_RANGE", "TIME", "DATE_TIME"], defaultValue: "TEXT", description: "Sets the input behavior." },
    { name: "value", type: "string", defaultValue: "—", description: "Current controlled value." },
    { name: "onValueChange", type: "(value) => void", defaultValue: "—", description: "Receives value changes." },
    { name: "prefix / suffix", type: "ReactNode", defaultValue: "—", description: "Adds content inside the field." },
  ], code: `<Input aria-label="Name" placeholder="Enter a name" type={INPUT_TYPE.TEXT} />` },
  { id: "emailInput", name: "Email Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Email address input with browser validation semantics.", props: [
    { name: "type", type: "InputType", acceptedValues: ["EMAIL"], defaultValue: "EMAIL", description: "Uses email input behavior." },
    { name: "value", type: "string", defaultValue: "—", description: "Current controlled value." },
    { name: "onValueChange", type: "(value) => void", defaultValue: "—", description: "Receives value changes." },
  ], code: `<Input aria-label="Work email" placeholder="name@school.edu" type={INPUT_TYPE.EMAIL} />` },
  { id: "numberInput", name: "Number Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Numeric input for number values.", props: [
    { name: "type", type: "InputType", acceptedValues: ["NUMBER"], defaultValue: "NUMBER", description: "Uses numeric input behavior." },
    { name: "value", type: "number", defaultValue: "—", description: "Numeric value, formatted for display." },
    { name: "formatOptions", type: "Intl.NumberFormatOptions", defaultValue: "—", description: "Controls displayed number formatting." },
    { name: "onValueChange", type: "(value: number | undefined) => void", defaultValue: "—", description: "Receives the numeric value." },
  ], code: `<Input aria-label="Student count" min={0} placeholder="0" type={INPUT_TYPE.NUMBER} />` },
  { id: "currencyInput", name: "Currency Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Currency input formatted with the active locale.", props: [
    { name: "currency", type: "string", defaultValue: "USD", description: "ISO 4217 currency code used for display." },
    { name: "value", type: "number", defaultValue: "—", description: "Numeric amount, formatted as currency for display." },
    { name: "formatOptions", type: "Intl.NumberFormatOptions", defaultValue: "—", description: "Controls displayed currency formatting." },
    { name: "onValueChange", type: "(value: number | undefined) => void", defaultValue: "—", description: "Receives the numeric amount without a currency symbol." },
  ], code: `<Input aria-label="Tuition amount" currency="USD" defaultValue={1250} type={INPUT_TYPE.CURRENCY} />` },
  { id: "searchInput", name: "Search Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Search field with a clearable query value.", props: [
    { name: "type", type: "InputType", acceptedValues: ["SEARCH"], defaultValue: "SEARCH", description: "Uses search input behavior." },
    { name: "value", type: "string", defaultValue: "—", description: "Current query." },
    { name: "onValueChange", type: "(value) => void", defaultValue: "—", description: "Receives query changes." },
  ], code: `<Input aria-label="Search students" placeholder="Search students" type={INPUT_TYPE.SEARCH} />` },
  { id: "urlInput", name: "URL Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "URL field with browser validation semantics.", props: [
    { name: "type", type: "InputType", acceptedValues: ["URL"], defaultValue: "URL", description: "Uses URL input behavior." },
    { name: "value", type: "string", defaultValue: "—", description: "Current controlled value." },
    { name: "onValueChange", type: "(value) => void", defaultValue: "—", description: "Receives value changes." },
  ], code: `<Input aria-label="School website" placeholder="https://school.edu" type={INPUT_TYPE.URL} />` },
  { id: "phoneNumberInput", name: "Phone Number Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Country-aware phone number entry with a structured value.", props: [
    { name: "value", type: "{ countryCode, value }", defaultValue: "—", description: "Country calling code and phone digits." },
    { name: "countryOptions", type: "PhoneCountryOption[]", defaultValue: "—", description: "Available country calling codes." },
    { name: "onValueChange", type: "(value) => void", defaultValue: "—", description: "Receives structured phone changes." },
  ], code: `<PhoneNumberPlayground />` },
  { id: "dateInput", name: "Date Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Date selection with responsive calendar presentation.", props: [
    { name: "value", type: "UTC timestamp (ms)", defaultValue: "—", description: "Selected date as milliseconds since the Unix epoch, at UTC midnight." },
    { name: "minDate / maxDate", type: "UTC timestamp (ms)", defaultValue: "—", description: "Optional selectable date boundaries." },
    { name: "onValueChange", type: "(timestamp) => void", defaultValue: "—", description: "Receives the selected date timestamp." },
  ], code: `<Input
  defaultValue={Date.UTC(2026, 11, 26)}
  type={INPUT_TYPE.DATE}
/>` },
  { id: "dateRangeInput", name: "Date Range Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Date range selection with optional quick presets.", props: [
    { name: "value", type: "{ startDate, endDate, presetId }", acceptedValues: ["presetId: CUSTOM", "TODAY", "YESTERDAY", "LAST_7_DAYS", "LAST_30_DAYS", "THIS_WEEK", "THIS_MONTH", "LAST_MONTH", "QUARTER_TO_DATE", "YEAR_TO_DATE", "LAST_YEAR"], defaultValue: "—", description: "Range boundaries are UTC timestamps in milliseconds; presetId is a preset enum value." },
    { name: "presets", type: "DateRangePreset[]", defaultValue: "Built-in presets", description: "Optional quick ranges with enum preset IDs." },
    { name: "onValueChange", type: "(range) => void", defaultValue: "—", description: "Receives the selected range." },
  ], code: `<Input
  defaultValue={{ startDate: Date.UTC(2026, 11, 19), endDate: Date.UTC(2026, 11, 26), presetId: "CUSTOM" }}
  type={INPUT_TYPE.DATE_RANGE}
/>` },
  { id: "timeInput", name: "Time Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Time selection with a responsive time picker.", props: [
    { name: "value", type: "HH:mm", defaultValue: "—", description: "Selected time in 24-hour format." },
    { name: "isDebounced", type: "boolean", defaultValue: "false", description: "Debounces value change callbacks." },
    { name: "onValueChange", type: "(value) => void", defaultValue: "—", description: "Receives time changes." },
  ], code: `<Input
  defaultValue="09:30"
  type={INPUT_TYPE.TIME}
/>` },
  { id: "dateTimeInput", name: "Date and Time Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Date and time selection in one control.", props: [
    { name: "type", type: "InputType", acceptedValues: ["DATE_TIME"], defaultValue: "DATE_TIME", description: "Uses date and time input behavior." },
    { name: "value", type: "UTC timestamp (ms)", defaultValue: "—", description: "Selected instant as milliseconds since the Unix epoch." },
    { name: "onValueChange", type: "(timestamp) => void", defaultValue: "—", description: "Receives the selected UTC timestamp." },
  ], code: `<Input defaultValue={Date.UTC(2026, 11, 26, 9, 30)} type={INPUT_TYPE.DATE_TIME} />` },
  { id: "secretInput", name: "Secret Input", family: "Input", group: LIBRARY_GROUP.INPUTS, description: "Private text entry with a show and hide control.", props: [
    { name: "value", type: "string", defaultValue: "—", description: "Secret text value." },
    { name: "clearable", type: "boolean", defaultValue: "false", description: "Shows a clear action when populated." },
    { name: "copyEnabled", type: "boolean", defaultValue: "false", description: "Shows a copy action." },
  ], code: `<Input
  defaultValue="groovehub-secret"
  type={INPUT_TYPE.SECRET}
/>` },
  { id: "singleSelect", name: "Single Select", family: "Select", group: LIBRARY_GROUP.INPUTS, description: "Choose one item from a searchable, grouped option list.", props: [
    { name: "options", type: "SelectOption[]", defaultValue: "—", description: "Options to choose from." },
    { name: "value", type: "TValue", defaultValue: "—", description: "Selected option value." },
    { name: "showSearch", type: "boolean", defaultValue: "true", description: "Enables local option search." },
  ], code: `<SingleSelectPlayground />` },
  { id: "multiSelect", name: "Multi Select", family: "Select", group: LIBRARY_GROUP.INPUTS, description: "Choose multiple items and review the selected values.", props: [
    { name: "options", type: "SelectOption[]", defaultValue: "—", description: "Options to choose from." },
    { name: "value", type: "TValue[]", defaultValue: "[]", description: "Selected option values." },
    { name: "itemRenderer", type: "Component", defaultValue: "Option label", description: "Custom option presentation." },
  ], code: `<MultiSelectPlayground />` },
  { id: "asyncSelect", name: "Async Select", family: "Select", group: LIBRARY_GROUP.INPUTS, description: "Search local or remote data with debounced queries and pagination.", props: [
    { name: "loadOptions", type: "SelectAsyncSearch", defaultValue: "—", description: "Loads options for a search query and page." },
    { name: "pageSize", type: "number", defaultValue: "20", description: "Number of results requested per page." },
    { name: "debounceMs", type: "number", defaultValue: "250", description: "Wait time before searching." },
  ], code: `<AsyncSelectPlayground />` },
  { id: "button", name: "Button", family: "Button", group: LIBRARY_GROUP.PRIMITIVES, description: "Actions with responsive control sizes, variants and loading state.", props: [
    { name: "variant", type: "ButtonVariant", acceptedValues: ["primary", "outline", "secondary", "ghost", "destructive"], defaultValue: "PRIMARY", description: "Visual action style." },
    { name: "size", type: "ControlSize", acceptedValues: ["sm", "md", "lg", "xl"], defaultValue: "MD", description: "Responsive button size." },
    { name: "loading", type: "boolean", defaultValue: "false", description: "Shows an in-place progress indicator." },
    { name: "prefix / suffix", type: "ReactNode", defaultValue: "—", description: "Adds icons or content around the label." },
  ], code: `<ButtonPlayground />` },
  { id: "avatar", name: "Avatar", family: "Avatar", group: LIBRARY_GROUP.PRIMITIVES, description: "Initials, image fallback and deterministic color gradients.", props: [
    { name: "firstName / lastName", type: "string", defaultValue: "—", description: "Names used to create initials." },
    { name: "src", type: "string", defaultValue: "—", description: "Optional avatar image URL." },
    { name: "size", type: "AvatarSize", acceptedValues: ["sm", "md", "lg"], defaultValue: "MD", description: "Responsive avatar size." },
  ], code: `<Avatar
  firstName="Jordan"
  lastName="Davis"
  size={AVATAR_SIZE.LARGE}
/>` },
  { id: "text", name: "Text", family: "Text", group: LIBRARY_GROUP.PRIMITIVES, description: "Semantic text and heading levels with device-aware typography.", props: [
    { name: "as", type: "TextAs", acceptedValues: ["p", "span", "label", "h1", "h2", "h3", "h4", "h5", "h6"], defaultValue: "P", description: "Semantic element and heading level." },
    { name: "size", type: "TextSize", acceptedValues: ["sm", "md", "lg"], defaultValue: "MD", description: "Device-aware text size." },
    { name: "tone", type: "TextTone", acceptedValues: ["primary", "secondary", "muted"], defaultValue: "PRIMARY", description: "Text color role." },
  ], code: `<Text as={TEXT_AS.H2} size={TEXT_SIZE.LARGE}>
  Component title
</Text>` },
  { id: "alert", name: "Alert", family: "Alert", group: LIBRARY_GROUP.WORKFLOW, description: "Accessible status and destructive feedback surfaces.", props: [
    { name: "title", type: "ReactNode", defaultValue: "—", description: "Short status heading." },
    { name: "description", type: "ReactNode", defaultValue: "—", description: "Supporting message." },
    { name: "variant", type: "AlertVariant", acceptedValues: ["default", "destructive"], defaultValue: "DEFAULT", description: "Status or destructive tone." },
  ], code: `<Alert
  description="Your changes are ready."
  title="Saved"
/>` },
  { id: "card", name: "Card", family: "Card", group: LIBRARY_GROUP.STRUCTURE, description: "Custom and structured content surfaces for responsive layouts.", props: [
    { name: "type", type: "CardType", acceptedValues: ["custom", "structured"], defaultValue: "CUSTOM", description: "Custom children or structured layout." },
    { name: "title / description", type: "ReactNode", defaultValue: "—", description: "Structured card heading content." },
    { name: "density", type: "CardDensity", acceptedValues: ["compact", "comfortable"], defaultValue: "COMFORTABLE", description: "Controls internal spacing." },
  ], code: `<Card
  content="Your content goes here."
  title="Overview"
  type={CARD_TYPE.STRUCTURED}
/>` },
  { id: "dropdown", name: "Dropdown", family: "Dropdown", group: LIBRARY_GROUP.WORKFLOW, description: "Anchored desktop menus and touch-friendly mobile action sheets.", props: [
    { name: "actions", type: "DropdownAction[]", defaultValue: "—", description: "Actions shown in the menu or sheet." },
    { name: "trigger", type: "ReactElement", defaultValue: "—", description: "Element that opens the dropdown." },
    { name: "open / onOpenChange", type: "boolean / handler", defaultValue: "Uncontrolled", description: "Optional controlled visibility state." },
  ], code: `<DropdownPlayground />` },
  { id: "dialog", name: "Dialog", family: "Dialog", group: LIBRARY_GROUP.WORKFLOW, description: "Responsive confirmation and content surfaces with keyboard support.", props: [
    { name: "title", type: "string", defaultValue: "—", description: "Accessible dialog title." },
    { name: "open / onOpenChange", type: "boolean / handler", defaultValue: "Uncontrolled", description: "Optional controlled visibility state." },
    { name: "type / side", type: "DialogType / DialogSide", acceptedValues: ["type: modal", "type: drawer", "side: bottom", "side: left", "side: right"], defaultValue: "MODAL / CENTER", description: "Chooses modal or drawer placement." },
  ], code: `<DialogPlayground />` },
  { id: "useBreakpoint", name: "useBreakpoint", family: "Breakpoint", group: LIBRARY_GROUP.HOOKS, description: "Reports mobile, tablet, desktop or large desktop breakpoints.", props: [
    { name: "return", type: "BreakpointType", acceptedValues: ["mobile", "tablet", "desktop", "large"], defaultValue: "—", description: "Current responsive breakpoint." },
  ], code: `<BreakpointReadout />` },
];

export const EXTRA_COMPONENT_ENTRIES: readonly LibraryEntry[] = [
  { id: "container", name: "Container", family: "Container", group: LIBRARY_GROUP.STRUCTURE, description: "Responsive stack, flex, grid, and section layout primitive.", props: [{ name: "type", type: "ContainerType", defaultValue: "STACK", description: "Chooses the layout behavior." }, { name: "gap", type: "ContainerGap", defaultValue: "—", description: "Controls spacing between children." }], code: `<Container className="w-full max-w-md" gap="sm" type={CONTAINER_TYPE.STACK}><Text as={TEXT_AS.H2}>Student profile</Text><Text tone={TEXT_TONE.MUTE}>Responsive content region.</Text></Container>` },
  { id: "formField", name: "FormField", family: "FormField", group: LIBRARY_GROUP.STRUCTURE, description: "Label, hint, required state, and error composition for one control.", props: [{ name: "label", type: "string", defaultValue: "—", description: "Accessible label associated with the child control." }, { name: "description / error", type: "string", defaultValue: "—", description: "Optional supporting or validation message." }], code: `<FormField label="Work email" description="Use your school address."><Input type={INPUT_TYPE.EMAIL} placeholder="name@school.edu" /></FormField>` },
  { id: "breadcrumb", name: "Breadcrumb", family: "Breadcrumb", group: LIBRARY_GROUP.STRUCTURE, description: "Semantic navigation breadcrumb links.", props: [{ name: "items", type: "BreadcrumbItem[]", defaultValue: "—", description: "Ordered labels, destinations, and current item." }], code: `<BreadcrumbPlayground />` },
  { id: "checkbox", name: "Checkbox", family: "Checkbox", group: LIBRARY_GROUP.PRIMITIVES, description: "Accessible checked and unchecked control.", props: [{ name: "checked", type: "boolean", defaultValue: "false", description: "Whether the checkbox is selected." }, { name: "onCheckedChange", type: "handler", defaultValue: "—", description: "Receives checked state changes." }], code: `<Checkbox aria-label="Include archived students" />` },
  { id: "code", name: "Code", family: "Code", group: LIBRARY_GROUP.PRIMITIVES, description: "Formatted code display.", props: [{ name: "children", type: "ReactNode", defaultValue: "—", description: "Code content to display." }], code: `<Code>npm install @groovehub/frontend-libs</Code>` },
  { id: "copyButton", name: "CopyButton", family: "CopyButton", group: LIBRARY_GROUP.PRIMITIVES, description: "Copies supplied text with accessible feedback.", props: [{ name: "value", type: "string", defaultValue: "—", description: "Text copied to the clipboard." }], code: `<CopyButton value="student@example.edu" />` },
  { id: "countryPicker", name: "CountryPicker", family: "CountryPicker", group: LIBRARY_GROUP.PRIMITIVES, description: "Searchable country selection.", props: [{ name: "options", type: "CountryPickerOption[]", defaultValue: "—", description: "Country values and labels." }, { name: "value / onValueChange", type: "string / handler", defaultValue: "—", description: "Selected country and change handler." }], code: `<CountryPickerPlayground />` },
  { id: "form", name: "Form", family: "Form", group: LIBRARY_GROUP.STRUCTURE, description: "Semantic form wrapper and accessible field composition.", props: [{ name: "children", type: "ReactNode", defaultValue: "—", description: "Form controls and actions." }, { name: "onSubmit", type: "form handler", defaultValue: "—", description: "Handles submitted form data." }], code: `<Form className="w-full max-w-md"><FormField label="Work email" description="Use your school address."><Input type={INPUT_TYPE.EMAIL} placeholder="name@school.edu" /></FormField><Button type="button">Save</Button></Form>` },
  { id: "icon", name: "Icon", family: "Icon", group: LIBRARY_GROUP.PRIMITIVES, description: "Consistent Lucide icon sizing and presentation.", props: [{ name: "icon", type: "LucideIcon", defaultValue: "—", description: "Icon component to render." }, { name: "size", type: "IconSize", defaultValue: "MEDIUM", description: "Rendered icon size." }], code: `<Icon icon={House} label="Home" />` },
  { id: "link", name: "Link", family: "Link", group: LIBRARY_GROUP.PRIMITIVES, description: "Styled accessible anchor link.", props: [{ name: "href", type: "string", defaultValue: "—", description: "Destination URL." }, { name: "external", type: "boolean", defaultValue: "false", description: "Adds safe external link defaults." }], code: `<Link href="/students">View students</Link>` },
  { id: "page", name: "Page", family: "Page", group: LIBRARY_GROUP.STRUCTURE, description: "Page.Header, Page.Body, and Page.Footer composition.", props: [{ name: "width", type: "ContainerWidth", defaultValue: "lg", description: "Maximum page content width." }], code: `<Page><Page.Header title="Students" description="Manage enrollment." /><Page.Body><Text>Student list</Text></Page.Body><Page.Footer><Text>Updated just now</Text></Page.Footer></Page>` },
  { id: "separator", name: "Separator", family: "Separator", group: LIBRARY_GROUP.PRIMITIVES, description: "Decorative or semantic content divider.", props: [{ name: "orientation", type: "SeparatorOrientation", defaultValue: "horizontal", description: "Divider direction." }], code: `<Container className="w-full max-w-md" gap="sm" type={CONTAINER_TYPE.STACK}><Text>Account</Text><Separator /><Text>Notifications</Text></Container>` },
  { id: "sidebar", name: "Sidebar", family: "Sidebar", group: LIBRARY_GROUP.STRUCTURE, description: "Responsive, collapsible navigation sidebar.", props: [{ name: "items", type: "SidebarItem[]", defaultValue: "—", description: "Navigation links with Lucide icons." }, { name: "collapsed / onToggle", type: "boolean / handler", defaultValue: "Device default", description: "Collapse state and optional toggle handler." }], code: `<SidebarPlayground />` },
  { id: "skeleton", name: "Skeleton", family: "Skeleton", group: LIBRARY_GROUP.PRIMITIVES, description: "Loading placeholder for content layouts.", props: [{ name: "className", type: "string", defaultValue: "—", description: "Sets placeholder dimensions and shape." }], code: `<Container className="w-full max-w-md" gap="sm" type={CONTAINER_TYPE.STACK}><Skeleton className="h-5 w-2/3" /><Skeleton className="h-4 w-full" /><Skeleton className="h-4 w-5/6" /></Container>` },
  { id: "spinner", name: "Spinner", family: "Spinner", group: LIBRARY_GROUP.PRIMITIVES, description: "Accessible progress indicator.", props: [{ name: "label", type: "string", defaultValue: "Loading", description: "Accessible status label." }], code: `<Spinner label="Loading students" />` },
  { id: "theme", name: "Theme", family: "Theme", group: LIBRARY_GROUP.STRUCTURE, description: "Theme provider and theme toggle.", props: [{ name: "children", type: "ReactNode", defaultValue: "—", description: "Application content inside the provider." }], code: `<Theme><Container className="w-full max-w-sm" gap="sm" type={CONTAINER_TYPE.STACK}><Text>Theme preference</Text><Theme.Toggle /></Container></Theme>` },
  { id: "localization", name: "Localization", family: "Localization", group: LIBRARY_GROUP.STRUCTURE, description: "Locale and translation provider for library applications.", props: [{ name: "locale", type: "string", defaultValue: "en", description: "Active locale identifier." }, { name: "catalogs", type: "TranslationCatalogs", defaultValue: "—", description: "Messages keyed by locale." }], code: `<LocalizationProvider locale="en"><Text>Localized content</Text></LocalizationProvider>` },
  { id: "libraryProvider", name: "LibraryProvider", family: "LibraryProvider", group: LIBRARY_GROUP.STRUCTURE, description: "Initializes theme, localization, query, and store providers for a consumer app.", props: [{ name: "theme / localization / query / store", type: "provider configuration", defaultValue: "Defaults", description: "Optional setup for library providers." }, { name: "loader", type: "ReactNode", defaultValue: "Built-in spinner", description: "Optional content shown while initialization completes." }], code: `<LibraryProvider><Container className="w-full max-w-sm" gap="sm" type={CONTAINER_TYPE.STACK}><Text>Library providers initialized.</Text><Theme.Toggle /></Container></LibraryProvider>` },
  { id: "tooltip", name: "Tooltip", family: "Tooltip", group: LIBRARY_GROUP.WORKFLOW, description: "Accessible contextual help for a control.", props: [{ name: "content", type: "ReactNode", defaultValue: "—", description: "Tooltip message." }, { name: "children", type: "ReactElement", defaultValue: "—", description: "Trigger element." }], code: `<Tooltip content="Opens the student profile"><Button variant={BUTTON_VARIANT.OUTLINE}>Student details</Button></Tooltip>` },
];

export const LIBRARY_ENTRIES: readonly LibraryEntry[] = [
  ...BASE_LIBRARY_ENTRIES,
  ...EXTRA_COMPONENT_ENTRIES,
];

export const PLAYGROUND_OPTIONS = [
  { value: "principal", label: "Principal" },
  { value: "teacher", label: "Teacher" },
  { value: "staff", label: "Admin staff" },
] as const;

export const PLAYGROUND_ACTIONS = [
  { id: "edit", label: "Edit profile", onSelect: () => undefined },
  { id: "reset", label: "Reset password", onSelect: () => undefined },
] as const;

export const PLAYGROUND_PHONE_COUNTRIES = [
  { countryCode: "+1", label: "United States" },
  { countryCode: "+44", label: "United Kingdom" },
] as const;
