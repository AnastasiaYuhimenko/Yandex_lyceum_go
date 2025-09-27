package main

func SwapKeysAndValues(m map[string]string) map[string]string {
	newMap := make(map[string]string)

	for key, value := range m {
		newMap[value] = key
	}
	return newMap
}
