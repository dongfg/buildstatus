"use client";
import { useEffect, useState } from "react";
import { useProjectsData } from "@/hooks/useProjectsData";
import Project from "../project";
import Filter from "../project/Filter";
import Skeleton from "./Skeleton";

export default function Projects() {
  const [platform, setPlatform] = useState<string>();
  const [hydrated, setHydrated] = useState(false);
  const { projects, isFetching } = useProjectsData(
    hydrated ? platform : undefined,
  );
  useEffect(() => {
    setHydrated(true);
  }, []);

  return (
    <>
      <Filter onChange={setPlatform} />
      {hydrated && isFetching ? (
        <Skeleton />
      ) : (
        <div className="grid grid-cols-3 gap-4 mt-6">
          {(projects || []).map((p) => (
            <Project data={p} key={p.id} />
          ))}
        </div>
      )}
    </>
  );
}
