"use client";

import { RefreshCw } from "lucide-react";
import { useRef, useState } from "react";
import { useProjectsData } from "@/hooks/useProjectsData";

export default function Refresh() {
  const [refreshing, setRefresh] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const inFlight = useRef(false);
  const { manualRefresh } = useProjectsData();

  const handleRefresh = async () => {
    if (inFlight.current) {
      return;
    }
    inFlight.current = true;
    setRefresh(true);
    setError(null);
    try {
      await manualRefresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "刷新失败");
    } finally {
      inFlight.current = false;
      setRefresh(false);
    }
  };

  return (
    <>
      {error ? (
        <span role="alert" className="text-error text-sm">
          {error}
        </span>
      ) : null}
      <button
        type="button"
        className="btn"
        disabled={refreshing}
        aria-busy={refreshing}
        onClick={handleRefresh}
      >
        <RefreshCw className={`w-4 h-4 ${refreshing ? "animate-spin" : ""}`} />
        Refresh
      </button>
    </>
  );
}
