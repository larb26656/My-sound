/** Read `meta.nextCursor` from a cursor-paginated API envelope. */
export function nextCursor(meta: unknown) {
	return typeof meta === "object" &&
		meta !== null &&
		"nextCursor" in meta &&
		typeof meta.nextCursor === "string"
		? meta.nextCursor
		: undefined;
}

export function cursorParams(options: { cursor?: string; pageSize?: number }) {
	const params = new URLSearchParams();
	if (options.cursor) params.set("cursor", options.cursor);
	if (options.pageSize !== undefined)
		params.set("pageSize", String(options.pageSize));
	return params;
}
