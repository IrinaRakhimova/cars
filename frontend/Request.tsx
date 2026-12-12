import type { RequestData } from "./types";
export function Request(data: RequestData) {
  return (
    <div className="modal-overlay car-detail-layout">
      <div className="modal-image-panel">
        <img
          src={`http://localhost:3000/api/images/${data.Car.image}`}
          alt={data.Car.name}
        />
      </div>
      <div className="modal-content-panel">
        <a
          href="/models"
          className="close-modal-btn"
          aria-label="Close rental request"
        ></a>
        <div className="panel-view-state active-slice">
          {data.Submitted ? (
            <>
              <div className="request-success" role="status">
                <p className="request-eyebrow">Request received</p>
                <h1>Thank you, {data.CustomerName}</h1>
                <p>
                  We will call {data.CustomerPhone} to confirm your{" "}
                  {data.PeriodLabel} rental of the {data.Car.name}.
                </p>
                <div className="request-summary">
                  <span>Estimated total</span>
                  <strong>{data.EstimatedTotal}</strong>
                </div>
              </div>
              <a href="/models" className="btn-luxury request-action">
                Return to fleet
              </a>
            </>
          ) : (
            <>
              <div>
                <p className="request-eyebrow">Rental request</p>
                <h1 className="request-title">{data.Car.name}</h1>
                <div className="request-summary">
                  <span>{data.PeriodLabel}</span>
                  <strong>{data.EstimatedTotal}</strong>
                </div>

                {data.Error && (
                  <>
                    <p className="form-error" role="alert">
                      {data.Error}
                    </p>
                  </>
                )}

                <form
                  id="customerRequest"
                  action={`/models/${data.Car.id}/request`}
                  method="POST"
                >
                  <input type="hidden" name="days" defaultValue={data.Days} />
                  <div className="luxury-input-group">
                    <label htmlFor="customerName">Name</label>
                    <input
                      id="customerName"
                      name="customer_name"
                      defaultValue={data.CustomerName}
                      autoComplete="name"
                      maxLength={100}
                      required
                    />
                  </div>
                  <div className="luxury-input-group">
                    <label htmlFor="customerPhone">Phone</label>
                    <input
                      id="customerPhone"
                      name="customer_phone"
                      defaultValue={data.CustomerPhone}
                      type="tel"
                      autoComplete="tel"
                      inputMode="tel"
                      maxLength={30}
                      required
                    />
                  </div>
                </form>
              </div>
              <button
                type="submit"
                form="customerRequest"
                className="btn-luxury"
              >
                Send request
              </button>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
