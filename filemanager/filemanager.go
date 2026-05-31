package filemanager

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"strconv"
)

type FileManagerInterface interface {
	Read() ([]float64, error)
	Write(inputData any) error
}

type FileManager struct {
	readPath  string
	writePath string
}

func New(userReadPath, userWritePath string) (FileManager, error) {
	if userReadPath == "" || userWritePath == "" {
		return FileManager{}, errors.New("Invalid File Path.")
	}
	return FileManager{
		readPath:  userReadPath,
		writePath: userWritePath,
	}, nil
}

func (fm *FileManager) Read() ([]float64, error) {
	userPricesFile, userPricesError := os.Open(fm.readPath)
	if userPricesError != nil {
		return nil, userPricesError
	}

	userPrices := []float64{}

	scanner := bufio.NewScanner(userPricesFile)
	for scanner.Scan() {
		scannedFloatVal, scannedFloatError := strconv.ParseFloat(scanner.Text(), 64)
		if scannedFloatError != nil {
			return nil, scannedFloatError
		}
		userPrices = append(userPrices, scannedFloatVal)
	}

	scannerError := scanner.Err()
	if scannerError != nil {
		return nil, scannerError
	}

	return userPrices, nil
}

func (fm *FileManager) Write(inputData any) error {
	jsonData, jsonDataErr := json.MarshalIndent(inputData, "", "  ")
	if jsonDataErr != nil {
		return jsonDataErr
	}
	return os.WriteFile(fm.writePath, jsonData, 0644)
}
