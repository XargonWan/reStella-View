// Package platform holds hooks that only the host app can provide (set by the Android shell).
package platform

// StorageRoots returns selectable storage roots as "label|path" lines (Android: internal memory, SD cards).
var StorageRoots func() string

// InstallAPK asks the OS to install the downloaded APK; returns "" on success or an error text.
var InstallAPK func(path string) string
