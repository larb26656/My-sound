import { type AudioHTMLAttributes, type RefObject, useEffect } from "react";
import { usePlayerStore } from "#/stores/player";

const stop = () => usePlayerStore.setState({ playing: false });
const fail = () => usePlayerStore.setState({ status: "error", playing: false });

const trackEvents: AudioHTMLAttributes<HTMLAudioElement> = {
	onPlaying: () => usePlayerStore.setState({ playing: true, status: "ready" }),
	onPause: stop,
	onEnded: stop,
	onTimeUpdate: (event) =>
		usePlayerStore.setState({ currentTime: event.currentTarget.currentTime }),
	onDurationChange: (event) =>
		usePlayerStore.setState({
			duration: Number.isFinite(event.currentTarget.duration)
				? event.currentTarget.duration
				: 0,
		}),
};

/** Plays the selected track and returns its source, event handlers, and controls. */
export function useTrackStream(audioRef: RefObject<HTMLAudioElement | null>) {
	const track = usePlayerStore((state) => state.track);
	const url = usePlayerStore((state) =>
		state.radioStation ? null : state.url,
	);
	const selectTrack = usePlayerStore((state) => state.selectTrack);

	useEffect(() => {
		if (!url || !audioRef.current) return;
		void audioRef.current.play().catch(() => {
			if (usePlayerStore.getState().radioStation) return;
			stop();
		});
	}, [audioRef, url]);

	return {
		src: url ?? undefined,
		events: {
			...trackEvents,
			onError: url ? fail : undefined,
		},
		toggle: () => {
			const audio = audioRef.current;
			if (!audio || !url) return;
			if (audio.paused) void audio.play().catch(fail);
			else audio.pause();
		},
		retry: () => {
			if (track) void selectTrack(track);
		},
	};
}
