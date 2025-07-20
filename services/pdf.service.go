package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/visakm/archetype/config"
	"github.com/visakm/archetype/models"
	"github.com/visakm/minio"
	"go.mongodb.org/mongo-driver/bson/primitive"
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

type PDFService struct {
	fileService *minio.FileService
}

func NewPDFService(fileService *minio.FileService) *PDFService {
	return &PDFService{
		fileService: fileService,
	}
}

func (s *PDFService) generatePDF(
	ctx context.Context,
	takeQuizID primitive.ObjectID,
	currentTime int64,
	modeCh <-chan *models.ModeBS,
	errCh chan<- error,
) <-chan *minio.FileBS {
	layoutCh := make(chan PDFLayout)
	fileCh := make(chan *minio.FileBS)
	objectName := fmt.Sprintf("result_%d.pdf", currentTime)
	// Get absolute path for tmp directory
	tmpDir, err := filepath.Abs("./tmp")
	if err != nil {
		errCh <- fmt.Errorf("failed to get absolute path: %v", err)
	}

	// Create tmp directory if it doesn't exist
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		errCh <- fmt.Errorf("failed to create tmp directory: %v", err)
	}

	go s.setLayout(modeCh, layoutCh)

	go s.handleFile(ctx, takeQuizID, currentTime, tmpDir, objectName, layoutCh, fileCh, errCh)
	return fileCh
}

func (s *PDFService) setLayout(modeCh <-chan *models.ModeBS, layoutCh chan<- PDFLayout) {
	defer close(layoutCh)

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
							Pos:   []int{400, 700},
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

	for mode := range modeCh {
		switch mode.Type {
		case models.ModeTypePrimary:
			layout.Pages["1"].Content.Text[0].Value = mode.Description
		case models.ModeTypeSupporting:
			layout.Pages["2"].Content.Text[0].Value = mode.Description
		case models.ModeTypeShadow:
			layout.Pages["3"].Content.Text[0].Value = mode.Description
		}
	}

	layoutCh <- layout
}

func (s *PDFService) handleFile(
	ctx context.Context,
	takeQuizID primitive.ObjectID,
	currentTime int64,
	tmpDir string,
	objectName string,
	layoutCh <-chan PDFLayout,
	fileCh chan<- *minio.FileBS,
	errCh chan<- error,
) {
	layout := <-layoutCh
	// Create a tmporary file with the updated configuration
	jsonFilePath := filepath.Join(tmpDir, fmt.Sprintf("pdf_layout_%d.json", currentTime))

	updatedLayout, err := json.MarshalIndent(layout, "", "  ")

	if err != nil {
		errCh <- err
	}

	if err := os.WriteFile(jsonFilePath, updatedLayout, 0644); err != nil {
		errCh <- err
	}

	// Create PDF using the updated configuration
	outputPath := filepath.Join(tmpDir, objectName)
	defer os.Remove(outputPath)
	err = api.CreateFile("", jsonFilePath, outputPath, model.NewDefaultConfiguration())

	if err != nil {
		errCh <- fmt.Errorf("error creating PDF: %v", err)
	}

	err = s.fileService.FUploadFile(
		ctx,
		objectName,
		outputPath,
		config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET,
		map[string]string{
			"type":         "quiz_result",
			"take_quiz_id": takeQuizID.Hex(),
		},
	)
	if err != nil {
		errCh <- fmt.Errorf("error uploading PDF: %v", err)
	}
	fileCh <- &minio.FileBS{
		Filepath:  fmt.Sprintf("%s/%s", config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET, objectName),
		CreatedAt: time.Now(),
	}
}
