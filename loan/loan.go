package loan

const MaxDays, GraceDays, LowRateUntil = 30, 3, 10
const RateLow, RateHigh, MaxFee = 100, 200, 3000

func ValidatePeriod(days int) (bool, string) {
	if days < 1 {
		return false, "a loan must last at least 1 day"
	}
	if days > MaxDays {
		return false, "the maximum is 30 days"
	}
	return true, ""
}

func DaysLate(period, daysKept int) int {
	days := daysKept - period
	if days < 0 {
		return 0
	}
	return days
}

func LateFee(daysLate int) int {
	if daysLate <= GraceDays {
		return 0
	}
	fee := 0
	for day := GraceDays + 1; day <= daysLate; day++ {
		if day <= LowRateUntil {
			fee += RateLow
		} else {
			fee += RateHigh
		}
	}
	if fee > MaxFee {
		return MaxFee
	}
	return fee
}
