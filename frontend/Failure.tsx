export function Failure() {
  return (
    <section className="error-page">
      <div className="error-card">
        <div className="error-code">500</div>
        <p className="request-eyebrow">Engine trouble</p>
        <h1>We’ve hit an unexpected stop.</h1>
        <p className="error-description">
          Something went wrong on our side. Please try again, or head back to
          the showroom.
        </p>
        <div className="error-actions">
          <a href="" className="error-primary-action">
            Try again
          </a>
          <a href="/" className="error-secondary-action">
            Return home
          </a>
        </div>
      </div>
    </section>
  );
}
