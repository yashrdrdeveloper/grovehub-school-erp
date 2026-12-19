import debounce from "lodash/debounce";
const createUpdateValue = (setValue) => {
    function updateValue(value) {
        setValue(value);
    }
    return updateValue;
};
export const createDebouncedUpdater = (setValue, delayMs) => debounce(createUpdateValue(setValue), Math.max(0, delayMs));
