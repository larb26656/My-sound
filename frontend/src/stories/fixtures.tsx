import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
	createMemoryHistory,
	createRootRoute,
	createRoute,
	createRouter,
	RouterProvider,
} from "@tanstack/react-router";
import { createContext, type ReactNode, useContext, useState } from "react";
import type { CollectionDetail } from "#/lib/api/collections";
import type { RadioStation } from "#/lib/api/radio";
import type { Track } from "#/lib/api/tracks";

export const cover = `data:image/svg+xml,${encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><rect width="100" height="100" fill="#182b48"/><circle cx="50" cy="50" r="32" fill="#eab56b"/><path d="M0 83L40 45l30 38" fill="#b45555"/></svg>')}`;
export const album: CollectionDetail = {
	id: "album-1",
	name: "Night Drive",
	description: "Songs for late evenings",
	type: "album",
	cover_url: null,
	created_at: "2026-01-01T00:00:00Z",
	updated_at: "2026-01-01T00:00:00Z",
	track_ids: [],
	tracks: [],
};
export const show: CollectionDetail = {
	...album,
	id: "show-1",
	name: "Weekly Talk",
	type: "show",
};
export const track: Track = {
	id: "track-1",
	title: "Midnight City",
	artist: "The Night Owls",
	state: "ready",
};
export const playlist = {
	id: "playlist-1",
	name: "Late night listening",
	description: "Music for the long way home",
	cover_url: null,
};
export const station: RadioStation = {
	id: "radio-1",
	name: "Night Radio",
	created_at: "2026-01-01T00:00:00Z",
	stream_url: "https://example.com/stream",
};

const StoryContext = createContext<ReactNode>(null);
function StoryRoot() {
	return <>{useContext(StoryContext)}</>;
}

/** Each mounted story gets a fresh cache and memory history. */
export function StoryProviders({ children }: { children: ReactNode }) {
	const [client] = useState(
		() =>
			new QueryClient({
				defaultOptions: {
					queries: { retry: false },
					mutations: { retry: false },
				},
			}),
	);
	const [router] = useState(() => {
		const root = createRootRoute({ component: StoryRoot });
		const routeTree = root.addChildren(
			[
				"/collections",
				"/collections/$collectionId",
				"/playlists",
				"/playlist/$playlistId",
				"/tracks",
			].map((path) =>
				createRoute({
					getParentRoute: () => root,
					path,
					component: () => null,
				}),
			),
		);
		return createRouter({
			routeTree,
			history: createMemoryHistory({ initialEntries: ["/"] }),
		});
	});
	return (
		<QueryClientProvider client={client}>
			<StoryContext.Provider value={children}>
				<RouterProvider router={router} />
			</StoryContext.Provider>
		</QueryClientProvider>
	);
}
