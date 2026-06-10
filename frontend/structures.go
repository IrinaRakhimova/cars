package main

type Model struct {
	ID int `json:"id"`
    Name string `json:"name"`
    ManufacturerId int `json:"manufacturerId"`
    CategoryId int `json:"categoryId"`
    Year int `json:"year"`
    Specifications Specifications `json:"specifications"`
    Image string `json:"image"`
}

type Specifications struct {
	Engine string `json:"engine"`
    Horsepower int `json:"horsepower"`
    Transmission string `json:"transmission"`
    Drivetrain string `json:"drivetrain"`
}

type PageData struct {
    TemplateName string
    ContentData interface{}
}