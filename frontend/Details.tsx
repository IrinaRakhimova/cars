import type { DetailsData } from "./types";
import { CompareButton } from "./Cards";
export function Details(data: DetailsData) {
  return (
    <div className="modal-overlay car-detail-layout">
      <div className="modal-image-panel" id="modalImagePanel">
        <img
          src={`http://localhost:3000/api/images/${data.Car.image}`}
          alt={data.Car.name}
        />
      </div>
      <div className="modal-content-panel">
        <a
          href="/models"
          className="close-modal-btn"
          aria-label="Close car details"
        ></a>
        <div className="panel-view-state active-slice" id="sliceSpecsView">
          <div>
            <p className="car-detail-eyebrow">
              Hakamada & Nicacio Fleet Selection
            </p>
            <h3 id="modalUnitTitle" className="car-detail-title">
              {data.Car.name}
            </h3>

            <h4>Specification</h4>
            <ul className="modal-specs-list">
              <li>
                <strong>Engine:</strong> {data.Car.specifications.engine}
              </li>
              <li>
                <strong>Horsepower:</strong>{" "}
                {data.Car.specifications.horsepower} HP
              </li>
              <li>
                <strong>Transmission:</strong>{" "}
                {data.Car.specifications.transmission}
              </li>
              <li>
                <strong>Drivetrain:</strong>{" "}
                {data.Car.specifications.drivetrain}
              </li>
            </ul>

            <h4>Manufacturer</h4>
            <ul className="modal-specs-list">
              <li>
                <strong>Manufacturer's name:</strong> {data.Manufacturer.name}
              </li>
              <li>
                <strong>Country:</strong> {data.Manufacturer.country}
              </li>
              <li>
                <strong>Founding year:</strong> {data.Manufacturer.foundingYear}
              </li>
            </ul>

            <form
              id="rentalSelection"
              className="calculator-zone"
              action={`/models/${data.Car.id}`}
              method="GET"
            >
              <label htmlFor="rentalDaysSelect">Select Rental Period</label>
              <select
                id="rentalDaysSelect"
                name="days"
                defaultValue={data.Days}
                onChange={(event) => event.currentTarget.form?.requestSubmit()}
              >
                {data.RentalPeriods.map((period) => (
                  <option key={period.Days} value={period.Days}>
                    {period.Label}
                  </option>
                ))}
              </select>
              <div className="price-summary-row" id="priceDisplayRow">
                <span className="estimated-total-label">Estimated Total:</span>
                <span
                  id="estimatedTotalAmount"
                  className="estimated-total-amount"
                >
                  {data.EstimatedTotal}
                </span>
              </div>
            </form>
          </div>
          <div className="detail-actions">
            <CompareButton id={data.Car.id} selected={data.IsCompared} large />
            <a
              href={`/models/${data.Car.id}/request?days=${data.Days}`}
              className="btn-luxury request-action"
              id="modalSubmitButton"
            >
              REQUEST
            </a>
          </div>
        </div>
      </div>
    </div>
  );
}
