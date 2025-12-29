package models

import (
	"errors"

	"github.com/google/uuid"
)

type Engine struct {
	EngineID       uuid.UUID `json:"id"`
	Displacement   int       `json:"displacement"`
	NoOfCyckinders int       `json:"noOfCyckinders"`
	CarRange       int       `json:"carRange"`
}

type EngineRequest struct {
	Displacement   int `json:"displacement"`
	NoOfCyckinders int `json:"noOfCyckinders"`
	CarRange       int `json:"carRange"`
}

func ValidateEngineRequest(EngineReq EngineRequest) error {
	if err := validateDisplacement(EngineReq.Displacement); err != nil {
		return err
	}
	if err := validateCarRange(EngineReq.CarRange); err != nil {
		return err
	}
	if err := validateNoOfCyckinders(EngineReq.NoOfCyckinders); err != nil {
		return err
	}
	return nil
}

func validateDisplacement(displacement int) error {
	if displacement <= 0 {
		return errors.New("displacement must be more than zero")
	}
	return nil
}
func validateCarRange(carRange int) error {
	if carRange <= 0 {
		return errors.New("car range must be more than zero")
	}
	return nil
}

func validateNoOfCyckinders(noOfCyclinders int) error {
	if noOfCyclinders <= 0 {
		return errors.New("nums of cycklinders must be more than zero")
	}
	return nil
}
