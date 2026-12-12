import { createRoot } from "react-dom/client";
import { useState } from "react";
import { Home } from "./Home";
import { Fleet } from "./Fleet";
import { Details } from "./Details";
import { Compare } from "./Compare";
import { Request } from "./Request";
import { Failure } from "./Failure";
import { Missing } from "./Missing";
import { ComparisonCount } from "./Cards";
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
function App(page: Page) {
  const [count, setCount] = useState(page.Count);
  const links = [
    ["/", "Showroom"],
    ["/models", "Our Fleet"],
    ["/compare", "Compare (" + count + ")"],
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
      <main className="main-content">
        <ComparisonCount.Provider value={setCount}>
          <Content {...page} />
        </ComparisonCount.Provider>
      </main>
      <footer className="footer">
        <p>© 2026 Hakamada & Nicacio Car Rentals. All rights reserved.</p>
      </footer>
    </>
  );
}
const page: Page = JSON.parse(
  document.getElementById("page-data")!.textContent!,
);
createRoot(document.getElementById("root")!).render(<App {...page} />);
