package models

import (
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type Car struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Year      string    `json:"year"`
	Brand     string    `json:"brand"`
	FuelType  string    `json:"fuel_type"`
	Engine    Engine    `json:"engine"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CarRequest struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Year     string    `json:"year"`
	Brand    string    `json:"brand"`
	FuelType string    `json:"fuel_type"`
	Engine   Engine    `json:"engine"`
	Price    float64   `json:"price"`
}

func ValidateRequest(carReq CarRequest) error {
	if err := validateName(carReq.Name); err != nil {
		return err
	}
	if err := validateYear(carReq.Year); err != nil {
		return err
	}
	if err := validatedBrand(carReq.Brand); err != nil {
		return err
	}
	if err := ValidateFuelType(carReq.FuelType); err != nil {
		return err
	}
	if err := validateEngine(carReq.Engine); err != nil {
		return err
	}
	if err := validePrice(carReq.Price); err != nil {
		return err
	}
	return nil
}

func validateName(name string) error {
	if name == "" {
		return errors.New("Name is incorrect")
	}
	return nil
}

func validateYear(year string) error {
	if year == "" {
		return errors.New("Year is incorrect")
	}
	if _, err := strconv.Atoi(year); err != nil {
		return errors.New("Year must be a valid number ")
	}
	currentYear := time.Now().Year()
	yearInt, _ := strconv.Atoi(year)
	if yearInt < 1886 || yearInt > currentYear {
		return errors.New("Year cant be less then 1886 and more then current year")
	}
	return nil
}

func validatedBrand(brand string) error {
	if brand == "" {
		return errors.New("Brand is incorrect")
	}
	return nil
}

func ValidateFuelType(fuelType string) error {
	validateFuelType := []string{"Persol", "Diesel", "Electric", "Hybrid"}
	for _, validType := range validateFuelType {
		if fuelType == validType {
			return nil
		}
	}
	return errors.New("Fuel Type must be Persol ,Diesel,Electric,Hybrid")
}

func validateEngine(engine Engine) error {
	if engine.EngineID == uuid.Nil {
		return errors.New("Incorrect engine id")
	}
	if engine.Displacement <= 0 {
		return errors.New("displacement must be more than zero")
	}
	if engine.CarRange <= 0 {
		return errors.New("car range must be more than zero")
	}
	if engine.NoOfCyckinders <= 0 {
		return errors.New("nums of cycklinders must be more than zero")
	}
	return nil
}

func validePrice(price float64) error {
	if price <= 0 {
		return errors.New("Price must be greater than zero")
	}
	return nil
}
