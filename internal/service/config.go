package service

import (
	"io"
	"os"
)

type configService struct {
	path string
}

func NewConfigService(path string) *configService {
	return &configService{
		path: path,
	}
}

func (c *configService) GetReadCloser() (io.ReadCloser, error) {
	return os.Open(c.path)
}

func (c *configService) GetData() ([]byte, error) {
	return os.ReadFile(c.path)
}
