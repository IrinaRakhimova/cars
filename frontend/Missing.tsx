export function Missing() {
  return (
    <div className="error-viewport-404">
      <h1 className="error-title-404">404</h1>
      <h2 className="error-subtitle-404">Asset Not Located</h2>
      <p className="error-message-404">
        The concierge ledger profile or specification sequence you requested
        does not exist or has been temporarily repositioned within our secure
        records vault.
      </p>
      <div className="error-actions-404">
        <a href="/" className="btn-luxury error-return-button-404">
          Return to Showroom
        </a>
      </div>
    </div>
  );
}
