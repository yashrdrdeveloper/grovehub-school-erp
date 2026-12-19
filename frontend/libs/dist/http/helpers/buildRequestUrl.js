export const buildRequestUrl = (baseUrl, path, query) => {
    const base = baseUrl.endsWith("/") ? baseUrl : `${baseUrl}/`;
    const safePath = path.replace(/^\/+/, "");
    const url = new URL(safePath, base);
    if (!query)
        return url;
    for (const [key, rawValue] of Object.entries(query)) {
        const values = Array.isArray(rawValue) ? rawValue : [rawValue];
        for (const value of values) {
            if (value !== undefined && value !== null)
                url.searchParams.append(key, String(value));
        }
    }
    return url;
};
