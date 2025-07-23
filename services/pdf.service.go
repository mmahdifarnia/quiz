package services

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/visakm/archetype/config"
	"github.com/visakm/archetype/models"
	"github.com/visakm/minio"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PDFService struct {
	minioService *minio.MinioService
}

func NewPDFService(minioService *minio.MinioService) *PDFService {
	return &PDFService{
		minioService: minioService,
	}
}

type PFD_ARCHETYPE_MAP map[models.ArchetypeNameBS]uint8
type PDF_MODE_MAP map[models.ModeTypeBS]uint8

var pdf_archetype_map = map[models.ArchetypeNameBS]uint8{
	models.Mirror:            1,
	models.Map:               2,
	models.Collectivephile:   3,
	models.LimitialSwimmer:   4,
	models.SymbolicArchitect: 5,
	models.EchoWeaver:        6,
	models.SignalSplitter:    7,
}

var pdf_mode_map = map[models.ModeTypeBS]uint8{
	models.ModeTypePrimary:    1,
	models.ModeTypeSupporting: 2,
	models.ModeTypeShadow:     3,
}

func (s *PDFService) MergePDF(
	ctx context.Context,
	takeQuizID primitive.ObjectID,
	currentTime int64,
	modeCh <-chan *models.ModeBS,
	errCh chan<- error,
) <-chan *minio.FileBS {
	fileCh := make(chan *minio.FileBS, 1)
	objectName := fmt.Sprintf("result_%d.pdf", currentTime)

	go func() {
		defer close(fileCh)

		// Initialize slice with 3 elements
		inputFiles := make([]string, 3)

		contentMetaData := map[string]string{}

		for mode := range modeCh {
			switch mode.Type {
			case models.ModeTypePrimary:
				inputFiles[0] = getPDFPath(mode.Archetype.Name, mode.Type)
				contentMetaData[string(models.ModeTypePrimary)] = string(mode.Archetype.Name)
			case models.ModeTypeSupporting:
				inputFiles[1] = getPDFPath(mode.Archetype.Name, mode.Type)
				contentMetaData[string(models.ModeTypeSupporting)] = string(mode.Archetype.Name)
			case models.ModeTypeShadow:
				inputFiles[2] = getPDFPath(mode.Archetype.Name, mode.Type)
				contentMetaData[string(models.ModeTypeShadow)] = string(mode.Archetype.Name)
			}
		}
		// First merge the PDFs into a single PDF
		// Create tmp directory if it doesn't exist
		if err := os.MkdirAll("tmp", 0755); err != nil {
			errCh <- fmt.Errorf("error creating tmp directory: %v", err)
			return
		}

		mergedPDFPath := fmt.Sprintf("tmp/temp_merged_%d.pdf", currentTime)
		err := api.MergeCreateFile(inputFiles, mergedPDFPath, false, nil)
		if err != nil {
			errCh <- fmt.Errorf("error merging PDFs: %v", err)
			return
		}
		// Create a zip file containing the merged PDF
		zipPath := fmt.Sprintf("tmp/temp_merged_%d.zip", currentTime)
		zipFile, err := os.Create(zipPath)
		if err != nil {
			errCh <- fmt.Errorf("error creating zip file: %v", err)
			return
		}
		defer os.Remove(zipPath)
		defer os.Remove(mergedPDFPath)

		zipWriter := zip.NewWriter(zipFile)

		// Add the merged PDF to the zip
		pdfFile, err := os.Open(mergedPDFPath)
		if err != nil {
			errCh <- fmt.Errorf("error opening merged PDF: %v", err)
			return
		}
		defer pdfFile.Close()

		pdfInfo, err := pdfFile.Stat()
		if err != nil {
			errCh <- fmt.Errorf("error getting PDF file info: %v", err)
			return
		}

		header, err := zip.FileInfoHeader(pdfInfo)
		if err != nil {
			errCh <- fmt.Errorf("error creating zip header: %v", err)
			return
		}
		header.Name = fmt.Sprintf("result_%d.pdf", currentTime)
		header.Method = zip.Deflate

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			errCh <- fmt.Errorf("error creating zip entry: %v", err)
			return
		}

		_, err = io.Copy(writer, pdfFile)
		if err != nil {
			errCh <- fmt.Errorf("error copying PDF to zip: %v", err)
			return
		}

		// Close the zip writer before uploading to ensure the zip file is complete
		err = zipWriter.Close()
		if err != nil {
			errCh <- fmt.Errorf("error closing zip writer: %v", err)
			return
		}

		// Get zip file info before closing
		zipFileInfo, err := zipFile.Stat()
		if err != nil {
			errCh <- fmt.Errorf("error getting zip file info: %v", err)
			return
		}

		// Close the zip file before uploading
		err = zipFile.Close()
		if err != nil {
			errCh <- fmt.Errorf("error closing zip file: %v", err)
			return
		}

		// Update object name to reflect zip format
		objectName = fmt.Sprintf("result_%d.zip", currentTime)

		var metaData = make(map[string]string)
		maps.Copy(metaData, contentMetaData)
		// metaData["content_type"] = "application/zip"
		metaData["type"] = "quiz_result"
		metaData["take_quiz_id"] = takeQuizID.Hex()
		metaData["version"] = "1.0.0"
		metaData["content_length"] = fmt.Sprintf("%d", zipFileInfo.Size())
		// Upload the merged PDF to MinIO
		err = s.minioService.FUploadFile(
			ctx,
			objectName,
			zipPath,
			config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET,
			metaData,
		)
		if err != nil {
			errCh <- fmt.Errorf("error uploading PDF: %v", err)
			return
		}

		metadata := make(map[string]interface{})
		for k, v := range metaData {
			metadata[k] = v
		}

		fileCh <- &minio.FileBS{
			Filepath:  fmt.Sprintf("%s/%s", config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET, objectName),
			CreatedAt: time.Now(),
			Metadata:  metadata,
		}
	}()

	return fileCh
}

func getPDFPath(archetype models.ArchetypeNameBS, mode models.ModeTypeBS) string {
	return fmt.Sprintf("pdfs-v1.0.0/%d_%d.pdf", pdf_archetype_map[archetype], pdf_mode_map[mode])
}

// err = s.minioService.FUploadFile(
// 	ctx,
// 	objectName,
// 	outputPath,
// 	config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET,
// 	map[string]string{
// 		"type":         "quiz_result",
// 		"take_quiz_id": takeQuizID.Hex(),
// 	},
// )
// if err != nil {
// 	errCh <- fmt.Errorf("error uploading PDF: %v", err)
// }
// fileCh <- &minio.FileBS{
// 	Filepath:  fmt.Sprintf("%s/%s", config.APP_CONFIG.MINIO_QUIZ_RESULT_BUCKET, objectName),
// 	CreatedAt: time.Now(),
// }
