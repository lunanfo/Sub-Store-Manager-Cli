package lib

import (
	"archive/tar"
	"errors"
	"io"
	"os"
	"path/filepath"
)

func CheckExist(path string) bool {
	_, err := os.Stat(path)

	switch {
	case err == nil:
		return true
	case errors.Is(err, os.ErrNotExist):
		return false
	default:
		PrintError("Error while checking filesystem: ", err)
		return false
	}
}

func MakeDir(path string) {
	err := os.MkdirAll(path, 0755)
	if err != nil {
		PrintError("Failed to create directory: ", err)
	}
}

func MakeFile(path string) {
	f, err := os.Create(path)
	if err != nil {
		PrintError("Failed to create file: ", err)
	}
	_ = f.Close()
}

func RemoveFile(path string) {
	err := os.Remove(path)
	if err != nil {
		PrintError("Failed to remove file: ", err)
	}
}

func RemoveDir(path string) {
	err := os.RemoveAll(path)
	if err != nil {
		PrintError("Failed to remove directory: ", err)
	}
}

func CreateTarArchive(srcPath, destPath string) (retErr error) {
	tarFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := tarFile.Close(); closeErr != nil && retErr == nil {
			retErr = closeErr
		}
	}()

	tarWriter := tar.NewWriter(tarFile)
	defer func() {
		if closeErr := tarWriter.Close(); closeErr != nil && retErr == nil {
			retErr = closeErr
		}
	}()

	return filepath.Walk(srcPath, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(srcPath, filePath)
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(relPath)

		if err := tarWriter.WriteHeader(header); err != nil {
			return err
		}

		file, err := os.Open(filePath)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(tarWriter, file)
		if err != nil {
			return err
		}

		return nil
	})
}
