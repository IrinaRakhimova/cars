import { createContext, useContext, useState, type FormEvent } from "react";
import { Navigation } from "./navigation";
import type { Car } from "./types";

export const ComparisonCount = createContext<(count: number) => void>(() => {});

export function CompareButton({
  id,
  selected,
  large = false,
}: {
  id: number;
  selected: boolean;
  large?: boolean;
}) {
  const [added, setAdded] = useState(selected);
  const [pending, setPending] = useState(false);
  const navigate = useContext(Navigation);
  const updateCount = useContext(ComparisonCount);
  async function toggle(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    setPending(true);
    try {
      const response = await fetch(form.action, {
        method: "POST",
        headers: { Accept: "application/json" },
      });
      if (response.status === 409) {
        navigate("/compare?limit=1");
        return;
      }
      if (!response.ok) throw new Error();
      const result: { count: number } = await response.json();
      updateCount(result.count);
      setAdded(!added);
    } catch {
      window.alert(
        "Could not update comparison. Please refresh and try again.",
      );
    } finally {
      setPending(false);
    }
  }
  return (
    <form
      className={large ? undefined : "compare-card-action"}
      action={"/compare/" + id + (added ? "/remove" : "")}
      method="post"
      onSubmit={toggle}
    >
      <button
        disabled={pending}
        className={[
          "compare-button",
          large && "compare-button-large",
          added && "compare-button-remove",
        ]
          .filter(Boolean)
          .join(" ")}
      >
        {added ? "Remove from compare" : "Add to compare"}
      </button>
    </form>
  );
}

export function Cards({
  cars,
  compared,
  recommended = false,
}: {
  cars: Car[] | null;
  compared: Record<number, boolean>;
  recommended?: boolean;
}) {
  if (!cars?.length)
    return (
      <p className="no-assets">
        {recommended
          ? "Recommendations will appear when the fleet is available."
          : "No elite assets available at the moment."}
      </p>
    );
  return cars.map(({ id, name, image, year, specifications: spec }) => (
    <article
      key={id}
      className={recommended ? "fleet-card recommendation-card" : "fleet-card"}
    >
      <a
        href={"/models/" + id}
        className={recommended ? "recommendation-card-link" : "car-card-link"}
      >
        <div className="image-viewport">
          <img
            src={"http://localhost:3000/api/images/" + image}
            alt={name}
            className={recommended ? undefined : "car-image"}
          />
        </div>
        <div className="card-details">
          {recommended && (
            <p className="recommendation-label">Recommended for you</p>
          )}
          <h3>{name}</h3>
          <div className="car-details">
            {recommended ? (
              <>
                <p>
                  {year} · {spec.engine}
                </p>
                <p>{spec.horsepower} HP</p>
              </>
            ) : (
              <>
                <p>
                  Production Tier: <strong>{year}</strong>
                </p>
                <p>
                  Engine: <strong>{spec.engine}</strong>
                </p>
                <p>
                  Horsepower: <strong>{spec.horsepower} HP</strong>
                </p>
              </>
            )}
          </div>
        </div>
      </a>
      <CompareButton id={id} selected={!!compared[id]} />
    </article>
  ));
}
