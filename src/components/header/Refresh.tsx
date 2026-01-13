"use client";

import { useQueryClient } from "@tanstack/react-query";
import { RefreshCw } from "lucide-react";
import { useState } from "react";

export default function Refresh() {
  const [refreshing, setRefresh] = useState(false);
  const client = useQueryClient();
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
          await client.invalidateQueries({
            queryKey: ["projects"],
          });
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
