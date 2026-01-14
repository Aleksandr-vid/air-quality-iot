package gpio

import (
	"os"
	"strconv"
	"strings"
)

type Pin interface {
	ReadInt() (int, error)
	WriteInt(v int) error
}

type FilePin struct {
	Path string
}

func NewFilePin(path string) *FilePin {
	return &FilePin{Path: path}
}

func (p *FilePin) ReadInt() (int, error) {
	b, err := os.ReadFile(p.Path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(b)))
}

func (p *FilePin) WriteInt(v int) error {
	return os.WriteFile(p.Path, []byte(strconv.Itoa(v)+"\n"), 0644)
}
