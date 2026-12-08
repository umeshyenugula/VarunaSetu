package verifier_test

import (
	"fmt"
	"time"

	"hydroledger-prototype/hydroledger/verifier"
)

func ExampleVerifier_Evaluate() {
	v, err := verifier.New(verifier.DefaultConfig())
	if err != nil {
		panic(err)
	}
	d := v.Evaluate(verifier.Reading{
		DeviceID:       "tank-17",
		Timestamp:      time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC),
		ClaimedLitres:  400,
		RoofAreaM2:     100,
		RunoffCoeff:    1.0,
		StoredLitres:   100,
		CapacityLitres: 5000,
		RadarMM:        5,
		CellID:         "cell-a",
	})

	fmt.Println(d.State, d.Reason)

}
