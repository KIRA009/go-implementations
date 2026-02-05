package main

import (
	"fmt"
	"maglev/pkg"
)

func main() {
	// 1. Setup our "Dummy" backends
	backendNames := []string{
		"backend-0", "backend-1", "backend-2", "backend-3", "backend-4",
	}
	weights := []int{1, 1, 1, 1, 2}

	// 2. Initialize the thread-safe LoadBalancer
	lb, err := pkg.NewLoadBalancer(backendNames, weights, 65537)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Maglev LoadBalancer initialized with %d backends.\n", len(backendNames))

	// 3. Simulate 100,000 requests
	iterations := 100000
	distribution := make(map[string]int)

	for i := 0; i < iterations; i++ {
		key := fmt.Sprintf("packet-%d", i)
		// Now calling Get on the LoadBalancer wrapper
		chosen := lb.Get(key)
		distribution[chosen]++
	}

	// 4. Print results
	fmt.Println("\nDistribution Results:")
	fmt.Println("---------------------")
	for _, name := range backendNames {
		count := distribution[name]
		percentage := (float64(count) / float64(iterations)) * 100
		fmt.Printf("%s: %d requests (%.2f%%)\n", name, count, percentage)
	}

	// 5. Test Minimal Disruption via Atomic Update
	fmt.Println("\nTesting Disruption (Removing backend-4 via Atomic Update)...")

	// Store original mappings
	originalMappings := make(map[int]string)
	for i := 0; i < 10000; i++ {
		originalMappings[i] = lb.Get(fmt.Sprintf("test-key-%d", i))
	}

	// Perform the live update
	newBackends := backendNames[:4]
	newWeights := weights[:4]

	err = lb.Update(newBackends, newWeights, 65537)
	if err != nil {
		panic(err)
	}

	changed := 0
	for i := 0; i < 10000; i++ {
		newChoice := lb.Get(fmt.Sprintf("test-key-%d", i))
		if newChoice != originalMappings[i] {
			changed++
		}
	}

	fmt.Printf("Keys remapped after atomic update: %d/10000 (%.2f%%)\n", changed, (float64(changed)/10000)*100)
}
