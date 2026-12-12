//go:build !vercel

package toolchain

func (i *Installer) Install() (string, error) {
	return i.goBin, nil
}
