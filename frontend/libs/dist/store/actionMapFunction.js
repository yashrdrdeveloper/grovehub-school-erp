export const actionMapFunction = (handlers) => {
    return (state, action) => handlers[action.type](state, action.payload);
};
