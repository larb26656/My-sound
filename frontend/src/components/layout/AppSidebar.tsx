import { Link, useRouterState } from "@tanstack/react-router";
import {
  House,
  Library,
  ListMusic,
  Music2,
  PanelLeftClose,
  PanelLeftOpen,
  Radio,
  Settings,
  X,
} from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { AppLogo } from "#/components/AppLogo";
import { Button, buttonVariants } from "#/components/ui/button";
import { ThemeToggle } from "./ThemeToggle";

type NavItemProps = Omit<
  ComponentProps<typeof Link>,
  "children" | "className"
> & {
  active: boolean;
  children: ReactNode;
  className?: string;
};

function NavItem({ active, children, className, ...linkProps }: NavItemProps) {
  return (
    <Link
      {...linkProps}
      className={buttonVariants({
        variant: active ? "secondary" : "ghost",
        className: `h-11 w-full justify-start ${className ?? ""}`,
      })}
    >
      {children}
    </Link>
  );
}

export function AppSidebar({
  collapsed = false,
  onToggle,
  onClose,
}: {
  collapsed?: boolean;
  onToggle?: () => void;
  onClose?: () => void;
}) {
  const path = useRouterState({ select: (state) => state.location.pathname });
  return (
    <aside
      className={`flex h-full flex-col bg-card pt-[max(1.75rem,env(safe-area-inset-top,0px))] pb-[max(1.75rem,env(safe-area-inset-bottom,0px))] ${collapsed ? "px-2" : "px-5"}`}
    >
      <div
        className={`flex items-center ${collapsed ? "flex-col gap-3" : "justify-between"}`}
      >
        <Link
          to="/"
          onClick={onClose}
          aria-label="my sound"
          className={`hidden items-center gap-2 text-left text-xl font-bold tracking-tight ${collapsed ? "" : "md:flex"}`}
        >
          <AppLogo />
          <span>My Sound</span>
        </Link>
        {onToggle && (
          <Button
            variant="ghost"
            size="icon-sm"
            onClick={onToggle}
            aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
            title={collapsed ? "Expand sidebar" : "Collapse sidebar"}
          >
            {collapsed ? <PanelLeftOpen /> : <PanelLeftClose />}
          </Button>
        )}
        {onClose && (
          <Button
            variant="ghost"
            size="icon-sm"
            onClick={onClose}
            aria-label="Close menu"
            className="ml-auto"
          >
            <X />
          </Button>
        )}
      </div>
      <nav
        className={`mt-3 flex flex-col gap-1 ${collapsed ? "[&_a]:justify-center [&_a]:gap-0 [&_a]:!px-0" : ""}`}
        aria-label="Main navigation"
      >
        <NavItem
          onClick={(event) => {
            if (
              path === "/" &&
              event.button === 0 &&
              !event.metaKey &&
              !event.ctrlKey &&
              !event.shiftKey &&
              !event.altKey
            ) {
              event.preventDefault();
              window.scrollTo({ top: 0, behavior: "smooth" });
            }
            onClose?.();
          }}
          to="/"
          active={path === "/"}
          activeOptions={{ exact: true }}
        >
          <House data-icon="inline-start" />
          <span className={collapsed ? "sr-only" : ""}>Home</span>
        </NavItem>
        <NavItem onClick={onClose} to="/tracks" active={path === "/tracks"}>
          <Music2 data-icon="inline-start" />
          <span className={collapsed ? "sr-only" : ""}>Tracks</span>
        </NavItem>
        <NavItem
          onClick={onClose}
          to="/playlists"
          active={path === "/playlists" || path.startsWith("/playlist/")}
        >
          <ListMusic data-icon="inline-start" />
          <span className={collapsed ? "sr-only" : ""}>Playlists</span>
        </NavItem>
        <NavItem onClick={onClose} to="/radio" active={path === "/radio"}>
          <Radio data-icon="inline-start" />
          <span className={collapsed ? "sr-only" : ""}>Radio</span>
        </NavItem>
        <NavItem
          onClick={onClose}
          to="/collections"
          active={path === "/collections" || path.startsWith("/collections/")}
        >
          <Library data-icon="inline-start" />
          <span className={collapsed ? "sr-only" : ""}>Collections</span>
        </NavItem>
      </nav>
      <div
        className={`mt-auto flex flex-col gap-1 pt-4 ${collapsed ? "items-center [&_a]:justify-center [&_a]:gap-0 [&_a]:!px-0" : ""}`}
      >
        <ThemeToggle compact={collapsed} />
        <NavItem onClick={onClose} to="/settings" active={path === "/settings"}>
          <Settings data-icon="inline-start" />
          <span className={collapsed ? "sr-only" : ""}>Settings</span>
        </NavItem>
      </div>
    </aside>
  );
}
