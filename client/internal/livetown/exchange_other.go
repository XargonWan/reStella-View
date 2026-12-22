//go:build !linux

package livetown

// exchange swaps the two folders with two renames. On Windows the rename fails while the core holds a broadcast file
// open; Swap then leaves the old generation in place and the player keeps Reset.
func exchange(staging, dir string) error { return renameSwap(staging, dir) }
