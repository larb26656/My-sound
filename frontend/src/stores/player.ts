import { create } from "zustand";
import { getTrackAudio, type Track } from "#/lib/api/tracks";

type PlayerState = {
	track: Track | null;
	url: string | null;
	status: "idle" | "loading" | "ready" | "error";
	playing: boolean;
	currentTime: number;
	duration: number;
	selectTrack: (track: Track) => Promise<void>;
};
let requestId = 0;
export const usePlayerStore = create<PlayerState>((set) => ({
	track: null,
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
}));
