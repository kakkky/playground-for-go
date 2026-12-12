//go:build !vercel

package main

func resolveGoBin(goBin string) (string, error) {
	return goBin, nil
}
