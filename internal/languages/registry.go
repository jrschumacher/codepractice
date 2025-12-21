package languages

import "sort"

var drivers = make(map[string]Driver)

// Register adds a driver to the registry
func Register(d Driver) {
	drivers[d.Name()] = d
}

// Get returns a driver by name, or nil if not found
func Get(name string) Driver {
	return drivers[name]
}

// All returns all registered drivers
func All() []Driver {
	result := make([]Driver, 0, len(drivers))
	for _, d := range drivers {
		result = append(result, d)
	}
	// Sort by name for consistent ordering
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name() < result[j].Name()
	})
	return result
}

// Names returns all registered driver names in sorted order
func Names() []string {
	result := make([]string, 0, len(drivers))
	for name := range drivers {
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}
