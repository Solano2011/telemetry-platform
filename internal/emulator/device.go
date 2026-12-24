package emulator

import (
	"math/rand/v2"
	"sync"
)

const (
	regTemperature = 0 // °C × 10
	regPressure    = 1 // bar × 100
	regFlow        = 2 // m³/h × 10
	regStatus      = 3 // bit flags
	regCount       = 4
)

const StatusReady = 1 << 0

const (
	tempMin, tempMax   = -20.0, 80.0 // °C
	pressMin, pressMax = 2.0, 12.0   // bar
	flowMin, flowMax   = 50.0, 300.0 // m³/h
)

const walkStep = 1.0

type Device struct {
	mu       sync.Mutex
	tempC    float64
	pressBar float64
	flowM3H  float64
	rng      *rand.Rand
}

func New(unitID uint8) *Device {

	rng := rand.New(rand.NewPCG(uint64(unitID), uint64(unitID)))
	return &Device{
		tempC:    randIn(rng, tempMin, tempMax),
		pressBar: randIn(rng, pressMin, pressMax),
		flowM3H:  randIn(rng, flowMin, flowMax),
	}
}

func randIn(rng *rand.Rand, lo, hi float64) float64 {
	return lo + rng.Float64()*(hi-lo)
}

func (d *Device) Tick() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.tempC = walk(d.rng, d.tempC, walkStep, tempMin, tempMax)
	d.pressBar = walk(d.rng, d.pressBar, walkStep, pressMin, pressMax)
	d.flowM3H = walk(d.rng, d.flowM3H, walkStep, flowMin, flowMax)
}

func walk(rng *rand.Rand, cur, step, lo, hi float64) float64 {
	return min(max(cur+rng.NormFloat64()*step, lo), hi)
}

func (d *Device) Registers() [regCount]uint16 {
	d.mu.Lock()
	defer d.mu.Unlock()

	return [regCount]uint16{
		regTemperature: uint16(int16(d.tempC * 10)),
		regPressure:    uint16(int16(d.pressBar * 100)),
		regFlow:        uint16(int16(d.flowM3H * 10)),
		regStatus:      StatusReady,
	}
}
