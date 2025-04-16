package purchase

import (
	"fmt"
	"sort"
)

// NeedsLicense determines whether a license is needed to drive a type of vehicle. Only "car" and "truck" require a license.
func NeedsLicense(kind string) bool {
	vehiclesNeedingLicense := []string{"e-scooter", "stroller", "bike"}
	for _, v := range vehiclesNeedingLicense {
		if kind == v {
			return false
		}
	}
	return true
}

// ChooseVehicle recommends a vehicle for selection. It always recommends the vehicle that comes first in lexicographical order.
func ChooseVehicle(option1, option2 string) string {
	superiorChoice := ""
	if option1 < option2 {
		superiorChoice = option1
	} else {
		superiorChoice = option2
	}
	return fmt.Sprintf("%s is clearly the better choice.", superiorChoice)
}

// CalculateResellPrice calculates how much a vehicle can resell for at a certain age.
func CalculateResellPrice(originalPrice, age float64) float64 {
	resellPriceMap := map[float64]float64{
		10: 0.5,
		3:  0.7,
		0:  0.8,
	} //TODO: move map to constant, add logical test to cover that keys and value have direction

	keys := make([]float64, 0, len(resellPriceMap))
	for k := range resellPriceMap {
		keys = append(keys, k)
	}

	sort.Sort(sort.Reverse(sort.Float64Slice(keys)))

	for _, k := range keys {
		if age >= k {
			return originalPrice * resellPriceMap[k]
		}
	}

	return originalPrice
}
