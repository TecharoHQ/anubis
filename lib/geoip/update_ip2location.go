package geoip

import (
	"archive/zip"
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const defaultIP2LocationEndpoint = "https://www.ip2location.com/download/"

var ErrMissingMMDBInArchive = errors.New("geoip: downloaded IP2Location archive does not contain an .mmdb file")

type ip2locationHTTPError struct {
	statusCode int
}

func (e ip2locationHTTPError) Error() string {
	return fmt.Sprintf("unexpected HTTP status %d", e.statusCode)
}

type ip2locationDownloader struct {
	httpClient *http.Client
	token      string
	endpoint   string
}

func newIP2LocationDownloader(httpClient *http.Client, token string, endpoint *string) *ip2locationDownloader {
	ep := defaultIP2LocationEndpoint
	if endpoint != nil && *endpoint != "" {
		ep = *endpoint
	}
	return &ip2locationDownloader{
		httpClient: httpClient,
		token:      token,
		endpoint:   ep,
	}
}

func (d *ip2locationDownloader) download(ctx context.Context, edition, currentMD5 string) (*downloadResult, error) {
	u, err := url.Parse(d.endpoint)
	if err != nil {
		return nil, fmt.Errorf("parsing IP2Location endpoint: %w", err)
	}
	q := u.Query()
	q.Set("token", d.token)
	q.Set("file", edition)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("creating IP2Location request: %w", err)
	}

	resp, err := d.httpClient.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return nil, fmt.Errorf("requesting IP2Location database: %w", urlErr.Err)
		}
		return nil, fmt.Errorf("requesting IP2Location database: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return nil, ip2locationHTTPError{statusCode: resp.StatusCode}
	}

	// Stream the ZIP archive to a temporary file so large archives are never
	// buffered in memory.
	zipFile, err := os.CreateTemp("", "anubis-ip2location-*.zip")
	if err != nil {
		return nil, fmt.Errorf("creating temporary archive file: %w", err)
	}
	zipPath := zipFile.Name()
	defer func() {
		_ = zipFile.Close()
		_ = os.Remove(zipPath)
	}()

	zipSize, err := io.Copy(zipFile, io.LimitReader(resp.Body, maxDatabaseSize+1))
	if err != nil {
		return nil, fmt.Errorf("downloading IP2Location archive: %w", err)
	}
	if zipSize > maxDatabaseSize {
		return nil, fmt.Errorf("%w: archive larger than %d bytes", ErrDatabaseTooLarge, maxDatabaseSize)
	}

	zr, err := zip.NewReader(zipFile, zipSize)
	if err != nil {
		return nil, fmt.Errorf("opening IP2Location archive as zip: %w", err)
	}

	var mmdbEntry *zip.File
	for _, f := range zr.File {
		if !f.FileInfo().IsDir() && strings.EqualFold(filepath.Ext(f.Name), ".mmdb") {
			mmdbEntry = f
			break
		}
	}
	if mmdbEntry == nil {
		return nil, ErrMissingMMDBInArchive
	}

	rc, err := mmdbEntry.Open()
	if err != nil {
		return nil, fmt.Errorf("opening mmdb entry in archive: %w", err)
	}
	defer rc.Close() //nolint:errcheck

	mmdbFile, err := os.CreateTemp("", "anubis-ip2location-*.mmdb")
	if err != nil {
		return nil, fmt.Errorf("creating temporary mmdb file: %w", err)
	}
	mmdbPath := mmdbFile.Name()
	cleanupMMDB := func() {
		_ = mmdbFile.Close()
		_ = os.Remove(mmdbPath)
	}

	h := md5.New()
	n, err := io.Copy(io.MultiWriter(mmdbFile, h), io.LimitReader(rc, maxDatabaseSize+1))
	if err != nil {
		cleanupMMDB()
		return nil, fmt.Errorf("extracting mmdb from archive: %w", err)
	}
	if n > maxDatabaseSize {
		cleanupMMDB()
		return nil, fmt.Errorf("%w: extracted mmdb larger than %d bytes", ErrDatabaseTooLarge, maxDatabaseSize)
	}

	gotMD5 := hex.EncodeToString(h.Sum(nil))
	if currentMD5 != "" && gotMD5 == currentMD5 {
		cleanupMMDB()
		return &downloadResult{updateAvailable: false}, nil
	}

	if _, err := mmdbFile.Seek(0, io.SeekStart); err != nil {
		cleanupMMDB()
		return nil, fmt.Errorf("rewinding extracted mmdb: %w", err)
	}

	return &downloadResult{
		updateAvailable: true,
		md5:             gotMD5,
		reader:          &tempFileReadCloser{File: mmdbFile, path: mmdbPath},
	}, nil
}

type tempFileReadCloser struct {
	*os.File
	path string
}

func (t *tempFileReadCloser) Close() error {
	err := t.File.Close()
	_ = os.Remove(t.path)
	return err
}
