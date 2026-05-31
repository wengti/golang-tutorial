package prices

import (
	"fmt"

	"11.0-tax-calculator/filemanager"
)

type TaxIncludedPricesJob struct {
	InputPrices       []float64                        `json:"input_prices"`
	TaxRates          []float64                        `json:"tax_rates"`
	TaxIncludedPrices map[string][]string              `json:"tax_included_prices"`
	JobFileManager    filemanager.FileManagerInterface `json:"-"`
}

func NewTaxIncludedPricesJob(userJobFileManager filemanager.FileManagerInterface) (*TaxIncludedPricesJob, error) {

	userInputPrices, userInputPricesError := userJobFileManager.Read()
	if userInputPricesError != nil {
		return &TaxIncludedPricesJob{}, userInputPricesError
	}

	return &TaxIncludedPricesJob{
		InputPrices:    userInputPrices,
		TaxRates:       []float64{0, 0.05, 0.1, 0.2},
		JobFileManager: userJobFileManager,
	}, nil
}

func (job *TaxIncludedPricesJob) Process() {

	resultsMap := make(map[string][]string, len(job.TaxRates))

	for _, taxRateVal := range job.TaxRates {
		pricesArr := make([]string, len(job.InputPrices))
		for priceIdx, priceVal := range job.InputPrices {
			pricesArr[priceIdx] = fmt.Sprintf("%.2f", priceVal*taxRateVal)
		}
		resultsMap[fmt.Sprintf("%.2f", taxRateVal)] = pricesArr
	}

	job.TaxIncludedPrices = resultsMap

	job.JobFileManager.Write(job)
}
