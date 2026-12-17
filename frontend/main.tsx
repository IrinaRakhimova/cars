import { createRoot } from "react-dom/client";
import { Navigation, useNavigation } from "./navigation";
import { Home } from "./Home";
import { Fleet } from "./Fleet";
import { Details } from "./Details";
import { Compare } from "./Compare";
import { Request } from "./Request";
import { Failure } from "./Failure";
import { Missing } from "./Missing";
import { ComparisonCount } from "./Cards";
import { Chat } from "./Chat";
import type { Page } from "./types";

function Content(page: Page) {
  switch (page.Page) {
    case "home":
      return <Home {...page.Data} />;
    case "fleet":
      return <Fleet {...page.Data} />;
    case "details":
      return <Details {...page.Data} />;
    case "compare":
      return <Compare {...page.Data} />;
    case "request":
      return <Request {...page.Data} />;
    case "missing":
      return <Missing />;
    case "error":
      return <Failure />;
  }
}
function App(initial: Page) {
  const { page, navigate, setCount, pending, revision } =
    useNavigation(initial);
  const links = [
    ["/", "Showroom"],
    ["/models", "Our Fleet"],
    ["/compare", "Compare (" + page.Count + ")"],
  ];
  return (
    <>
      <header>
        <a href="/">
          <img
            src="/assets/logo.png"
            alt="Hakamada & Nicacio Logo"
            className="brand-logo"
          />
        </a>
        <p>Premium Fleet Concierge</p>
        <nav className="nav-tabs-wrapper">
          {links.map(([href, label]) => {
            const active =
              location.pathname === href ||
              location.pathname.startsWith(href + "/");
            return (
              <a
                key={href}
                href={href}
                className={active ? "nav-tab-item active-tab" : "nav-tab-item"}
              >
                {label}
              </a>
            );
          })}
        </nav>
      </header>
      <main className="main-content" aria-busy={pending}>
        <Navigation.Provider value={navigate}>
          <ComparisonCount.Provider value={setCount}>
            <Content key={revision} {...page} />
          </ComparisonCount.Provider>
        </Navigation.Provider>
      </main>
      <footer className="footer">
        <p>© 2026 Hakamada & Nicacio Car Rentals. All rights reserved.</p>
      </footer>
      <Chat />
    </>
  );
}
const page: Page = JSON.parse(
  document.getElementById("page-data")!.textContent!,
);
createRoot(document.getElementById("root")!).render(<App {...page} />);
