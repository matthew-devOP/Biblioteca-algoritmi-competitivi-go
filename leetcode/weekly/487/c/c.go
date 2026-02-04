package main

// https://space.bilibili.com/206214
type RideSharingSystem struct {
	riders        []int
	drivers       []int
	waitingRiders map[int]bool
}

func Constructor() RideSharingSystem {
	return RideSharingSystem{
		waitingRiders: map[int]bool{},
	}
}

func (r *RideSharingSystem) AddRider(riderId int) {
	r.riders = append(r.riders, riderId)
	r.waitingRiders[riderId] = true
}

func (r *RideSharingSystem) AddDriver(driverId int) {
	r.drivers = append(r.drivers, driverId)
}

func (r *RideSharingSystem) MatchDriverWithRider() []int {
	// Eliminăm din coadă călătorii anulați
	for len(r.riders) > 0 && !r.waitingRiders[r.riders[0]] {
		r.riders = r.riders[1:]
	}
	// Nu există călători sau șoferi
	if len(r.riders) == 0 || len(r.drivers) == 0 {
		return []int{-1, -1}
	}
	// Asociem
	ans := []int{r.drivers[0], r.riders[0]}
	r.riders = r.riders[1:]
	r.drivers = r.drivers[1:]
	return ans
}

func (r *RideSharingSystem) CancelRider(riderId int) {
	delete(r.waitingRiders, riderId)
}
