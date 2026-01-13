"use client";

import { useState } from "react";
import type { Platform } from "@/types/build";

const platforms = ["Github", "CNB", "Vercel", "Cloudflare"] as const;

const platformConfig: Record<Platform, { label: string; className: string }> = {
  Github: {
    className:
      "btn before:mr-2 before:w-4 before:h-4 before:content-[''] before:mask-[url(/icons/github.svg)] before:mask-contain before:bg-current",
    label: "GitHub",
  },
  Cloudflare: {
    className:
      "btn before:mr-2 before:w-4 before:h-4 before:content-[''] before:mask-[url(/icons/cloudflare.svg)] before:mask-contain before:bg-current",
    label: "Cloudflare",
  },
  CNB: {
    className:
      "btn before:mr-2 before:w-4 before:h-4 before:content-[''] before:mask-[url(/icons/cloudnativebuild.svg)] before:mask-contain before:bg-current",
    label: "CNB",
  },
  Vercel: {
    className:
      "btn before:mr-2 before:w-4 before:h-4 before:content-[''] before:mask-[url(/icons/vercel.svg)] before:mask-contain before:bg-current",
    label: "Vercel",
  },
};

type FilterProps = {
  onChange: (platform?: string) => void;
};

export default function Filter({ onChange }: FilterProps) {
  const [checked, setChecked] = useState<string>("all");
  return (
    <form
      className="filter"
      onChange={(e) => {
        const formData = new FormData(e.currentTarget);
        const platform = formData.get("platform");
        setChecked(platform as string);
        onChange(platform as string);
      }}
    >
      <input
        className="btn filter-reset"
        type="radio"
        name="platform"
        aria-label="All"
        id="reset"
        value="all"
      />
      {platforms.map((p) => {
        const className = platformConfig[p].className;
        return (
          <input
            key={p}
            value={p}
            className={`${className} ${checked === p ? "bg-neutral" : ""}`}
            type="radio"
            name="platform"
            aria-label={platformConfig[p].label}
          />
        );
      })}
    </form>
  );
}
