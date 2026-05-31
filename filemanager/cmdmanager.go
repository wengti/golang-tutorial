package filemanager

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type CmdManager struct {
}

func NewCmdManager() (CmdManager, error) {
	return CmdManager{}, nil
}

func (cm *CmdManager) Read() ([]float64, error) {

	placeholder := []float64{}

	for {
		var price string
		fmt.Print("Enter a Price (Enter 0 to quit): ")
		fmt.Scan(&price)

		if price == "0" {
			return placeholder, nil
		}

		floatVal, floatValError := strconv.ParseFloat(price, 64)
		if floatValError != nil {
			return nil, floatValError
		}

		placeholder = append(placeholder, floatVal)

	}
}

func (cm *CmdManager) Write(inputData any) error {
	jsonData, jsonDataErr := json.MarshalIndent(inputData, "", "  ")
	if jsonDataErr != nil {
		return jsonDataErr
	}
	fmt.Println(string(jsonData))
	return nil
}
