package service

import "sysmon/internal/store"

func CollectSampleStream(values []int) ([]int, error) {
	out, errs := store.ProduceSampleStream(values)
	collected := make([]int, 0, len(values))
	for value := range out {
		collected = append(collected, value)
	}
	if err := <-errs; err != nil {
		return collected, err
	}
	return collected, nil
}
