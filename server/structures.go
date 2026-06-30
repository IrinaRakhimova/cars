package main

import "time"

type Model struct {
	ID             int            `json:"id"`
	Name           string         `json:"name"`
	ManufacturerId int            `json:"manufacturerId"`
	CategoryId     int            `json:"categoryId"`
	Year           int            `json:"year"`
	Specifications Specifications `json:"specifications"`
	Image          string         `json:"image"`
}

type Specifications struct {
	Engine       string `json:"engine"`
	Horsepower   int    `json:"horsepower"`
	Transmission string `json:"transmission"`
	Drivetrain   string `json:"drivetrain"`
}

type Manufacturer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country"`
	FoundingYear int    `json:"foundingYear"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type carModelsPageData struct {
	Cars          []Model
	ComparedCars  map[int]bool
	SearchQuery   string
	YearOptions   []string
	EngineOptions []string
	YearFilter    string
	EngineFilter  string
}

type homePageData struct {
	Recommendations []Model
	HasVisitHistory bool
	ComparedCars    map[int]bool
}

type comparePageData struct {
	Cars         []Model
	MaximumCars  int
	LimitReached bool
}

type RentalPeriod struct {
	Days     int
	Label    string
	Selected bool
}

type carPageData struct {
	Car            Model
	Manufacturer   Manufacturer
	IsCompared     bool
	Days           int
	RentalPeriods  []RentalPeriod
	EstimatedTotal string
}

type rentalRequestPageData struct {
	Car            Model
	Days           int
	PeriodLabel    string
	EstimatedTotal string
	CustomerName   string
	CustomerPhone  string
	Error          string
	Submitted      bool
}

type rentalRequest struct {
	CustomerName   string    `json:"customerName"`
	CustomerPhone  string    `json:"customerPhone"`
	CarID          int       `json:"carId"`
	CarName        string    `json:"carName"`
	RentalDays     int       `json:"rentalDays"`
	EstimatedTotal string    `json:"estimatedTotal"`
	SubmittedAt    time.Time `json:"submittedAt"`
}

type scoredModel struct {
	model Model
	score int
}
