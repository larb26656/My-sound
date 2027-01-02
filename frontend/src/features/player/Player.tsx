import { ChevronDown, Pause, Play, Radio, RotateCcw } from "lucide-react";
import { type CSSProperties, useEffect, useRef, useState } from "react";
import { AlbumArt } from "#/components/AlbumArt";
import { Button } from "#/components/ui/button";
import { Drawer, DrawerContent, DrawerTitle } from "#/components/ui/drawer";
import { useLiveTrack, useRadioStations } from "#/hooks/queries";
import { usePlayerStore } from "#/stores/player";
import { LiveIndicator } from "./LiveIndicator";
import { Transcript } from "./Transcript";
import { usePlaybackProgress } from "./usePlaybackProgress";
import { useRadioStream } from "./useRadioStream";
import { useTrackStream } from "./useTrackStream";

const marker = "mySoundPlayerOpen";
const radioError =
	"Could not play this radio station. The stream may be offline or unsupported by your browser.";

function formatTime(seconds: number) {
	const time = Number.isFinite(seconds) ? Math.floor(seconds) : 0;
	return `${Math.floor(time / 60)}:${String(time % 60).padStart(2, "0")}`;
}

type PlayerView = "mini" | "full";

function PlayerSubtitle({
	view,
	live,
	loading,
	artist,
	colored,
	error,
	coverColor,
	coverTextColor,
}: {
	view: PlayerView;
	live: boolean;
	loading: boolean;
	artist: string;
	colored: boolean;
	error: boolean;
	coverColor: string | null;
	coverTextColor: string | null;
}) {
	if (view === "mini") {
		if (error)
			return (
				<span
					role="alert"
					className={`block truncate text-xs ${colored ? "text-inherit" : "text-destructive"}`}
				>
					Couldn't play
				</span>
			);
		if (live)
			return (
				<LiveIndicator
					backgroundColor={coverColor}
					textColor={coverTextColor}
				/>
			);
		return (
			<span
				className={`block truncate text-xs ${colored ? "text-inherit opacity-70" : "text-muted-foreground"}`}
			>
				{loading ? "Loading audio..." : artist}
			</span>
		);
	}
	if (live)
		return (
			<div className="mt-2">
				<LiveIndicator
					backgroundColor={coverColor}
					textColor={coverTextColor}
				/>
			</div>
		);
	return (
		<p
			className={colored ? "text-inherit opacity-70" : "text-muted-foreground"}
		>
			{artist}
		</p>
	);
}

function PlayerError({
	live,
	onRetry,
}: {
	live: boolean;
	onRetry: () => void;
}) {
	return (
		<p role="alert">
			{live ? radioError : "Could not play this track."}{" "}
			<button type="button" className="underline" onClick={onRetry}>
				Try again
			</button>
		</p>
	);
}

export function Player() {
	const audioRef = useRef<HTMLAudioElement>(null);
	const [expanded, setExpanded] = useState(false);
	const track = usePlayerStore((state) => state.track);
	const radioStation = usePlayerStore((state) => state.radioStation);
	const status = usePlayerStore((state) => state.status);
	const playing = usePlayerStore((state) => state.playing);
	const currentTime = usePlayerStore((state) => state.currentTime);
	const duration = usePlayerStore((state) => state.duration);
	const coverColor = usePlayerStore((state) => state.coverColor);
	const coverTextColor = usePlayerStore((state) => state.coverTextColor);
	const setCover = usePlayerStore((state) => state.setCover);
	// The store keeps a snapshot, so follow the live cover as it changes.
	const trackCover = useLiveTrack(track)?.display_cover_url;
	const radioQuery = useRadioStations();
	const matchingStation = radioQuery.data?.pages
		.flatMap((page) => page.stations)
		.find((station) => station.id === radioStation?.id);
	const cover = radioStation
		? matchingStation
			? matchingStation.cover_url
			: radioStation.cover_url
		: trackCover;

	useEffect(() => {
		setCover(cover);
		return () => setCover(null);
	}, [cover, setCover]);

	const radioStream = useRadioStream(audioRef);
	const trackStream = useTrackStream(audioRef);
	usePlaybackProgress(audioRef);
	const live = !!radioStation;
	const { toggle, retry } = live ? radioStream : trackStream;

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
	const title = radioStation?.name || track?.title || "Untitled track";
	const playerColors =
		coverColor && coverTextColor
			? { backgroundColor: coverColor, color: coverTextColor }
			: undefined;
	const art = { url: cover, fallbackIcon: live ? Radio : undefined };
	const subtitle = {
		live,
		loading: status === "loading",
		artist: track?.artist || "Unknown artist",
		colored: !!coverColor,
		error: status === "error",
		coverColor,
		coverTextColor,
	};
	const failed = status === "error";
	return (
		<>
			<audio
				ref={audioRef}
				aria-label={`Audio player for ${title}`}
				src={trackStream.src}
				{...(live ? undefined : trackStream.events)}
			/>
			{(track || radioStation) && (
				<div
					style={playerColors}
					className="fixed inset-x-2 bottom-[calc(4rem+env(safe-area-inset-bottom,0px))] z-30 mx-auto overflow-hidden rounded-lg border border-border/70 bg-card/95 text-card-foreground shadow-xl shadow-black/10 backdrop-blur-xl md:inset-x-auto md:right-2 md:bottom-4 md:left-[calc(var(--sidebar-width,260px)+0.5rem)] md:w-[calc(100%-var(--sidebar-width,260px)-1rem)] md:mx-0"
				>
					<div className="relative flex items-center gap-2 px-2 pt-2 pb-1">
						<button
							type="button"
							onClick={open}
							className="flex min-w-0 flex-1 items-center gap-2 text-left"
							aria-label={`Open player for ${title}`}
						>
							<AlbumArt {...art} className="size-12 rounded-md" />
							<span className="min-w-0">
								<span className="block truncate text-sm font-semibold">
									{title}
								</span>
								<PlayerSubtitle view="mini" {...subtitle} />
							</span>
						</button>
						<Button
							type="button"
							onClick={failed ? retry : toggle}
							disabled={status !== "ready" && !failed}
							aria-label={failed ? "Try again" : playing ? "Pause" : "Play"}
							size="icon"
							style={
								playerColors
									? {
											backgroundColor: playerColors.color,
											color: playerColors.backgroundColor,
										}
									: undefined
							}
							className="shrink-0"
						>
							{failed ? <RotateCcw /> : playing ? <Pause /> : <Play />}
						</Button>
					</div>
					{track && (
						<div className="relative px-2 pb-1">
							<div
								className={`h-0.5 overflow-hidden rounded-full ${
									playerColors ? "bg-current/30" : "bg-muted"
								}`}
							>
								<div
									className={`h-full rounded-full ${
										playerColors ? "bg-current" : "bg-primary"
									}`}
									style={{
										width: `${duration > 0 ? Math.min(100, (currentTime / duration) * 100) : 0}%`,
									}}
								/>
							</div>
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
					style={playerColors}
					className="h-dvh max-h-dvh rounded-none border-0 bg-background px-6 pb-[calc(2rem+env(safe-area-inset-bottom,0px))] pt-[calc(1rem+env(safe-area-inset-top,0px))] [--drawer-content-max-height:100dvh] [--drawer-content-height:100dvh]"
				>
					<div className="relative mx-auto flex w-full max-w-lg items-center">
						<Button
							type="button"
							onClick={close}
							variant="ghost"
							size="icon"
							aria-label="Close player"
						>
							<ChevronDown />
						</Button>
						<DrawerTitle className="flex-1 text-center text-sm font-medium text-inherit">
							Now playing
						</DrawerTitle>
						<span className="w-10" />
					</div>
					<div className="relative mx-auto flex w-full max-w-lg flex-1 flex-col gap-8 overflow-y-auto py-8">
						<AlbumArt
							{...art}
							className="mx-auto aspect-square w-full max-h-[45vh] max-w-[45vh] rounded-[2rem] shadow-xl"
						/>
						<div className="text-center">
							<h2 className="text-2xl font-bold break-words">{title}</h2>
							<PlayerSubtitle view="full" {...subtitle} />
						</div>
						{!live && (
							<div>
								<input
									aria-label="Seek"
									type="range"
									min={0}
									max={duration || 0}
									step="any"
									value={Math.min(currentTime, duration || 0)}
									disabled={!duration}
									style={
										{
											"--seek-progress": `${duration > 0 ? Math.min(100, Math.max(0, (currentTime / duration) * 100)) : 0}%`,
										} as CSSProperties
									}
									onChange={(event) => {
										if (audioRef.current)
											audioRef.current.currentTime = Number(event.target.value);
									}}
									className="player-seek"
								/>
								<div
									className={`flex justify-between text-sm ${coverColor ? "text-inherit" : "text-muted-foreground"}`}
								>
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
								style={
									playerColors
										? {
												backgroundColor: playerColors.color,
												color: playerColors.backgroundColor,
											}
										: undefined
								}
								className="size-14"
							>
								{playing ? <Pause /> : <Play />}
							</Button>
						</div>
						{expanded && track?.id && !live && (
							<Transcript
								key={track.id}
								trackId={track.id}
								currentTime={currentTime}
								duration={duration}
								seek={(seconds) => {
									if (audioRef.current) {
										audioRef.current.currentTime = seconds;
										usePlayerStore.setState({ currentTime: seconds });
									}
								}}
							/>
						)}
						{status === "loading" && <output>Loading audio...</output>}
						{status === "error" && <PlayerError live={live} onRetry={retry} />}
					</div>
				</DrawerContent>
			</Drawer>
		</>
	);
}
