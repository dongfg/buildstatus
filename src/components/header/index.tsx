import { Activity, LogIn, LogOut } from "lucide-react";
import { auth0 } from "@/lib/auth0";
import Refresh from "./Refresh";

export default async function Header() {
  const session = await auth0.getSession();

  return (
    <header className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-8">
      <div className="flex items-center gap-3 mb-2">
        <div className="p-2 rounded-lg bg-primary/10">
          <Activity className="w-6 h-6 text-primary" />
        </div>
        <h1 className="text-2xl font-bold text-foreground">CI/CD Dashboard</h1>
      </div>

      <div className="flex items-center gap-2">
        {session ? (
          <>
            <Refresh />
            <a className="btn" href="/auth/logout">
              <LogOut className="w-4 h-4" />
              Logout
            </a>
          </>
        ) : (
          <a className="btn" href="/auth/login">
            <LogIn className="w-4 h-4" />
            Login
          </a>
        )}
      </div>
    </header>
  );
}
