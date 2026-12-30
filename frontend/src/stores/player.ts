import { create } from "zustand";
import type { RadioStation } from "#/lib/api/radio";
import { getTrackAudio, type Track } from "#/lib/api/tracks";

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
	selectTrack: async (track) => {
		if (!track.id) return;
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
		});
		try {
			const result = await getTrackAudio(track.id);
			if (request !== requestId) return;
			if (!result.url) throw new Error("Missing audio URL");
			set({ url: result.url, status: "ready" });
		} catch {
			if (request === requestId) set({ status: "error" });
		}
	},
	selectRadioStation: (station) => {
		requestId++;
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
		set({
			radioStation: null,
			radioConnection: null,
			url: null,
			status: "idle",
			playing: false,
			currentTime: 0,
			duration: 0,
		});
	},
}));
