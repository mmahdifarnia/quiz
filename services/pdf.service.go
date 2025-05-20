package services

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/visakm/archetype/graph/models"
)

// PDFLayout represents the JSON structure for PDF configuration
type PDFLayout struct {
	Paper      string                 `json:"paper"`
	ContentBox bool                   `json:"contentBox"`
	Guides     bool                   `json:"guides"`
	Debug      bool                   `json:"debug"`
	Origin     string                 `json:"origin"`
	BgCol      string                 `json:"bgcol"`
	Fonts      map[string]interface{} `json:"fonts"`
	Pages      map[string]struct {
		Content Content `json:"content"`
	} `json:"pages"`
}

type Font struct {
	Name string `json:"name"`
	Size int    `json:"size"`
}

type Text struct {
	Value string `json:"value"`
	Pos   []int  `json:"pos"`
	Font  Font   `json:"font"`
}

type Content struct {
	Text []Text `json:"text"`
}

type PDFService struct{}

func NewPDFService() *PDFService {
	return &PDFService{}
}

func (s *PDFService) generatePDF(result *models.Result) error {
	// Get absolute path for tmp directory
	tmpDir, err := filepath.Abs("./tmp")
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %v", err)
	}

	// Create tmp directory if it doesn't exist
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return fmt.Errorf("failed to create tmp directory: %v", err)
	}

	// Create default PDF layout
	layout := PDFLayout{
		Paper:      "A4",
		ContentBox: true,
		Guides:     false,
		Debug:      true,
		Origin:     "LL",
		BgCol:      "#FFFFFF",
		Fonts: map[string]interface{}{
			"default": map[string]interface{}{
				"name": "Helvetica",
				"size": 24,
				"col":  "#000000",
			},
		},
		Pages: map[string]struct {
			Content Content `json:"content"`
		}{
			"1": {
				Content: Content{
					Text: []Text{
						{
							Value: "Primary Mode",
							Pos:   []int{100, 700},
							Font: Font{
								Name: "Helvetica",
								Size: 24,
							},
						},
					},
				},
			},
			"2": {
				Content: Content{
					Text: []Text{
						{
							Value: "Supporting Information",
							Pos:   []int{100, 700},
							Font: Font{
								Name: "Helvetica",
								Size: 12,
							},
						},
					},
				},
			},
			"3": {
				Content: Content{
					Text: []Text{
						{
							Value: "Shadow Information",
							Pos:   []int{100, 700},
							Font: Font{
								Name: "Helvetica",
								Size: 12,
							},
						},
					},
				},
			},
		},
	}

	// Update the content with result data
	// Page 1: Primary Mode
	if result.PrimaryMode != nil {
		layout.Pages["1"].Content.Text[0].Value = result.PrimaryMode.Description
	}

	// Page 2: Supporting Information
	if result.SupportingMode != nil {
		layout.Pages["2"].Content.Text[0].Value = result.SupportingMode.Description
	}

	// Page 3: Shadow Information
	if result.ShadowMode != nil {
		layout.Pages["3"].Content.Text[0].Value = result.ShadowMode.Description

	}

	currentTime := time.Now().Unix()

	// Create a tmporary file with the updated configuration
	jsonFilePath := filepath.Join(tmpDir, fmt.Sprintf("pdf_layout_%d.json", currentTime))
	updatedLayout, err := json.MarshalIndent(layout, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(jsonFilePath, updatedLayout, 0644); err != nil {
		return err
	}

	defer os.Remove(jsonFilePath)

	// Create PDF using the updated configuration
	outputPath := filepath.Join(tmpDir, fmt.Sprintf("result_output_%d.pdf", currentTime))
	err = api.CreateFile("", jsonFilePath, outputPath, model.NewDefaultConfiguration())
	if err != nil {
		log.Printf("Error creating PDF: %v", err)
		return err
	}

	return nil
}
