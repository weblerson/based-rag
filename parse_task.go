package main

import (
	"bytes"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// TODO: rename to the service name later
const mineruBaseUrl = "http://127.0.0.1:8000"

func FileHandling(path string, outputDir string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("files", filepath.Base(path))
	if err != nil {
		return err
	}

	if _, err := io.Copy(part, file); err != nil {
		return err
	}

	if outputDir != "" {
		if err := writer.WriteField("output_dir", outputDir); err != nil {
			return err
		}
	}

	if err := writer.WriteField("return_middle_json", "true"); err != nil {
		return err
	}

	if err := writer.Close(); err != nil {
		return err
	}

	parseUrl := mineruBaseUrl + "/file_parse"
	req, err := http.NewRequest(
		http.MethodPost,
		parseUrl,
		&body,
	)

	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	log.Printf("MinerU response (%d): %s\n", resp.StatusCode, respBody)

	return nil
}

func FolderHandling(path string, outputDir string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			log.Println("Skipping directory...")

			continue
		}

		// TODO: this will change on the future to full image and Office documents support
		if filepath.Ext(entry.Name()) != ".pdf" {
			continue
		}

		fullPath := filepath.Join(path, entry.Name())
		if err := FileHandling(fullPath, outputDir); err != nil {
			log.Printf("Failed to parse %s. Skipping...\n", entry.Name())

			continue
		}
	}

	return nil
}

func RunProcessingParseTask(target *string) error {
	log.Println("Starting parse task.")

	targetType, err := os.Stat(*target)

	if err != nil {
		return err
	}

	if !targetType.IsDir() {
		log.Printf("Parsing %s file.\n", *target)

		// TODO: read output directory from env
		err = FileHandling(*target, "results")
		if err != nil {
			return err
		}
	}

	log.Printf("Parsing %s folder.\n", *target)
	err = FolderHandling(*target, "results") // TODO: same here
	if err != nil {
		return err
	}

	log.Println("Finished parse task")

	return nil
}
