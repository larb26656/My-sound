import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { isApiError } from "#/lib/api/client";
import { getTrackTranscript } from "#/lib/api/tracks";
import { trackKeys } from "#/lib/query-keys";

export function Transcript({
	trackId,
	currentTime,
	duration,
	seek,
}: {
	trackId: string;
	currentTime: number;
	duration: number;
	seek: (seconds: number) => void;
}) {
	const [follow, setFollow] = useState(true);
	const activeRef = useRef<HTMLButtonElement>(null);
	const query = useQuery({
		queryKey: trackKeys.transcript(trackId),
		queryFn: () => getTrackTranscript(trackId),
		retry: false,
	});
	const segments = query.data?.segments ?? [];
	const currentMs = currentTime * 1000;
	const activeIndex = query.data?.audioBindingCurrent
		? segments.findIndex((segment, index) => {
				if (segment.startMs == null || currentMs < segment.startMs)
					return false;
				const next = segments
					.slice(index + 1)
					.find((item) => item.startMs != null)?.startMs;
				const end =
					segment.endMs ?? next ?? (duration > 0 ? duration * 1000 : Infinity);
				return currentMs < end;
			})
		: -1;
	useEffect(() => {
		if (follow && activeIndex >= 0)
			activeRef.current?.scrollIntoView?.({
				block: "nearest",
				behavior: "smooth",
			});
	}, [follow, activeIndex]);
	if (query.isPending) return <p>Loading transcript...</p>;
	if (query.isError)
		return (
			<p>
				{isApiError(query.error) && query.error.status === 404
					? "No transcript available."
					: "Could not load transcript."}
			</p>
		);
	return (
		<section
			aria-label="Transcript"
			className="rounded-2xl bg-muted p-5 text-foreground"
		>
			<div className="mb-4 flex items-center justify-between gap-4">
				<h3 className="text-xl font-bold">Transcript</h3>
				<button
					type="button"
					aria-pressed={follow}
					onClick={() => setFollow(!follow)}
					className="rounded-full border px-3 py-1 text-sm"
				>
					Follow {follow ? "on" : "off"}
				</button>
			</div>
			{!query.data?.audioBindingCurrent && (
				<output className="mb-4 block text-sm">
					Audio has changed. This transcript needs review before timing can be
					used.
				</output>
			)}
			{segments.length === 0 ? (
				<p>This transcript is empty.</p>
			) : (
				<div className="max-h-80 space-y-3 overflow-y-auto">
					{segments.map((segment, index) => {
						const canSeek =
							query.data?.audioBindingCurrent && segment.startMs != null;
						return (
							<button
								key={segment.id ?? index}
								ref={index === activeIndex ? activeRef : undefined}
								type="button"
								disabled={!canSeek}
								aria-current={index === activeIndex ? "true" : undefined}
								onClick={() => {
									if (segment.startMs != null) seek(segment.startMs / 1000);
								}}
								className={`block w-full rounded text-left text-lg font-semibold ${index === activeIndex ? "text-primary" : "opacity-60"} disabled:cursor-default`}
							>
								{segment.speaker && (
									<span className="block text-xs font-normal">
										{segment.speaker}
									</span>
								)}
								{segment.text}
							</button>
						);
					})}
				</div>
			)}
		</section>
	);
}
