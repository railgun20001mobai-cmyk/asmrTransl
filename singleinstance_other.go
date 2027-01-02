//go:build !windows

package main

// acquireSingleInstance is a no-op away from Windows; the fork's lock is
// a Windows named mutex as well.
func acquireSingleInstance(string) (func(), bool) { return func() {}, true }

func showAlreadyRunning() {}
