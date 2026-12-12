package toolchain

type Installer struct {
	goBin string
}

func NewInstaller(goBin string) *Installer {
	return &Installer{goBin: goBin}
}
