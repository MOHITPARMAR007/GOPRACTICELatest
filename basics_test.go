package main

import (
	"testing"
)

func TestMain(t *testing.T) {
	t.Run("processTrucks", func(t *testing.T) {
		t.Run("Should load Unload a truck Cargo", func(t *testing.T) {
			nt := &NormalTruck{id: "1"}
			et := &ElectricTruck{id: "1"}
			err := processTrucks(nt)
			if err != nil {
				t.Fatalf("Error processing truck %s", err)
			}
			err = processTrucks(et)
			if err != nil {
				t.Fatalf("Error processing truck %s", err)
			}
			//aseerting

			if nt.cargo != 0 {
				t.Fatalf("normal cargo should be 0")
			}
			if et.battery != -2 {
				t.Fatalf("electric battery should be 0")
			}
		})
	})

}
