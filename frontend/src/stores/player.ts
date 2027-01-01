import { create } from "zustand";
import { getTrackProgress } from "#/lib/api/playback";
import type { RadioStation } from "#/lib/api/radio";
import { getTrackAudio, type Track } from "#/lib/api/tracks";
import { getContrastColor } from "#/lib/contrast-color";
import { extractImageColors } from "#/lib/extract-image-colors";

/** The selected Radio Station. Its active stream URL is held in `url`. */
type SelectedRadioStation = Pick<RadioStation, "id" | "name" | "cover_url">;

type PlayerState = {
	track: Track | null;
	radioStation: SelectedRadioStation | null;
	/**
	 * Identifies the open connection to the live stream, or null when there is
	 * none. Each new value opens a fresh connection at the live broadcast.
	 */
	radioConnection: number | null;
	url: string | null;
	status: "idle" | "loading" | "ready" | "error";
	playing: boolean;
	currentTime: number;
	duration: number;
	resumeAt: number;
	coverColor: string | null;
	coverTextColor: string | null;
	setCover: (url: string | null | undefined) => void;
	selectTrack: (track: Track) => Promise<void>;
	selectRadioStation: (station: RadioStation) => void;
	/** Opens a fresh connection to the selected station's active stream URL. */
	connectRadioStation: () => void;
	pauseRadioStation: () => void;
	/** Marks the given connection as failed; stale connections are ignored. */
	failRadioConnection: (connection: number) => void;
	/** Renames the selected station without touching its stream. Ignores other stations. */
	renameRadioStation: (id: string, name: string) => void;
	/** Stops and deselects the selected station. Ignores other stations. */
	clearRadioStation: (id: string) => void;
};
let requestId = 0;
let connectionId = 0;
let coverRequestId = 0;

function openRadioConnection() {
	return {
		radioConnection: ++connectionId,
		status: "ready",
		playing: true,
	} as const;
}

export const usePlayerStore = create<PlayerState>((set, get) => ({
	track: null,
	radioStation: null,
	radioConnection: null,
	url: null,
	status: "idle",
	playing: false,
	currentTime: 0,
	duration: 0,
	resumeAt: 0,
	coverColor: null,
	coverTextColor: null,
	setCover: (url) => {
		const request = ++coverRequestId;
		set({ coverColor: null, coverTextColor: null });
		if (!url) return;
		extractImageColors(url, 1).then(
			(colors) => {
				if (request === coverRequestId) {
					const color = colors[0]?.color ?? null;
					set({
						coverColor: color,
						coverTextColor: color ? getContrastColor(color) : null,
					});
				}
			},
			() => {
				if (request === coverRequestId)
					set({ coverColor: null, coverTextColor: null });
			},
		);
	},
	selectTrack: async (track) => {
		if (!track.id) return;
		get().setCover(track.display_cover_url);
		const request = ++requestId;
		set({
			track,
			radioStation: null,
			radioConnection: null,
			url: null,
			status: "loading",
			playing: false,
			currentTime: 0,
			duration: 0,
			resumeAt: 0,
		});
		try {
			const [result, progress] = await Promise.all([
				getTrackAudio(track.id),
				getTrackProgress(track.id).catch(() => null),
			]);
			if (request !== requestId) return;
			if (!result.url) throw new Error("Missing audio URL");
			set({
				url: result.url,
				status: "ready",
				resumeAt: progress?.positionSeconds ?? 0,
			});
		} catch {
			if (request === requestId) set({ status: "error" });
		}
	},
	selectRadioStation: (station) => {
		requestId++;
		get().setCover(station.cover_url);
		set({
			track: null,
			radioStation: {
				id: station.id,
				name: station.name,
				cover_url: station.cover_url,
			},
			url: station.stream_url,
			currentTime: 0,
			duration: 0,
			resumeAt: 0,
			...openRadioConnection(),
		});
	},
	connectRadioStation: () => {
		if (get().radioStation) set(openRadioConnection());
	},
	pauseRadioStation: () => {
		if (get().radioStation) set({ radioConnection: null, playing: false });
	},
	failRadioConnection: (connection) => {
		if (get().radioConnection !== connection) return;
		set({ radioConnection: null, status: "error", playing: false });
	},
	renameRadioStation: (id, name) => {
		const station = get().radioStation;
		if (station?.id === id) set({ radioStation: { ...station, name } });
	},
	clearRadioStation: (id) => {
		if (get().radioStation?.id !== id) return;
		get().setCover(null);
		set({
			radioStation: null,
			radioConnection: null,
			url: null,
			status: "idle",
			playing: false,
			currentTime: 0,
			duration: 0,
			resumeAt: 0,
		});
	},
}));
