import type { HomeData } from "./types";
import { Cards } from "./Cards";
export function Home(data: HomeData) {
  return (
    <div className="master-split-viewport" id="masterSplitContainer">
      <div className="left-content-stream">
        <div id="viewHome" className="view-frame active">
          <div className="home-hero-banner">
            <div className="hero-fade-overlay">
              <div className="hero-center-content">
                <h2 className="hero-welcome-text">Welcome to the Showroom</h2>
                <a href="/models" className="btn-explore-fleet">
                  Explore Entire Fleet
                </a>
              </div>
              <div className="hero-bottom-title-zone">
                <div className="container">
                  <h2 className="section-title hero-section-title">
                    Curated Masterpieces for You
                  </h2>
                </div>
              </div>
            </div>
          </div>
          <div className="container recommendations-container">
            <p className="recommendation-note">
              {data.HasVisitHistory ? (
                <>Inspired by the cars you recently viewed.</>
              ) : (
                <>
                  Explore our newest selections. Your recommendations will adapt
                  as you view cars.
                </>
              )}
            </p>
            <div className="horizontal-roll" id="homepageRecommendationsGrid">
              <Cards
                cars={data.Recommendations}
                compared={data.ComparedCars}
                recommended
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
