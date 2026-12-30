import { ChevronDown, Pause, Play, Radio } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { AlbumArt } from "#/components/AlbumArt";
import { Button } from "#/components/ui/button";
import { Drawer, DrawerContent, DrawerTitle } from "#/components/ui/drawer";
import { cn } from "#/lib/utils";
import { usePlayerStore } from "#/stores/player";
import { LiveIndicator } from "./LiveIndicator";
import { useRadioStream } from "./useRadioStream";

const marker = "mySoundPlayerOpen";
const radioError =
	"Could not play this radio station. The stream may be offline or unsupported by your browser.";

function formatTime(seconds: number) {
	const time = Number.isFinite(seconds) ? Math.floor(seconds) : 0;
	return `${Math.floor(time / 60)}:${String(time % 60).padStart(2, "0")}`;
}

function PlayerArt({
	live,
	url,
	className,
}: {
	live: boolean;
	url?: string | null;
	className: string;
}) {
	if (!live) return <AlbumArt url={url} className={className} />;
	return (
		<span
			aria-hidden="true"
			className={cn(
				"grid shrink-0 place-items-center bg-muted text-muted-foreground",
				className,
			)}
		>
			<Radio className="size-2/5" />
		</span>
	);
}

export function Player() {
	const audioRef = useRef<HTMLAudioElement>(null);
	const [expanded, setExpanded] = useState(false);
	const track = usePlayerStore((state) => state.track);
	const radioStation = usePlayerStore((state) => state.radioStation);
	const url = usePlayerStore((state) => state.url);
	const status = usePlayerStore((state) => state.status);
	const playing = usePlayerStore((state) => state.playing);
	const currentTime = usePlayerStore((state) => state.currentTime);
	const duration = usePlayerStore((state) => state.duration);
	const selectTrack = usePlayerStore((state) => state.selectTrack);
	const connectRadioStation = usePlayerStore(
		(state) => state.connectRadioStation,
	);
	const pauseRadioStation = usePlayerStore((state) => state.pauseRadioStation);

	const trackUrl = radioStation ? null : url;

	useRadioStream(audioRef);

	useEffect(() => {
		if (!trackUrl || !audioRef.current) return;
		void audioRef.current.play().catch(() => {
			if (usePlayerStore.getState().radioStation) return;
			usePlayerStore.setState({ playing: false });
		});
	}, [trackUrl]);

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
		if (radioStation) {
			if (playing) pauseRadioStation();
			else connectRadioStation();
			return;
		}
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
	function retry() {
		if (radioStation) connectRadioStation();
		else if (track) void selectTrack(track);
	}
	const title = radioStation?.name || track?.title || "Untitled track";
	const artist = track?.artist || "Unknown artist";
	return (
		<>
			{/* biome-ignore lint/a11y/useMediaCaption: Audio tracks do not have caption files. */}
			<audio
				ref={audioRef}
				aria-label={`Audio player for ${title}`}
				src={trackUrl ?? undefined}
				onPlaying={() => {
					if (radioStation) return;
					usePlayerStore.setState({ playing: true, status: "ready" });
				}}
				onPause={() => {
					if (!radioStation) usePlayerStore.setState({ playing: false });
				}}
				onEnded={() => {
					if (!radioStation) usePlayerStore.setState({ playing: false });
				}}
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
					if (trackUrl)
						usePlayerStore.setState({ status: "error", playing: false });
				}}
			/>
			{(track || radioStation) && (
				<div className="fixed inset-x-4 bottom-[calc(5.25rem+env(safe-area-inset-bottom,0px))] z-30 mx-auto rounded-2xl border border-border/70 bg-card/95 text-card-foreground shadow-xl shadow-black/10 backdrop-blur-xl md:inset-x-auto md:right-4 md:bottom-4 md:left-[calc(var(--sidebar-width,260px)+1rem)] md:w-[calc(100%-var(--sidebar-width,260px)-2rem)] md:mx-0">
					<div className="flex items-center gap-3 p-3">
						<button
							type="button"
							onClick={open}
							className="flex min-w-0 flex-1 items-center gap-3 text-left"
							aria-label={`Open player for ${title}`}
						>
							<PlayerArt
								live={!!radioStation}
								url={track?.cover_url}
								className="size-12 rounded-xl"
							/>
							<span className="min-w-0">
								<span className="block truncate font-semibold">{title}</span>
								{radioStation ? (
									<LiveIndicator />
								) : (
									<span className="block truncate text-sm text-muted-foreground">
										{status === "loading" ? "Loading audio..." : artist}
									</span>
								)}
							</span>
						</button>
						<Button
							type="button"
							onClick={toggle}
							disabled={status !== "ready"}
							aria-label={playing ? "Pause" : "Play"}
							size="icon-lg"
							className="shrink-0"
						>
							{playing ? <Pause /> : <Play />}
						</Button>
					</div>
					{track && (
						<div className="h-1 overflow-hidden rounded-b-2xl bg-muted">
							<div
								className="h-full bg-primary"
								style={{
									width: `${duration > 0 ? Math.min(100, (currentTime / duration) * 100) : 0}%`,
								}}
							/>
						</div>
					)}
					{status === "error" && (
						<div role="alert" className="px-3 pb-2 text-sm text-destructive">
							{radioStation
								? radioError
								: "Could not play this track. Please try again."}{" "}
							<button type="button" className="underline" onClick={retry}>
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
						<Button
							type="button"
							onClick={close}
							variant="ghost"
							size="icon"
							aria-label="Close player"
						>
							<ChevronDown />
						</Button>
						<DrawerTitle className="flex-1 text-center text-sm font-medium">
							Now playing
						</DrawerTitle>
						<span className="w-10" />
					</div>
					<div className="mx-auto flex w-full max-w-lg flex-1 flex-col justify-center gap-8 py-8">
						<PlayerArt
							live={!!radioStation}
							url={track?.cover_url}
							className="mx-auto aspect-square w-full max-h-[45vh] max-w-[45vh] rounded-[2rem] shadow-xl"
						/>
						<div className="text-center">
							<h2 className="text-2xl font-bold break-words">{title}</h2>
							{radioStation ? (
								<div className="mt-2">
									<LiveIndicator />
								</div>
							) : (
								<p className="text-muted-foreground">{artist}</p>
							)}
						</div>
						{!radioStation && (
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
						)}
						<div className="flex justify-center">
							<Button
								type="button"
								onClick={toggle}
								disabled={status !== "ready"}
								aria-label={playing ? "Pause" : "Play"}
								size="icon-lg"
								className="size-14"
							>
								{playing ? <Pause /> : <Play />}
							</Button>
						</div>
						{status === "loading" && <output>Loading audio...</output>}
						{status === "error" && (
							<p role="alert">
								{radioStation ? radioError : "Could not play this track."}{" "}
								<button type="button" className="underline" onClick={retry}>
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
