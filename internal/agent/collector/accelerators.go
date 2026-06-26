package collector

func Accelerators() []map[string]any {
	items := nvidiaSmi()
	items = append(items, amdGPU()...)
	items = append(items, ascendNPU()...)
	return items
}
