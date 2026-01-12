import type { Platform } from "@/types/build";

interface PlatformIconProps {
  platform: Platform;
  className?: string;
}

const platformConfig: Record<Platform, { icon: string; label: string }> = {
  github: { icon: "/icons/github.svg", label: "GitHub" },
  cloudflare: { icon: "/icons/cloudflare.svg", label: "Cloudflare" },
  cnb: { icon: "/icons/cloudnativebuild.svg", label: "CNB" },
  vercel: { icon: "/icons/vercel.svg", label: "Vercel" },
};

export default function PlatformIcon({
  platform,
  className = "",
}: PlatformIconProps) {
  const config = platformConfig[platform];

  return (
    <div className={`flex items-center gap-2 ${className}`}>
      <div className={`rounded-md bg-muted`}>
        <div
          className="w-4 h-4 bg-white"
          style={{
            maskImage: `url(${config.icon})`,
            maskRepeat: "no-repeat",
            maskSize: "contain",
            WebkitMaskImage: `url(${config.icon})`,
          }}
        />
      </div>
      <span className="text-sm text-muted-foreground">{config.label}</span>
    </div>
  );
}

export const getPlatformLabel = (platform: Platform) =>
  platformConfig[platform].label;
