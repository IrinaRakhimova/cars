export interface Car {
  id: number;
  name: string;
  year: number;
  image: string;
  specifications: {
    engine: string;
    horsepower: number;
    transmission: string;
    drivetrain: string;
  };
}
type Selection = { ComparedCars: Record<number, boolean> };
export type HomeData = Selection & {
  Recommendations: Car[] | null;
  HasVisitHistory: boolean;
};
export type FleetData = Selection & {
  Cars: Car[] | null;
  SearchQuery: string;
  YearOptions: string[];
  EngineOptions: string[];
  YearFilter: string;
  EngineFilter: string;
};
interface Estimate {
  Car: Car;
  Days: number;
  EstimatedTotal: string;
}
export interface DetailsData extends Estimate {
  Manufacturer: { name: string; country: string; foundingYear: number };
  IsCompared: boolean;
  RentalPeriods: { Days: number; Label: string }[];
}
export interface RequestData extends Estimate {
  PeriodLabel: string;
  CustomerName: string;
  CustomerPhone: string;
  Error: string;
  Submitted: boolean;
}
export interface CompareData {
  Cars: Car[];
  MaximumCars: number;
  LimitReached: boolean;
}
export type Page = { Count: number } & (
  | { Page: "home"; Data: HomeData }
  | { Page: "fleet"; Data: FleetData }
  | { Page: "details"; Data: DetailsData }
  | { Page: "request"; Data: RequestData }
  | { Page: "compare"; Data: CompareData }
  | { Page: "missing" | "error"; Data: null }
);
