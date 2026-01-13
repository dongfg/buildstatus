"use client";

import { RefreshCw } from "lucide-react";
import { useState } from "react";
import { useProjectsData } from "@/hooks/useProjectsData";

export default function Refresh() {
  const [refreshing, setRefresh] = useState(false);
  const { manualRefresh } = useProjectsData();
  return (
    <button
      type="button"
      className="btn"
      onClick={async () => {
        if (refreshing) {
          return;
        }
        setRefresh(true);
        try {
          await manualRefresh();
        } finally {
          setRefresh(false);
        }
      }}
    >
      <RefreshCw className={`w-4 h-4 ${refreshing ? "animate-spin" : ""}`} />
      Refresh
    </button>
  );
}
