import { createFileRoute, Outlet } from "@tanstack/react-router";
import type { CSSProperties } from "react";
import { AppSidebar } from "#/components/layout/AppSidebar";
import { Player } from "#/features/player/Player";
import { useSidebarStore } from "#/stores/sidebar";

export const Route = createFileRoute("/_app/_shell")({
  component: SidebarLayout,
});

function SidebarLayout() {
  const collapsed = useSidebarStore((state) => state.collapsed);
  const toggleSidebar = useSidebarStore((state) => state.toggle);
  return (
    <div
      style={
        { "--sidebar-width": collapsed ? "72px" : "260px" } as CSSProperties
      }
      className={`min-h-screen bg-background text-foreground motion-safe:transition-[grid-template-columns] motion-safe:duration-300 motion-safe:ease-out md:grid ${collapsed ? "md:grid-cols-[72px_minmax(0,1fr)]" : "md:grid-cols-[260px_minmax(0,1fr)]"}`}
    >
      <div className="sticky top-0 hidden h-screen border-r md:block">
        <AppSidebar collapsed={collapsed} onToggle={toggleSidebar} />
      </div>
      <main className="min-w-0 dark:bg-background">
        <Outlet />
        <Player />
      </main>
    </div>
  );
}
