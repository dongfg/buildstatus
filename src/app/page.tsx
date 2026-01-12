import Header from "@/components/header";
import Project from "@/components/project";
import Filter from "@/components/project/Filter";
import Stats from "@/components/stats";

export default function Home() {
  const buildStatuses = ["success", "failure", "running", "pending"] as const;
  return (
    <div className="min-h-screen bg-background">
      <div
        className="fixed inset-0 pointer-events-none"
        style={{ background: "var(--gradient-glow)" }}
      />
      <main className="relative z-10 container py-8 px-4 max-w-7xl mx-auto">
        <Header />
        <Stats />
        <Filter />
        <div className="grid grid-cols-4 gap-4 mt-6">
          {Array.from({ length: 11 }, (_, index) =>
            String.fromCharCode(65 + index),
          ).map((c, idx) => (
            <div className="hover-3d" key={c}>
              <Project status={buildStatuses[idx % buildStatuses.length]} />
              <div></div>
              <div></div>
              <div></div>
              <div></div>
              <div></div>
              <div></div>
              <div></div>
              <div></div>
            </div>
          ))}
        </div>
      </main>
    </div>
  );
}
