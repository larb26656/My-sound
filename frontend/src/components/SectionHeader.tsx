import type { ReactNode } from "react";

type SectionHeaderProps = {
  title: string;
  id: string;
  className?: string;
  action?: ReactNode;
};

export function SectionHeader({
  title,
  id,
  className,
  action,
}: SectionHeaderProps) {
  return (
    <div
      className={`mb-3 flex items-center justify-between gap-3 ${className ?? ""}`}
    >
      <h2 id={id} className="text-lg font-bold">
        {title}
      </h2>
      {action}
    </div>
  );
}
