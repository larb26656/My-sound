import { useQueryClient } from "@tanstack/react-query";
import { type RefObject, useEffect, useRef } from "react";
import { deleteTrackProgress, saveTrackProgress } from "#/lib/api/playback";
import { playbackKeys } from "#/lib/query-keys";
import { usePlayerStore } from "#/stores/player";

const saveIntervalMs = 5000;

function finished(audio: HTMLAudioElement) {
	return (
		audio.ended ||
		(Number.isFinite(audio.duration) &&
			audio.duration > 0 &&
			audio.currentTime >= audio.duration)
	);
}

/** Saves Track playback position so Home can offer Continue later. */
export function usePlaybackProgress(
	audioRef: RefObject<HTMLAudioElement | null>,
) {
	const client = useQueryClient();
	const track = usePlayerStore((state) => state.track);
	const radioStation = usePlayerStore((state) => state.radioStation);
	const playing = usePlayerStore((state) => state.playing);
	const lastSaved = useRef(-1);
	const wasPlaying = useRef(false);
	const activeTrackID = useRef<string | undefined>(undefined);
	const trackID = radioStation ? undefined : track?.id;

	useEffect(() => {
		if (activeTrackID.current !== trackID) {
			activeTrackID.current = trackID;
			lastSaved.current = -1;
			wasPlaying.current = false;
		}
		if (!trackID) return;
		const refresh = () =>
			client.invalidateQueries({ queryKey: playbackKeys.latest() });
		const save = async (audio: HTMLAudioElement) => {
			if (finished(audio)) {
				try {
					await deleteTrackProgress(trackID);
					await refresh();
				} catch {
					// Playback should keep working even if progress cannot be cleared.
				}
				return;
			}
			const seconds = Math.max(0, Math.floor(audio.currentTime));
			if (seconds <= 0 || seconds === lastSaved.current) return;
			lastSaved.current = seconds;
			try {
				await saveTrackProgress(trackID, seconds);
				await refresh();
			} catch {
				lastSaved.current = -1;
			}
		};
		const persist = () => {
			const audio = audioRef.current;
			if (audio) void save(audio);
		};
		if (playing) {
			const timer = window.setInterval(persist, saveIntervalMs);
			wasPlaying.current = true;
			const onHide = () => {
				if (document.visibilityState === "hidden") persist();
			};
			document.addEventListener("visibilitychange", onHide);
			window.addEventListener("pagehide", persist);
			return () => {
				window.clearInterval(timer);
				document.removeEventListener("visibilitychange", onHide);
				window.removeEventListener("pagehide", persist);
			};
		}
		if (wasPlaying.current) {
			wasPlaying.current = false;
			persist();
		}
	}, [audioRef, client, playing, trackID]);
}
