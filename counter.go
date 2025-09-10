package main

import (
	"machine"
	"time"
)

type binaryNo struct {
	no [8]int
}

func (b *binaryNo) Increment() {
	b.Reverse()
	b.IncrementAtPlace(0)
	b.Reverse()
}

func (b *binaryNo) IncrementAtPlace(n int) {
	if b.no[n] == 0 {

		b.no[n] = 1
		return
	} else {
		b.no[n] = 0
		if n != len(b.no)-1 {
			b.IncrementAtPlace(n + 1)
		}
	}
}

func (b *binaryNo) Reverse() {
	n := len(b.no)
	for i := 0; i < n/2; i++ {

		j := n - 1 - i
		println(i)
		println(j)
		b.no[i] = b.no[i] + b.no[j]
		b.no[j] = b.no[i] - b.no[j]
		b.no[i] = b.no[i] - b.no[j]
	}
}

func (b *binaryNo) Display(a *[8]machine.Pin) {
	for i, n := range b.no {
		if n == 1 {
			a[i].High()
		} else {
			a[i].Low()
		}
	}
}

func main() {
	a := machine.D13
	b := machine.D12
	c := machine.D11
	d := machine.D10
	e := machine.D9
	f := machine.D8
	g := machine.D7
	h := machine.D6

	leds := [8]machine.Pin{a, b, c, d, e, f, g, h}

	for _, n := range leds {
		n.Configure(machine.PinConfig{Mode: machine.PinOutput})
	}
	val := binaryNo{no: [8]int{0, 0, 0, 0, 0, 0, 0, 0}}

	for {
		val.Display(&leds)
		val.Increment()
		time.Sleep(1000 * time.Millisecond)

	}
}
