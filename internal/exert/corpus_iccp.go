package main

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	iccpZipURL           = "https://static.developer.mastercard.com/content/iccp/uploads/ICCP_WSDL_XSD.zip"
	maxICCPZipFileBytes  = 32 << 20
	maxICCPZipTotalBytes = 128 << 20
	maxICCPZipFiles      = 512
)

func (e *env) execICCPCorpus(ctx context.Context, root, apicBin, resolverBin, cacheDir, workDir string, refresh, fetchOnly bool) error {
	extractDir, err := e.seedICCPCorpus(ctx, root, cacheDir, refresh)
	if err != nil {
		return err
	}
	if fetchOnly {
		return nil
	}

	iccpWork := filepath.Join(workDir, "iccp")
	sep26Dir := filepath.Join(iccpWork, "sep26")
	if err := os.MkdirAll(sep26Dir, 0o750); err != nil {
		return err
	}

	absExtract, err := filepath.Abs(extractDir)
	if err != nil {
		return err
	}

	for _, name := range []string{"PurchaseControl.wsdl", "PurchaseControl2.wsdl", "PurchaseControlInternal.wsdl"} {
		inPath := filepath.Join(absExtract, "Feb24_ICCP_WSDL-XSD", name)
		outPath := filepath.Join(iccpWork, name+".json")
		if _, errOut, err := e.runner.Run(
			ctx, root,
			"env",
			"RESOLVER_ROOT="+absExtract,
			"RESOLVER_BASE=Feb24_ICCP_WSDL-XSD",
			apicBin, "convert", "-to", "openapi@3.2",
			"-in", inPath, "-out", outPath,
			"-resolver", resolverBin,
		); err != nil {
			return fmt.Errorf("strict convert %s: %w (%s)", name, err, strings.TrimSpace(string(errOut)))
		}
	}

	sep26In := filepath.Join(absExtract, "September26_ICCP_XSD", "PurchaseControl2-2026.xsd")
	sep26OAS := filepath.Join(iccpWork, "sep26.partial.json")
	sep26DAG := filepath.Join(iccpWork, "sep26.dag.json")
	sep26Go := filepath.Join(sep26Dir, "models_gen.go")

	if _, errOut, err := e.runner.Run(ctx, root, apicBin, "convert", "-to", "openapi@3.2", "-partial", "-in", sep26In, "-out", sep26OAS, "-graph", sep26DAG); err != nil {
		return fmt.Errorf("partial convert sep26: %w (%s)", err, strings.TrimSpace(string(errOut)))
	}
	if _, errOut, err := e.runner.Run(ctx, root, apicBin, "generate", "-in", sep26OAS, "-out", sep26Go, "-pkg", "sep26", "-components", "none"); err != nil {
		return fmt.Errorf("generate sep26 models: %w (%s)", err, strings.TrimSpace(string(errOut)))
	}
	return e.verifyCorpusGoMod(ctx, sep26Dir, "iccp_sep26")
}

func (e *env) seedICCPCorpus(ctx context.Context, root, cacheDir string, refresh bool) (string, error) {
	zipPath := filepath.Join(cacheDir, "ICCP_WSDL_XSD.zip")
	extractDir := filepath.Join(cacheDir, "ICCP_WSDL_XSD")
	sentinel := filepath.Join(extractDir, "Feb24_ICCP_WSDL-XSD", "PurchaseControl.wsdl")

	if !refresh {
		if info, err := os.Stat(sentinel); err == nil && info.Size() > 0 {
			return extractDir, nil
		}
	}
	info, err := os.Stat(zipPath)
	if refresh || err != nil || info.Size() == 0 {
		if _, errOut, err := e.runner.Run(ctx, root, "curl", "-fsSL", iccpZipURL, "-o", zipPath); err != nil {
			return "", fmt.Errorf("fetch %s: %w (%s)", iccpZipURL, err, strings.TrimSpace(string(errOut)))
		}
	}
	if refresh {
		if err := os.RemoveAll(extractDir); err != nil {
			return "", fmt.Errorf("clean iccp dir: %w", err)
		}
	}
	if err := extractZipSafe(zipPath, extractDir); err != nil {
		return "", fmt.Errorf("extract %s: %w", zipPath, err)
	}
	return extractDir, nil
}

func extractZipSafe(zipPath, dstDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer func() { _ = zr.Close() }()

	if len(zr.File) > maxICCPZipFiles {
		return fmt.Errorf("zip contains too many entries (%d > %d)", len(zr.File), maxICCPZipFiles)
	}
	if err := os.MkdirAll(dstDir, 0o750); err != nil {
		return err
	}
	dstAbs, err := filepath.Abs(dstDir)
	if err != nil {
		return err
	}

	var totalBytes int64
	for _, f := range zr.File {
		relName := strings.TrimPrefix(strings.ReplaceAll(f.Name, "\\", "/"), "./")
		relName = strings.TrimPrefix(relName, "ICCP_WSDL_XSD/")
		if relName == "" || strings.HasPrefix(relName, "__MACOSX/") || strings.HasSuffix(relName, "/.DS_Store") || relName == ".DS_Store" {
			continue
		}
		if strings.HasPrefix(relName, "/") {
			return fmt.Errorf("zip entry %q escapes destination", f.Name)
		}
		target := filepath.Clean(filepath.Join(dstAbs, filepath.FromSlash(relName)))
		rel, err := filepath.Rel(dstAbs, target)
		if err != nil || rel == "." || !filepath.IsLocal(rel) {
			return fmt.Errorf("zip entry %q escapes destination", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o750); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return err
		}
		n, err := copyZipEntryBounded(f, target)
		if err != nil {
			return err
		}
		totalBytes += n
		if totalBytes > maxICCPZipTotalBytes {
			return fmt.Errorf("zip extraction exceeded %d bytes", maxICCPZipTotalBytes)
		}
	}
	return nil
}

func copyZipEntryBounded(f *zip.File, target string) (int64, error) {
	rc, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer func() { _ = rc.Close() }()

	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(out, io.LimitReader(rc, maxICCPZipFileBytes+1))
	closeErr := out.Close()
	if copyErr != nil {
		return 0, copyErr
	}
	if closeErr != nil {
		return 0, closeErr
	}
	if n > maxICCPZipFileBytes {
		_ = os.Remove(target)
		return 0, fmt.Errorf("zip entry %q exceeds %d bytes", f.Name, maxICCPZipFileBytes)
	}
	return n, nil
}
