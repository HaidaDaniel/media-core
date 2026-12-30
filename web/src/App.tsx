// The route table: the login screen for anonymous visitors and the shell
// for the live session. Route state lives in the URL; there is no global
// state framework.
import type { JSX } from "react";
import { BrowserRouter, Navigate, Route, Routes, useLocation } from "react-router-dom";
import { AuthProvider, useAuth } from "./auth/AuthContext";
import { QuickAddPage } from "./add/QuickAddPage";
import { LoginPage } from "./auth/LoginPage";
import { LibraryPage } from "./library/LibraryPage";
import { HistoryPage } from "./history/HistoryPage";
import { ActivityPage } from "./activity/ActivityPage";
import { ContentPage } from "./content/ContentPage";
import { WatchOverviewPage } from "./content/WatchHistory";
import { NotFoundPage } from "./shell/Placeholders";
import { EditionPage } from "./edition/EditionPage";
import { Shell } from "./shell/Shell";
import { Reader } from "./reader/Reader";
import { WorkPage } from "./work/WorkPage";

function RequireAuth(): JSX.Element {
  const { pathname } = useLocation();
  const { status } = useAuth();
  if (status === "inspecting") {
    return <p className="shell-loading">Checking session…</p>;
  }
  if (status === "anonymous") {
    // Keep the pinned book URL through login without a user-supplied redirect.
    if (pathname.startsWith("/read/") || pathname === "/history") return <LoginPage />;
    return <Navigate to="/login" replace />;
  }
  return <Shell />;
}

function PublicOnly(): JSX.Element {
  const { status } = useAuth();
  if (status === "authenticated") {
    return <Navigate to="/" replace />;
  }
  return <LoginPage />;
}

export function App(): JSX.Element {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<PublicOnly />} />
          <Route path="/" element={<RequireAuth />}>
            <Route index element={<LibraryPage />} />
            <Route path="add" element={<QuickAddPage />} />
            <Route path="works/:id" element={<WorkPage />} />
            <Route path="editions/:id" element={<EditionPage />} />
            <Route path="history" element={<HistoryPage />} />
            <Route path="activity" element={<ActivityPage />} />
            <Route path="read/:edition/:provider/:source/:revision/:chapter" element={<Reader />} />
            <Route path="content" element={<ContentPage />} />
            <Route path="watching" element={<WatchOverviewPage />} />
            <Route path="*" element={<NotFoundPage />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  );
}
