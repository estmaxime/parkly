package application

import "os"

type removingTempFile struct {
	*os.File
	path string
}

func newRemovingTempFile(file *os.File, path string) *removingTempFile {
	return &removingTempFile{File: file, path: path}
}

func (f *removingTempFile) Close() error {
	err := f.File.Close()
	removeErr := os.Remove(f.path)
	if err != nil {
		return err
	}
	return removeErr
}
