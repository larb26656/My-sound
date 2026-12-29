import { ChevronDown, Music2, Pause, Play } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Drawer, DrawerContent, DrawerTitle } from "#/components/ui/drawer";
import { usePlayerStore } from "#/stores/player";

const marker = "mySoundPlayerOpen";

function formatTime(seconds: number) {
	const time = Number.isFinite(seconds) ? Math.floor(seconds) : 0;
	return `${Math.floor(time / 60)}:${String(time % 60).padStart(2, "0")}`;
}

export function Player() {
	const audioRef = useRef<HTMLAudioElement>(null);
	const [expanded, setExpanded] = useState(false);
	const track = usePlayerStore((state) => state.track);
	const url = usePlayerStore((state) => state.url);
	const status = usePlayerStore((state) => state.status);
	const playing = usePlayerStore((state) => state.playing);
	const currentTime = usePlayerStore((state) => state.currentTime);
	const duration = usePlayerStore((state) => state.duration);
	const selectTrack = usePlayerStore((state) => state.selectTrack);

	useEffect(() => {
		if (!url || !audioRef.current) return;
		void audioRef.current
			.play()
			.catch(() => usePlayerStore.setState({ playing: false }));
	}, [url]);

	useEffect(() => {
		const onPopState = () =>
			setExpanded(Boolean(window.history.state?.[marker]));
		window.addEventListener("popstate", onPopState);
		return () => window.removeEventListener("popstate", onPopState);
	}, []);

	function open() {
		window.history.pushState({ ...window.history.state, [marker]: true }, "");
		setExpanded(true);
	}
	function close() {
		if (window.history.state?.[marker]) window.history.back();
		else setExpanded(false);
	}
	function toggle() {
		const audio = audioRef.current;
		if (!audio || !url) return;
		if (audio.paused)
			void audio
				.play()
				.catch(() =>
					usePlayerStore.setState({ status: "error", playing: false }),
				);
		else audio.pause();
	}
	const title = track?.title || "Untitled track";
	const artist = track?.artist || "Unknown artist";
	return (
		<>
			{/* biome-ignore lint/a11y/useMediaCaption: Audio tracks do not have caption files. */}
			<audio
				ref={audioRef}
				aria-label={`Audio player for ${title}`}
				src={url ?? undefined}
				onPlaying={() =>
					usePlayerStore.setState({ playing: true, status: "ready" })
				}
				onPause={() => usePlayerStore.setState({ playing: false })}
				onEnded={() => usePlayerStore.setState({ playing: false })}
				onTimeUpdate={(event) =>
					usePlayerStore.setState({
						currentTime: event.currentTarget.currentTime,
					})
				}
				onDurationChange={(event) =>
					usePlayerStore.setState({
						duration: Number.isFinite(event.currentTarget.duration)
							? event.currentTarget.duration
							: 0,
					})
				}
				onError={() => {
					if (url) usePlayerStore.setState({ status: "error", playing: false });
				}}
			/>
			{track && (
				<div className="fixed inset-x-4 bottom-[calc(6rem+env(safe-area-inset-bottom,0px))] z-30 mx-auto max-w-2xl rounded-2xl bg-[#191d2a] text-white shadow-xl md:bottom-4">
					<div className="flex items-center gap-3 p-3">
						<button
							type="button"
							onClick={open}
							className="flex min-w-0 flex-1 items-center gap-3 text-left"
							aria-label={`Open player for ${title}`}
						>
							<span className="grid size-11 shrink-0 place-items-center rounded-lg bg-white/10">
								<Music2 aria-hidden="true" />
							</span>
							<span className="min-w-0">
								<span className="block truncate font-semibold">{title}</span>
								<span className="block truncate text-sm text-muted-foreground">
									{status === "loading" ? "Loading audio..." : artist}
								</span>
							</span>
						</button>
						<button
							type="button"
							onClick={toggle}
							disabled={status !== "ready"}
							aria-label={playing ? "Pause" : "Play"}
							className="rounded-full bg-white p-3 text-[#191d2a] disabled:opacity-40"
						>
							{playing ? <Pause /> : <Play />}
						</button>
					</div>
					<div className="h-1 overflow-hidden rounded-b-2xl bg-white/10">
						<div
							className="h-full bg-white/70"
							style={{
								width: `${duration > 0 ? Math.min(100, (currentTime / duration) * 100) : 0}%`,
							}}
						/>
					</div>
					{status === "error" && (
						<div role="alert" className="px-3 pb-2 text-sm text-destructive">
							Could not play this track. Please try again.{" "}
							<button
								type="button"
								className="underline"
								onClick={() => {
									if (track) void selectTrack(track);
								}}
							>
								Try again
							</button>
						</div>
					)}
				</div>
			)}
			<Drawer
				open={expanded}
				onOpenChange={(nextOpen) => {
					if (!nextOpen) close();
				}}
			>
				<DrawerContent
					aria-describedby={undefined}
					className="h-dvh max-h-dvh rounded-none border-0 bg-background px-6 pb-[calc(2rem+env(safe-area-inset-bottom,0px))] pt-[calc(1rem+env(safe-area-inset-top,0px))] [--drawer-content-max-height:100dvh] [--drawer-content-height:100dvh]"
				>
					<div className="mx-auto flex w-full max-w-lg items-center">
						<button
							type="button"
							onClick={close}
							aria-label="Close player"
							className="rounded-full p-2"
						>
							<ChevronDown />
						</button>
						<DrawerTitle className="flex-1 text-center text-sm font-medium">
							Now playing
						</DrawerTitle>
						<span className="w-10" />
					</div>
					<div className="mx-auto flex w-full max-w-lg flex-1 flex-col justify-center gap-8 py-8">
						<div className="grid aspect-square max-h-[45vh] place-items-center rounded-[2rem] bg-muted shadow-xl">
							<Music2
								className="size-24 text-muted-foreground"
								aria-hidden="true"
							/>
						</div>
						<div className="text-center">
							<h2 className="text-2xl font-bold">{title}</h2>
							<p className="text-muted-foreground">{artist}</p>
						</div>
						<div>
							<input
								aria-label="Seek"
								type="range"
								min={0}
								max={duration || 0}
								step="any"
								value={Math.min(currentTime, duration || 0)}
								disabled={!duration}
								onChange={(event) => {
									if (audioRef.current)
										audioRef.current.currentTime = Number(event.target.value);
								}}
								className="w-full accent-primary"
							/>
							<div className="flex justify-between text-sm text-muted-foreground">
								<span>{formatTime(currentTime)}</span>
								<span>{formatTime(duration)}</span>
							</div>
						</div>
						<div className="flex justify-center">
							<button
								type="button"
								onClick={toggle}
								disabled={status !== "ready"}
								aria-label={playing ? "Pause" : "Play"}
								className="rounded-full bg-primary p-5 text-primary-foreground disabled:opacity-40"
							>
								{playing ? <Pause /> : <Play />}
							</button>
						</div>
						{status === "loading" && <output>Loading audio...</output>}
						{status === "error" && (
							<p role="alert">
								Could not play this track.{" "}
								<button
									type="button"
									className="underline"
									onClick={() => {
										if (track) void selectTrack(track);
									}}
								>
									Try again
								</button>
							</p>
						)}
					</div>
				</DrawerContent>
			</Drawer>
		</>
	);
}
