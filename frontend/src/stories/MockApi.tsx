import { useEffect, useState } from "react";
import type { CollectionTrack } from "#/lib/api/collections";
import { album, playlist, station, track } from "./fixtures";

const member: CollectionTrack = {
	id: "track-1",
	title: "Midnight City",
	artist: "The Night Owls",
	state: "ready",
	cover_url: null,
	display_cover_url: null,
	added_at: "2026-01-01T00:00:00Z",
	duration_seconds: 220,
	position: 0,
};
const populated = {
	...album,
	tracks: [
		member,
		{ ...member, id: "track-2", title: "After Hours", position: 1 },
	],
};
export type Mode = "success" | "error" | "empty" | "loading";
export function MockApi({
	children,
	mode = "success",
}: {
	children: React.ReactNode;
	mode?: Mode;
}) {
	const [original] = useState(() => {
		const previous = window.fetch;
		window.fetch = async (input, init) => {
			const url = String(input);
			if (!url.includes("/api/v1/"))
				throw new Error(`Unexpected request: ${url}`);
			if (mode === "loading") return new Promise<Response>(() => {});
			if (mode === "error")
				return Response.json(
					{
						success: false,
						error: {
							code: "story_error",
							message: "Something went wrong. Please try again.",
						},
					},
					{ status: 500 },
				);
			const method = init?.method ?? "GET";
			if (method === "DELETE") return new Response(null, { status: 204 });
			let data: unknown = {};
			if (url.includes("/playlists"))
				data =
					method === "GET" ? (mode === "empty" ? [] : [playlist]) : playlist;
			else if (url.includes("/collections"))
				data = url.includes("/tracks") ? member : populated;
			else if (url.includes("/radio")) data = station;
			else if (url.includes("/tracks"))
				data =
					url.includes("/tracks?") ||
					(url.endsWith("/tracks") && method === "GET")
						? mode === "empty"
							? []
							: [track, { ...track, id: "track-2", title: "After Hours" }]
						: track;
			return Response.json({ success: true, data });
		};
		return previous;
	});
	useEffect(
		() => () => {
			window.fetch = original;
		},
		[original],
	);
	return <>{children}</>;
}
