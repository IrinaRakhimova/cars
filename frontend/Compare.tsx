import type { CompareData } from "./types";
export function Compare(data: CompareData) {
  return (
    <section className="compare-page container">
      <div className="compare-heading">
        <div>
          <p className="request-eyebrow">Side-by-side review</p>
          <h1>Find your perfect drive</h1>
        </div>
        <p className="compare-heading-note">
          <strong>
            {data.Cars.length} of {data.MaximumCars}
          </strong>{" "}
          comparison slots filled
        </p>
      </div>

      {data.LimitReached ? (
        <>
          <p className="compare-limit-message" role="alert">
            You can compare a maximum of {data.MaximumCars} cars. Remove one
            before adding another.
          </p>
        </>
      ) : null}

      {data.Cars.length ? (
        <>
          <div
            className="compare-table-wrapper"
            tabIndex={0}
            aria-label="Car comparison table"
          >
            <table className="compare-table">
              <thead>
                <tr>
                  <th scope="col">
                    <span className="compare-feature-label">Feature</span>
                  </th>
                  {data.Cars.map((car) => (
                    <th key={car.id} scope="col">
                      <a
                        href={`/models/${car.id}`}
                        className="compare-car-heading"
                      >
                        <img
                          src={`http://localhost:3000/api/images/${car.image}`}
                          alt={car.name}
                        />
                        <span className="compare-car-year">
                          {car.year} model
                        </span>
                        <span className="compare-car-name">{car.name}</span>
                      </a>
                      <form action={`/compare/${car.id}/remove`} method="POST">
                        <button
                          type="submit"
                          className="compare-remove-button"
                          aria-label={`Remove ${car.name} from comparison`}
                        >
                          <span aria-hidden="true">&times;</span> Remove
                        </button>
                      </form>
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                <tr>
                  <th scope="row">Year</th>
                  {data.Cars.map((car) => (
                    <td key={car.id}>{car.year}</td>
                  ))}
                </tr>
                <tr>
                  <th scope="row">Engine</th>
                  {data.Cars.map((car) => (
                    <td key={car.id}>{car.specifications.engine}</td>
                  ))}
                </tr>
                <tr>
                  <th scope="row">Horsepower</th>
                  {data.Cars.map((car) => (
                    <td key={car.id}>{car.specifications.horsepower} HP</td>
                  ))}
                </tr>
                <tr>
                  <th scope="row">Transmission</th>
                  {data.Cars.map((car) => (
                    <td key={car.id}>{car.specifications.transmission}</td>
                  ))}
                </tr>
                <tr>
                  <th scope="row">Drivetrain</th>
                  {data.Cars.map((car) => (
                    <td key={car.id}>{car.specifications.drivetrain}</td>
                  ))}
                </tr>
              </tbody>
            </table>
          </div>
          {!data.LimitReached ? (
            <>
              <div className="compare-actions">
                <a href="/models" className="compare-fleet-link">
                  <span>+</span> Add another car
                </a>
              </div>
            </>
          ) : null}
        </>
      ) : (
        <>
          <div className="compare-empty-state">
            <div className="compare-empty-icon">
              <span></span>
              <span></span>
            </div>
            <h2>Your comparison is empty</h2>
            <p>
              Pick up to {data.MaximumCars} cars from the fleet and see their
              key specifications side by side.
            </p>
            <a href="/models" className="btn-explore-fleet">
              Explore the fleet
            </a>
          </div>
        </>
      )}
    </section>
  );
}
