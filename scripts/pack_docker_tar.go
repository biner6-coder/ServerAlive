//go:build ignore

package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// pack_docker_tar packages a statically-compiled Linux ServerAlive binary into a
// standard `docker load`-compatible Docker Image v1.2 tarball without requiring a Docker daemon.
func main() {
	binPath := flag.String("bin", "", "Path to compiled Linux serveralive binary")
	arch := flag.String("arch", "amd64", "Target architecture: amd64 or arm64")
	tag := flag.String("tag", "serveralive/serveralive:latest", "Docker RepoTag")
	extraTag := flag.String("extra-tag", "", "Additional Docker RepoTag")
	caCertPath := flag.String("cacert", "", "Optional path to cacert.pem for /etc/ssl/certs/ca-certificates.crt")
	outPath := flag.String("out", "", "Output .tar file path")
	flag.Parse()

	if *binPath == "" || *outPath == "" {
		fmt.Fprintln(os.Stderr, "usage: go run scripts/pack_docker_tar.go -bin <binary> -arch <amd64|arm64> -out <image.tar>")
		os.Exit(1)
	}

	binBytes, err := os.ReadFile(*binPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read binary: %v\n", err)
		os.Exit(1)
	}

	var caBytes []byte
	if *caCertPath != "" {
		caBytes, _ = os.ReadFile(*caCertPath)
	}
	if len(caBytes) == 0 {
		client := &http.Client{Timeout: 15 * time.Second}
		if resp, err := client.Get("https://curl.se/ca/cacert.pem"); err == nil && resp.StatusCode == 200 {
			caBytes, _ = io.ReadAll(resp.Body)
			_ = resp.Body.Close()
		}
	}

	fixedTime := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)

	// 1. Build uncompressed rootfs layer.tar in memory
	var layerBuf bytes.Buffer
	lw := tar.NewWriter(&layerBuf)

	dirs := []struct {
		name string
		mode int64
	}{
		{"app/", 0755},
		{"app/data/", 0755},
		{"etc/", 0755},
		{"etc/ssl/", 0755},
		{"etc/ssl/certs/", 0755},
		{"tmp/", 01777},
	}
	for _, d := range dirs {
		if err := lw.WriteHeader(&tar.Header{
			Typeflag: tar.TypeDir,
			Name:     d.name,
			Mode:     d.mode,
			ModTime:  fixedTime,
		}); err != nil {
			panic(err)
		}
	}

	// Write /app/serveralive executable
	if err := lw.WriteHeader(&tar.Header{
		Typeflag: tar.TypeReg,
		Name:     "app/serveralive",
		Size:     int64(len(binBytes)),
		Mode:     0755,
		ModTime:  fixedTime,
	}); err != nil {
		panic(err)
	}
	if _, err := lw.Write(binBytes); err != nil {
		panic(err)
	}

	// Write /etc/ssl/certs/ca-certificates.crt if available
	if len(caBytes) > 0 {
		if err := lw.WriteHeader(&tar.Header{
			Typeflag: tar.TypeReg,
			Name:     "etc/ssl/certs/ca-certificates.crt",
			Size:     int64(len(caBytes)),
			Mode:     0644,
			ModTime:  fixedTime,
		}); err != nil {
			panic(err)
		}
		if _, err := lw.Write(caBytes); err != nil {
			panic(err)
		}
	}

	// Write minimal /etc/passwd so non-root or UID lookups work smoothly
	passwd := []byte("root:x:0:0:root:/root:/sbin/nologin\n")
	_ = lw.WriteHeader(&tar.Header{
		Typeflag: tar.TypeReg,
		Name:     "etc/passwd",
		Size:     int64(len(passwd)),
		Mode:     0644,
		ModTime:  fixedTime,
	})
	_, _ = lw.Write(passwd)

	if err := lw.Close(); err != nil {
		panic(err)
	}

	layerBytes := layerBuf.Bytes()
	layerSum := sha256.Sum256(layerBytes)
	layerHex := hex.EncodeToString(layerSum[:])

	// 2. Build OCI / Docker Image Config JSON
	imageConfig := map[string]any{
		"created":      fixedTime.Format(time.RFC3339),
		"architecture": *arch,
		"os":           "linux",
		"config": map[string]any{
			"WorkingDir": "/app",
			"Entrypoint": []string{"/app/serveralive"},
			"Env": []string{
				"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
				"TZ=Asia/Shanghai",
				"SA_UI_PORT=10100",
				"SA_AGENT_PORT=10101",
				"SA_DATA_DIR=/app/data",
			},
			"ExposedPorts": map[string]any{
				"10100/tcp": map[string]any{},
				"10101/tcp": map[string]any{},
			},
			"Volumes": map[string]any{
				"/app/data": map[string]any{},
			},
			"Healthcheck": map[string]any{
				"Test":        []string{"CMD", "/app/serveralive", "-healthcheck"},
				"Interval":    30000000000,
				"Timeout":     5000000000,
				"StartPeriod": 10000000000,
				"Retries":     3,
			},
		},
		"rootfs": map[string]any{
			"type":     "layers",
			"diff_ids": []string{"sha256:" + layerHex},
		},
		"history": []map[string]any{
			{
				"created":    fixedTime.Format(time.RFC3339),
				"created_by": "ServerAlive multi-arch packager",
			},
		},
	}

	configBytes, err := json.MarshalIndent(imageConfig, "", "  ")
	if err != nil {
		panic(err)
	}
	configSum := sha256.Sum256(configBytes)
	configFileName := hex.EncodeToString(configSum[:]) + ".json"
	layerFileName := layerHex + "/layer.tar"

	tags := []string{*tag}
	if *extraTag != "" && *extraTag != *tag {
		tags = append(tags, *extraTag)
	}

	// 3. Build manifest.json
	manifest := []map[string]any{
		{
			"Config":   configFileName,
			"RepoTags": tags,
			"Layers":   []string{layerFileName},
		},
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		panic(err)
	}

	// 4. Write final outer Docker image tarball
	if err := os.MkdirAll(filepath.Dir(*outPath), 0755); err != nil {
		panic(err)
	}
	outFile, err := os.Create(*outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create output tar: %v\n", err)
		os.Exit(1)
	}
	defer outFile.Close()

	tw := tar.NewWriter(outFile)
	writeFileEntry := func(name string, data []byte) {
		if err := tw.WriteHeader(&tar.Header{
			Typeflag: tar.TypeReg,
			Name:     name,
			Size:     int64(len(data)),
			Mode:     0644,
			ModTime:  fixedTime,
		}); err != nil {
			panic(err)
		}
		if _, err := tw.Write(data); err != nil {
			panic(err)
		}
	}

	_ = tw.WriteHeader(&tar.Header{
		Typeflag: tar.TypeDir,
		Name:     layerHex + "/",
		Mode:     0755,
		ModTime:  fixedTime,
	})
	writeFileEntry(layerFileName, layerBytes)
	writeFileEntry(configFileName, configBytes)
	writeFileEntry("manifest.json", manifestBytes)

	if err := tw.Close(); err != nil {
		panic(err)
	}

	fmt.Printf("Packaged Docker image (%s) -> %s (%.2f MB)\n", *arch, *outPath, float64(len(layerBytes))/1024/1024)
}
