package lib

import (
	"fmt"
	"os"
	"time"

	"github.com/go-resty/resty/v2"
)

const defaultHTTPTimeout = 2 * time.Minute

var (
	hcIsInit bool
	HC       *resty.Client
)

func InitHttpClient() {
	if hcIsInit {
		return
	}
	client := resty.New().SetTimeout(defaultHTTPTimeout)
	HC = client
	hcIsInit = true
}

func DownloadFileWithError(url string, path string) error {
	resp, err := HC.R().SetOutput(path).Get(url)
	if err != nil {
		_ = os.Remove(path)
		return err
	}
	if resp.IsError() {
		_ = os.Remove(path)
		return fmt.Errorf("HTTP %s: %s", resp.Status(), url)
	}
	return nil
}

func DownloadFile(url string, path string) {
	if err := DownloadFileWithError(url, path); err != nil {
		PrintError("Failed to download file:", err)
	}
}
