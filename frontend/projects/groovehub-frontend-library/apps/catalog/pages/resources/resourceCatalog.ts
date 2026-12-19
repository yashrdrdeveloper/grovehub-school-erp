export type ResourceCatalogPage = "components" | "hooks" | "helpers";
export type LibraryResourceGroup = "Input" | "Select" | "Button" | "Avatar" | "Text" | "Forms" | "Structure" | "Workflow" | "Foundation" | "Packages" | "Navigation" | "Appearance" | "Hooks" | "HTTP" | "Formatting";

export interface LibraryResource {
  name: string;
  path: string;
  group: LibraryResourceGroup;
  description: string;
  input: string;
  output: string;
  example?: string;
}

export const LIBRARY_RESOURCES: Record<ResourceCatalogPage, readonly LibraryResource[]> = {
  components: [
    { name: "Input", path: "components/input", group: "Input", description: "Text, email, number, currency, search, URL, secret, phone, date, date range, time, and date-time controls.", input: "Input props, including type, value, and value-change handler.", output: "An interactive field and selected value.", example: 'import { Input, INPUT_TYPE } from "@groovehub/frontend-libs/components/input";\n\n<Input type={INPUT_TYPE.TEXT} placeholder="Enter a name" />' },
    { name: "Text Input", path: "components/input", group: "Input", description: "Text input control for short freeform values.", input: "String value and standard Input props.", output: "Text value." },
    { name: "Email Input", path: "components/input", group: "Input", description: "Email address input with browser validation semantics.", input: "String email value.", output: "Email value." },
    { name: "Number Input", path: "components/input", group: "Input", description: "Locale formatted numeric input.", input: "Numeric value and optional number format options.", output: "Numeric value without display separators." },
    { name: "Currency Input", path: "components/input", group: "Input", description: "Currency input formatted with the active locale.", input: "Numeric value, ISO 4217 currency code, and optional format options.", output: "Numeric amount without a currency symbol." },
    { name: "Search Input", path: "components/input", group: "Input", description: "Search field with a clearable query value.", input: "String query.", output: "Updated query value." },
    { name: "URL Input", path: "components/input", group: "Input", description: "URL field with browser validation semantics.", input: "String URL value.", output: "URL value." },
    { name: "Phone Number Input", path: "components/input", group: "Input", description: "Country-aware phone number entry with a structured value.", input: "Country options and { countryCode, value }.", output: "The selected calling code and phone digits." },
    { name: "Date Input", path: "components/input", group: "Input", description: "Date selection with UTC timestamp values.", input: "UTC timestamp in milliseconds and optional date boundaries.", output: "Selected date as a UTC timestamp." },
    { name: "Date Range Input", path: "components/input", group: "Input", description: "Two-calendar date range selection with preset enum values.", input: "{ startDate, endDate, presetId } using UTC timestamps.", output: "The selected range and preset ID." },
    { name: "Time Input", path: "components/input", group: "Input", description: "Responsive time selection.", input: "24-hour HH:mm value.", output: "Selected time in HH:mm format." },
    { name: "Date and Time Input", path: "components/input", group: "Input", description: "Date and time selection in one control.", input: "UTC timestamp in milliseconds.", output: "Selected instant as a UTC timestamp." },
    { name: "Secret Input", path: "components/input", group: "Input", description: "Secret text entry with a visibility control.", input: "String value and standard Input props.", output: "An interactive secret field." },
    { name: "Select", path: "components/select", group: "Select", description: "Searchable single, multi, and asynchronous selection.", input: "Options, selection value, and optional async loader.", output: "Selected option value or values.", example: 'import { Select, SELECT_TYPE } from "@groovehub/frontend-libs/components/select";\n\n<Select label="Role" options={options} type={SELECT_TYPE.SINGLE_SELECT} />' },
    { name: "Single Select", path: "components/select", group: "Select", description: "Choose one item from a searchable option list.", input: "Option list and one selected value.", output: "One selected option." },
    { name: "Multi Select", path: "components/select", group: "Select", description: "Choose multiple options using checkbox rows.", input: "Option list and an array of selected values.", output: "Selected option values." },
    { name: "Async Select", path: "components/select", group: "Select", description: "Search local or remote options with debouncing and infinite loading.", input: "Search query, loader, and optional page size.", output: "Remote option results and selected value." },
    { name: "Button", path: "components/button", group: "Button", description: "Actions with variants, sizes, and loading state.", input: "Label, variant, size, and action handler.", output: "An accessible interactive button." },
    { name: "Avatar", path: "components/avatar", group: "Avatar", description: "Initials, image fallback, and deterministic colors.", input: "Name or image source and size.", output: "A circular avatar." },
    { name: "Text", path: "components/text", group: "Text", description: "Semantic text with responsive typography and tone.", input: "Text content, semantic element, size, and tone.", output: "A semantic text element." },
    { name: "Form", path: "components/form", group: "Forms", description: "Form fields and accessible label, hint, and error composition.", input: "Label, control, supporting text, and error state.", output: "An associated form field." },
    { name: "FormField", path: "components/form", group: "Forms", description: "Labels and supporting messages for an individual input.", input: "Label, child control, hint, and error message.", output: "An accessible field with linked label and messages." },
    { name: "Checkbox", path: "components/checkbox", group: "Forms", description: "Accessible checked, unchecked, and indeterminate control.", input: "Checked state, label, and change handler.", output: "An interactive checkbox." },
    { name: "Card", path: "components/card", group: "Structure", description: "Custom and structured content surfaces.", input: "Card content and optional header, footer, and density.", output: "A composed content surface." },
    { name: "Container", path: "components/container", group: "Structure", description: "Responsive stack, flex, grid, and section layouts.", input: "Children, layout type, alignment, and spacing.", output: "A responsive layout region." },
    { name: "Page", path: "components/page", group: "Structure", description: "Page.Header, Page.Body, and Page.Footer composition.", input: "Page sections and optional title, description, and actions.", output: "A semantic page layout." },
    { name: "Alert", path: "components/alert", group: "Workflow", description: "Accessible status and destructive feedback.", input: "Title, description, and alert variant.", output: "A status message with the correct semantics." },
    { name: "Dialog", path: "components/dialog", group: "Workflow", description: "Accessible modal and drawer surfaces.", input: "Title, trigger, content, and open state.", output: "A keyboard-accessible dialog or drawer." },
    { name: "Dropdown", path: "components/dropdown", group: "Workflow", description: "Anchored menus and mobile action sheets.", input: "Trigger and action items.", output: "An adaptive action menu." },
    { name: "Tooltip", path: "components/tooltip", group: "Workflow", description: "Accessible contextual help.", input: "Trigger and descriptive content.", output: "A keyboard and pointer accessible tooltip." },
    { name: "Breadcrumb", path: "components/breadcrumb", group: "Navigation", description: "Responsive navigation breadcrumbs.", input: "Ordered labels and destinations.", output: "A semantic breadcrumb trail." },
    { name: "Sidebar", path: "components/sidebar", group: "Navigation", description: "Responsive navigation with device-aware behavior.", input: "Navigation items, labels, and collapse state.", output: "A responsive sidebar navigation." },
    { name: "Theme", path: "components/theme", group: "Appearance", description: "Theme provider and theme toggle.", input: "Theme preference and optional storage settings.", output: "Theme context and a theme toggle." },
    { name: "Localization", path: "providers/localizationProvider", group: "Appearance", description: "Localization provider and public translation facade.", input: "Locale, fallback locale, time zone, and catalogs.", output: "Localized messages and formatting." },
    { name: "LibraryProvider", path: "providers", group: "Appearance", description: "Initializes theme, localization, query, and store providers for the library.", input: "Theme, localization, query client, store registry, optional loader, and children.", output: "Initialized library context and globals." },
    { name: "Code", path: "components/code", group: "Foundation", description: "Formatted code display.", input: "Code content and optional classes.", output: "A formatted code block." },
    { name: "CopyButton", path: "components/copyButton", group: "Foundation", description: "Copies supplied content with accessible feedback.", input: "Text to copy and optional labels.", output: "A copy action with status feedback." },
    { name: "CountryPicker", path: "components/countryPicker", group: "Foundation", description: "Searchable country and region selection.", input: "Country options and selected country.", output: "Selected country data." },
    { name: "Icon", path: "components/icon", group: "Foundation", description: "Consistent icon sizing and presentation.", input: "Icon component, size, and optional classes.", output: "A sized icon." },
    { name: "Separator", path: "components/separator", group: "Foundation", description: "Decorative or semantic content dividers.", input: "Orientation and decorative state.", output: "A horizontal or vertical separator." },
    { name: "Skeleton", path: "components/skeleton", group: "Foundation", description: "Loading placeholders for content layouts.", input: "Dimensions and shape classes.", output: "A loading placeholder." },
    { name: "Spinner", path: "components/spinner", group: "Foundation", description: "Accessible progress indicator.", input: "Size and accessible label.", output: "A progress indicator." },
    { name: "Redux", path: "redux", group: "Packages", description: "Typed Redux Toolkit store infrastructure with provider, store registry, lazy registration, and a typed store hook.", input: "A ReduxProvider registry and typed store definitions registered before their hooks are consumed.", output: "A shared client-state runtime with typed state subscriptions and dispatch.", example: 'import { ReduxProvider, defineStore, injectAsyncStore, useStore } from "@groovehub/frontend-libs/redux";\n\n<ReduxProvider>\n  <Application />\n</ReduxProvider>' },
  ],
  hooks: [
    { name: "useBreakpoint", path: "hooks/useBreakpoint", group: "Hooks", description: "Returns mobile, tablet, desktop, or large breakpoint.", input: "No arguments.", output: '"mobile" | "tablet" | "desktop" | "large".' },
    { name: "useControllableState", path: "hooks/useControllableState", group: "Hooks", description: "Shares controlled and uncontrolled state behavior.", input: "Value, default value, and change callback.", output: "Current value and setter." },
    { name: "useDebounce", path: "hooks/useDebounce", group: "Hooks", description: "Returns a debounced value and a cancel function.", input: "Value and delay in milliseconds.", output: "Debounced value and cancel action." },
    { name: "useInputModality", path: "hooks/useInputModality", group: "Hooks", description: "Tracks keyboard or pointer interaction modality.", input: "No arguments.", output: "Current input modality." },
    { name: "useLoading", path: "hooks/useLoading", group: "Hooks", description: "Provides loading state and stable start/stop actions.", input: "Optional initial state.", output: "Loading state and controls." },
    { name: "useMediaQuery", path: "hooks/useMediaQuery", group: "Hooks", description: "Subscribes to a media query with an external store.", input: "CSS media query string.", output: "Whether the query currently matches." },
    { name: "useMutation", path: "hooks/useMutation", group: "Hooks", description: "Runs a mutation through TanStack Query.", input: "Mutation options and mutation function.", output: "Mutation state and actions." },
    { name: "useQuery", path: "hooks/useQuery", group: "Hooks", description: "Runs a query through TanStack Query.", input: "Query key, query function, and optional query settings.", output: "Query data and status." },
    { name: "useVisibility", path: "hooks/useVisibility", group: "Hooks", description: "Provides visible state and show, hide, and toggle actions.", input: "Optional initial visibility.", output: "Visibility state and controls." },
  ],
  helpers: [
    { name: "http", path: "utils/http", group: "HTTP", description: "Axios instance with HTTP methods and request/response interceptors.", input: "Axios request config; set defaults and interceptors during app initialization.", output: "AxiosResponse<T> from each request.", example: 'import { http } from "@groovehub/frontend-libs/utils/http";\n\nhttp.defaults.baseURL = "/api";\nhttp.interceptors.request.use((config) => {\n  config.headers.set("X-Client", "school");\n  return config;\n});\n\nconst response = await http.get<User[]>("/users");' },
    { name: "getFormattedCurrency", path: "utils/getFormattedCurrency", group: "Formatting", description: "Formats a number as currency using locale options.", input: "number and currency formatting options.", output: "Localized currency string.", example: 'getFormattedCurrency(1250, { currency: "USD" }); // "$1,250.00"' },
    { name: "getFormattedDate", path: "utils/getFormattedDate", group: "Formatting", description: "Formats a date using locale and time zone options.", input: "Date, timestamp, or date string plus date options.", output: "Localized date string." },
    { name: "getFormattedDateAndTime", path: "utils/getFormattedDateAndTime", group: "Formatting", description: "Formats date and time using locale options.", input: "Date, timestamp, or date string plus formatting options.", output: "Localized date and time string." },
    { name: "getFormattedNumber", path: "utils/getFormattedNumber", group: "Formatting", description: "Formats numbers using locale options.", input: "number and number formatting options.", output: "Localized number string." },
    { name: "getFormattedRelativeTime", path: "utils/getFormattedRelativeTime", group: "Formatting", description: "Formats relative time using locale options.", input: "number, unit, and optional locale settings.", output: "Localized relative time string." },
    { name: "getFormattedTime", path: "utils/getFormattedTime", group: "Formatting", description: "Formats time using locale and time zone options.", input: "Date, timestamp, or date string plus time options.", output: "Localized time string." },
  ],
};
