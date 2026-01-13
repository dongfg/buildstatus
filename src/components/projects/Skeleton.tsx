function ProjectSkeleton() {
  return (
    <figure className="p-5 w-full rounded-2xl bg-neutral">
      <div className="flex justify-between items-start">
        <div className="flex flex-col">
          <div className="skeleton h-6 w-28"></div>
          <div className="skeleton h-4 w-40 mt-2"></div>
        </div>
        <div className="skeleton h-6 w-28"></div>
      </div>
      <div className="flex justify-between pt-4">
        <div className="skeleton h-4 w-18"></div>
        <div className="flex items-center gap-1.5 text-sm text-muted-foreground ml-2">
          <div className="skeleton h-4 w-18"></div>
        </div>
        <div className="skeleton h-4 w-28 ml-auto"></div>
      </div>

      <div className="flex items-center pt-4 gap-4 text-sm">
        <div className="flex items-center gap-1.5 text-muted-foreground">
          <div className="skeleton h-4 w-20"></div>
        </div>
        <div className="skeleton h-4 w-20"></div>
      </div>

      <div className="divider m-0.5"></div>
      <div className="flex items-end justify-between gap-4">
        <div className="flex flex-col">
          <div className="skeleton h-10 w-28"></div>
        </div>
        <div className="flex flex-col items-end gap-1">
          <div className="flex items-center gap-1 text-xs text-muted-foreground">
            <div className="skeleton h-4 w-28"></div>
          </div>
          <p className="text-xs text-muted-foreground">
            <div className="skeleton h-4 w-28"></div>
          </p>
        </div>
      </div>
    </figure>
  );
}

export default function Skeleton() {
  return (
    <div className="grid grid-cols-3 gap-4 mt-6">
      {Array.from({ length: 11 }, (_, index) =>
        String.fromCharCode(65 + index),
      ).map((p) => (
        <ProjectSkeleton key={p} />
      ))}
    </div>
  );
}
