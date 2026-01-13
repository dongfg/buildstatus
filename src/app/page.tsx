import Header from "@/components/header";
import Projects from "@/components/projects";
import Stats from "@/components/stats";

export default function Home() {
  return (
    <div className="min-h-screen bg-background">
      <div
        className="fixed inset-0 pointer-events-none"
        style={{ background: "var(--gradient-glow)" }}
      />
      <main className="relative z-10 container py-8 px-4 max-w-7xl mx-auto">
        <Header />
        <Stats />
        <Projects />
      </main>
    </div>
  );
}
