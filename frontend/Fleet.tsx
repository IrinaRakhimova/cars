import type { FleetData } from "./types";
import { Cards } from "./Cards";
export function Fleet(data: FleetData) {
  return (
    <div className="left-content-stream">
      <div className="split-wrapper-padding fleet-page-content">
        <h2 className="section-title">Explore Available Fleet</h2>
        <form action="/models" method="GET" className="controls-panel">
          <input
            type="text"
            name="search"
            id="searchFilter"
            defaultValue={data.SearchQuery}
            placeholder="Search elite assets (e.g., BMW, Audi, Sedan)..."
          />

          <select
            id="engineOptions"
            name="engine"
            defaultValue={data.EngineFilter}
          >
            <option value="">Engine</option>
            {data.EngineOptions.map((value) => (
              <option key={value}>{value}</option>
            ))}
          </select>

          <select id="yearOptions" name="year" defaultValue={data.YearFilter}>
            <option value="">Year</option>
            {data.YearOptions.map((value) => (
              <option key={value}>{value}</option>
            ))}
          </select>
          <button type="submit">Search</button>
        </form>

        <div className="fleet-grid" id="mainFleetGrid">
          <Cards cars={data.Cars} compared={data.ComparedCars} />
        </div>
      </div>
    </div>
  );
}
