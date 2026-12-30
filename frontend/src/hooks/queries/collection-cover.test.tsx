// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, expect, test } from "vitest";
import { CollectionCoverError, useCreateCollection } from "./useCollections";

const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

test("retries a failed cover upload for the already created collection", async () => {
	const calls: string[] = [];
	let puts = 0;
	const collection = {
		id: "one",
		name: "Album",
		type: "album" as const,
		description: null,
		cover_url: null,
		created_at: "2026-01-01T00:00:00Z",
		updated_at: "2026-01-01T00:00:00Z",
	};
	server.use(
		http.post("*/api/v1/collections", () => {
			calls.push("create");
			return HttpResponse.json(
				{ success: true, data: collection },
				{ status: 201 },
			);
		}),
		http.patch("*/api/v1/collections/one", () => {
			calls.push("edit");
			return HttpResponse.json({ success: true, data: collection });
		}),
		http.post("*/api/v1/collections/one/cover/uploads", () => {
			calls.push("start");
			return HttpResponse.json(
				{
					success: true,
					data: {
						file_id: "cover-1",
						upload_url: "http://localhost/cover",
						expires_at: "2026-01-02T00:00:00Z",
					},
				},
				{ status: 201 },
			);
		}),
		http.put("http://localhost/cover", ({ request }) => {
			calls.push("put");
			expect(request.headers.get("authorization")).toBeNull();
			return new HttpResponse(null, { status: ++puts === 1 ? 500 : 200 });
		}),
		http.post("*/api/v1/collections/one/cover/uploads/cover-1/confirm", () => {
			calls.push("confirm");
			return HttpResponse.json({ success: true, data: collection });
		}),
	);
	const client = new QueryClient({
		defaultOptions: { mutations: { retry: false } },
	});
	const wrapper = ({ children }: { children: ReactNode }) => (
		<QueryClientProvider client={client}>{children}</QueryClientProvider>
	);
	const { result } = renderHook(() => useCreateCollection(), { wrapper });
	const values = { name: "Album", type: "album" as const, description: null };
	const cover = new File(["image"], "cover.webp", { type: "image/webp" });
	let failure: unknown;
	await act(async () => {
		try {
			await result.current.mutateAsync({ values, cover });
		} catch (error) {
			failure = error;
		}
	});
	expect(failure).toBeInstanceOf(CollectionCoverError);
	expect(calls).toEqual(["create", "start", "put"]);
	await act(async () => {
		await result.current.mutateAsync({
			values,
			cover,
			created: (failure as CollectionCoverError).collection,
		});
	});
	expect(calls).toEqual([
		"create",
		"start",
		"put",
		"edit",
		"start",
		"put",
		"confirm",
	]);
});
