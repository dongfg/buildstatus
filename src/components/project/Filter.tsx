"use client";

import { useState } from "react";
import type { Platform } from "@/types/build";

const platforms = ["github", "cnb", "vercel", "cloudflare"] as const;

const platformConfig: Record<Platform, { label: string; className: string }> = {
  github: {
    className:
      "btn before:mr-2 before:w-4 before:h-4 before:content-[''] before:mask-[url(/icons/github.svg)] before:mask-contain before:bg-current",
    label: "GitHub",
  },
  cloudflare: {
    className:
      "btn before:mr-2 before:w-4 before:h-4 before:content-[''] before:mask-[url(/icons/cloudflare.svg)] before:mask-contain before:bg-current",
    label: "Cloudflare",
  },
  cnb: {
    className:
      "btn before:mr-2 before:w-4 before:h-4 before:content-[''] before:mask-[url(/icons/cloudnativebuild.svg)] before:mask-contain before:bg-current",
    label: "CNB",
  },
  vercel: {
    className:
      "btn before:mr-2 before:w-4 before:h-4 before:content-[''] before:mask-[url(/icons/vercel.svg)] before:mask-contain before:bg-current",
    label: "Vercel",
  },
};

export default function Filter() {
  const [checked, setChecked] = useState<string>();
  return (
    <form
      className="filter"
      onChange={(e) => {
        const formData = new FormData(e.currentTarget);
        const platform = formData.get("platform");
        if (platform) {
          setChecked(platform as string);
        } else {
          setChecked(undefined);
        }
      }}
    >
      <input
        className="btn filter-reset"
        type="radio"
        name="platform"
        aria-label="All"
        id="reset"
        value=""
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
