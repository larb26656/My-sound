import { type RefObject, useEffect } from "react";
import { usePlayerStore } from "#/stores/player";

/**
 * Connects the audio element directly to the selected station's stream for as
 * long as a radio connection is open, and releases it when that connection
 * closes. Returns controls; resuming and retrying both open a fresh connection.
 */
export function useRadioStream(audioRef: RefObject<HTMLAudioElement | null>) {
	const connection = usePlayerStore((state) => state.radioConnection);
	const playing = usePlayerStore((state) => state.playing);
	const connect = usePlayerStore((state) => state.connectRadioStation);
	const pause = usePlayerStore((state) => state.pauseRadioStation);

	useEffect(() => {
		const audio = audioRef.current;
		const { url, failRadioConnection, pauseRadioStation } =
			usePlayerStore.getState();
		if (connection === null || !audio || !url) return;

		const isCurrent = () =>
			usePlayerStore.getState().radioConnection === connection;
		const fail = () => failRadioConnection(connection);
		// Browsers fire `pause` before `ended` when a stream closes.
		const onPause = () => {
			if (!audio.paused) return;
			if (audio.ended || audio.error) fail();
			else if (isCurrent()) pauseRadioStation();
		};

		audio.addEventListener("error", fail);
		audio.addEventListener("ended", fail);
		audio.addEventListener("pause", onPause);
		audio.src = url;
		void audio.play().catch(fail);

		return () => {
			audio.removeEventListener("error", fail);
			audio.removeEventListener("ended", fail);
			audio.removeEventListener("pause", onPause);
			audio.pause();
			// Removing `src` alone leaves the stream playing in some browsers.
			audio.removeAttribute("src");
			audio.load();
		};
	}, [audioRef, connection]);

	return { toggle: playing ? pause : connect, retry: connect };
}
