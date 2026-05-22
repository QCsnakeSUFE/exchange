package main

import (
	"testing"
)

func TestNewLimit(t *testing.T) {
	l := NewLimit(10_000)
	buyOrderA := NewOrder(true, 5)
	buyOrderB := NewOrder(true, 8)
	buyOrderC := NewOrder(true, 10)

	l.AddOrder(buyOrderA)
	l.AddOrder(buyOrderB)
	l.AddOrder(buyOrderC)

	l.DeleteOrder(buyOrderB)
	t.Logf(
		"price=%v\n totalVolume=%v\n orders=%v\n",
		l.Price,
		l.TotalVolume,
		l.Orders,
	)
}

func TestOrderBook(t *testing.T) {
	ob := NewOrderBook()

	buyOrderA := NewOrder(true, 10)
	buyOrderB := NewOrder(true, 2000)

	ob.PlaceOrder(18_000, buyOrderA)
	ob.PlaceOrder(19_000, buyOrderB)

	t.Logf(
		"asks: %v\n bids: %v\n askLimits: %v\n bidLimits: %v\n",
		ob.Asks,
		ob.Bids,
		ob.AskLimits,
		ob.BidLimits,
	)
}
