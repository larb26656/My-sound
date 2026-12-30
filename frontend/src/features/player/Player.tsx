import { ChevronDown, Pause, Play, Radio } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { AlbumArt } from "#/components/AlbumArt";
import { Button } from "#/components/ui/button";
import { Drawer, DrawerContent, DrawerTitle } from "#/components/ui/drawer";
import { useLiveTrack } from "#/hooks/queries";
import { usePlayerStore } from "#/stores/player";
import { LiveIndicator } from "./LiveIndicator";
import GradientASCII from "./GradientASCII";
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
}: {
  view: PlayerView;
  live: boolean;
  loading: boolean;
  artist: string;
}) {
  if (view === "mini") {
    if (live) return <LiveIndicator />;
    return (
      <span className="block truncate text-sm text-muted-foreground">
        {loading ? "Loading audio..." : artist}
      </span>
    );
  }
  if (live)
    return (
      <div className="mt-2">
        <LiveIndicator />
      </div>
    );
  return <p className="text-muted-foreground">{artist}</p>;
}

function PlayerError({
  view,
  live,
  onRetry,
}: {
  view: PlayerView;
  live: boolean;
  onRetry: () => void;
}) {
  const mini = view === "mini";
  const Container = mini ? "div" : "p";
  const trackError = mini
    ? "Could not play this track. Please try again."
    : "Could not play this track.";
  return (
    <Container
      role="alert"
      className={mini ? "px-3 pb-2 text-sm text-destructive" : undefined}
    >
      {live ? radioError : trackError}{" "}
      <button type="button" className="underline" onClick={onRetry}>
        Try again
      </button>
    </Container>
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
  // The store keeps a snapshot, so follow the live cover as it changes.
  const cover = useLiveTrack(track)?.display_cover_url;

  const radioStream = useRadioStream(audioRef);
  const trackStream = useTrackStream(audioRef);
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
  const art = { url: cover, fallbackIcon: live ? Radio : undefined };
  const subtitle = {
    live,
    loading: status === "loading",
    artist: track?.artist || "Unknown artist",
  };
  return (
    <>
      <audio
        ref={audioRef}
        aria-label={`Audio player for ${title}`}
        src={trackStream.src}
        {...(live ? undefined : trackStream.events)}
      />
      {(track || radioStation) && (
        <div className="fixed inset-x-4 bottom-[calc(5.25rem+env(safe-area-inset-bottom,0px))] z-30 mx-auto overflow-hidden rounded-2xl border border-border/70 bg-card/95 text-card-foreground shadow-xl shadow-black/10 backdrop-blur-xl md:inset-x-auto md:right-4 md:bottom-4 md:left-[calc(var(--sidebar-width,260px)+1rem)] md:w-[calc(100%-var(--sidebar-width,260px)-2rem)] md:mx-0">
          {playing && (
            <div
              aria-hidden="true"
              className="pointer-events-none absolute inset-0"
            >
              <GradientASCII style={{ opacity: 0.3 }} />
            </div>
          )}
          <div className="relative flex items-center gap-3 p-3">
            <button
              type="button"
              onClick={open}
              className="flex min-w-0 flex-1 items-center gap-3 text-left"
              aria-label={`Open player for ${title}`}
            >
              <AlbumArt {...art} className="size-12 rounded-xl" />
              <span className="min-w-0">
                <span className="block truncate font-semibold">{title}</span>
                <PlayerSubtitle view="mini" {...subtitle} />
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
            <div className="relative px-3 pb-3">
              <div className="h-1 overflow-hidden rounded-full bg-muted">
                <div
                  className="h-full rounded-full bg-primary"
                  style={{
                    width: `${duration > 0 ? Math.min(100, (currentTime / duration) * 100) : 0}%`,
                  }}
                />
              </div>
            </div>
          )}
          {status === "error" && (
            <PlayerError view="mini" live={live} onRetry={retry} />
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
              <PlayerError view="full" live={live} onRetry={retry} />
            )}
          </div>
        </DrawerContent>
      </Drawer>
    </>
  );
}
