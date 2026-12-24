package utils

import "slices"

func Remove(l []string, item string) []string {
	return slices.DeleteFunc(slices.Clone(l), func(other string) bool {
		return other == item
	})
}
