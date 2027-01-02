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
			if (url.endsWith("/transcript"))
				return Response.json({
					success: true,
					data: {
						trackId: track.id,
						revision: 1,
						audioBindingCurrent: true,
						segments: [
							{
								id: "intro",
								text: "Welcome to the show.",
								speaker: "Host",
								startMs: 0,
								endMs: 20000,
							},
							{
								id: "start",
								text: "Tonight, let’s take a closer listen.",
								speaker: "Host",
								startMs: 20000,
								endMs: 40000,
							},
							{
								id: "middle",
								text: "Every sound has a story behind it.",
								speaker: "Guest",
								startMs: 40000,
								endMs: 65000,
							},
							{
								id: "next",
								text: "Let’s find out where it begins.",
								speaker: "Guest",
								startMs: 65000,
								endMs: 90000,
							},
							{
								id: "end",
								text: "Thanks for listening with us.",
								speaker: "Host",
								startMs: 90000,
								endMs: 110000,
							},
						],
					},
				});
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
