package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
)

var (
	notImpllemented = errors.New("Not Implemented")
	truckNotFound   = errors.New("truck-Not-Found")
)

type contextKey string

var userIDKey contextKey = "userId"

type Truck interface {
	LoadCargo() error
	UnLoadCargo() error
}
type NormalTruck struct {
	id    string
	cargo int
}

func (t *NormalTruck) LoadCargo() error {
	t.cargo += 1

	return nil
}
func (t *NormalTruck) UnLoadCargo() error {
	t.cargo = 0
	return nil
}

type ElectricTruck struct {
	id      string
	cargo   int
	battery float64
}

func (e *ElectricTruck) LoadCargo() error {
	e.cargo += 1
	e.battery = -1
	return nil
}

func (e *ElectricTruck) UnLoadCargo() error {
	e.cargo = 0
	e.battery += -1
	return nil
}

func add(a int, b int) int {
	return a + b
}
func processTrucks(ctx context.Context, truck Truck) error {
	fmt.Printf("Processing Truck: %+v\n", truck)

	/// user ID form the conmtext we have sent
	userID := ctx.Value(userIDKey)
	log.Println(userID)
	ctx, cancel := context.WithTimeout(ctx, time.Second*2)
	defer cancel()
	// simulate a long running process
	delay := time.Second * 3
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
		break
	}
	err := truck.LoadCargo()
	if err != nil {
		return fmt.Errorf("error Loading cargo :%w", err)
	}
	err = truck.UnLoadCargo()
	if err != nil {
		return fmt.Errorf("error in Unloading cargo %w", err)
	}

	return nil
}

func processFleet(ctx context.Context, trucks []Truck) error {
	var wg sync.WaitGroup
	errorsChan := make(chan error)
	for _, t := range trucks {
		wg.Add(1)
		go func(t Truck) {
			if err := processTrucks(ctx, t); err != nil {
				errorsChan <- err
				log.Println(err)
			}
			wg.Done()
		}(t)
	}
	wg.Wait()
	close(errorsChan)
	select {
	case err := <-errorsChan:
		return err
	default:
		return nil
	}
}

/*
	func main() {
		nt := &normalTruck{id: "1"}
		et := &ElectricTruck{id: "1"}

		err := processTrucks(nt)
		if err != nil {
			log.Fatalf("Error processing truck %s", err)
		}
		err = processTrucks(et)
		if err != nil {
			log.Fatalf("Error processing truck %s", err)
		}
		log.Println(nt.cargo)
		log.Println(et.battery)

}
*/
func main() {
	ctx := context.Background()
	ctx = context.WithValue(ctx, userIDKey, 32)

	fleet := []Truck{
		&NormalTruck{id: "NT1", cargo: 0},
		&ElectricTruck{id: "NT1", cargo: 0, battery: 100},
		&NormalTruck{id: "NT1", cargo: 0},
		&ElectricTruck{id: "NT1", cargo: 0, battery: 100},
	}

	// Process all trucks concurrently

	if err := processFleet(ctx, fleet); err != nil {
		fmt.Printf("error in Process fleet : %v\n", err)
		return
	}
	fmt.Println("All trucks processed successfully")
	//time.Sleep(5 * time.Second) this is not the good way to handel our code because we don't know how much time our code take's code
}
