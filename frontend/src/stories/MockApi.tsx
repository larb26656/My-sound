import { useEffect, useState } from "react";
import type { CollectionTrack } from "#/lib/api/collections";
import { album, track } from "./fixtures";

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
export const populated = {
	...album,
	track_ids: ["track-1", "track-2"],
	tracks: [
		member,
		{ ...member, id: "track-2", title: "After Hours", position: 1 },
	],
};
/** Deterministic responses for the collection list and player stories. */
export function MockApi({
	children,
	reorder = "success",
}: {
	children: React.ReactNode;
	reorder?: "success" | "error" | "pending";
}) {
	const [original] = useState(() => {
		const previous = window.fetch;
		window.fetch = async (input, init) => {
			const url = String(input);
			if (url.endsWith("/track-order") && init?.method === "PUT") {
				if (reorder === "pending") return new Promise<Response>(() => {});
				if (reorder === "error")
					return Response.json(
						{
							success: false,
							error: { code: "ERROR", message: "Could not save order." },
						},
						{ status: 500 },
					);
			}
			if (url.endsWith("/audio"))
				return Response.json({
					success: true,
					data: { url: "data:audio/wav;base64," },
				});
			if (url.includes("/api/v1/collections/"))
				return Response.json({
					success: true,
					data: populated,
					meta: { pageSize: 10 },
				});
			if (url.includes("/api/v1/tracks/"))
				return Response.json({ success: true, data: track });
			throw new Error(`Unexpected story request: ${url}`);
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
