package main

import (
	"fmt"
	"io"

	"github.com/bigstep832/ap1-assignment1/task1/loan"
)

func main() {
	loans, valid, invalid := 0, 0, 0
	totalFees, maxFee := 0, 0
	defer func() {
		fmt.Printf(
			"Summary: %d loans, %d valid, %d invalid, total fees %d KZT, max fee %d KZT\n",
			loans, valid, invalid, totalFees, maxFee,
		)
	}()

	for {
		var period, daysKept int
		n, err := fmt.Scan(&period, &daysKept)
		if err == io.EOF && n == 0 {
			return
		}
		if err != nil {
			if err == io.EOF {
				fmt.Println("input error: expected integer")
			} else {
				fmt.Printf("input error: %v\n", err)
			}
			return
		}
		loans++
		ok, reason := loan.ValidatePeriod(period)
		if !ok {
			invalid++
			fmt.Printf("#%d period=%d: invalid (%s)\n", loans, period, reason)
			continue
		}
		valid++
		daysLate := loan.DaysLate(period, daysKept)
		fee := loan.LateFee(daysLate)
		totalFees += fee
		if fee > maxFee {
			maxFee = fee
		}
		if daysLate == 0 {
			fmt.Printf(
				"#%d period=%d kept=%d: on time, fee %d KZT\n",
				loans, period, daysKept, fee,
			)
		} else {
			fmt.Printf(
				"#%d period=%d kept=%d: %d days late, fee %d KZT\n",
				loans, period, daysKept, daysLate, fee,
			)
		}
	}
}
