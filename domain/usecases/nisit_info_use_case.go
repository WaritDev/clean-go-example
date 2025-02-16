package usecases

import (
	"context"
	"mime/multipart"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/cnc-csku/recruiting-web-backend/internal/infrastructure/storage"
	"github.com/cnc-csku/recruiting-web-backend/utils"
)

type NisitInfoUseCase interface {
	Create(ctx context.Context, req *requests.NisitInfoCreateRequest, userId string) error
	Edit(ctx context.Context, req *requests.NisitInfoEditRequest, id uuid.UUID) error
	GetNisitInfoById(ctx context.Context, id string) (*responses.NisitInfoResponse, error)
	GetNisitInfos(ctx context.Context, filter *requests.NisitInfosFilter) ([]responses.NisitInfoWithYearResponse, error)
	GetNisitInfosForm(ctx context.Context, userId string) (*responses.NisitInfoFormResponse, error)
	GetNisitInfoFormByNisitUuid(ctx context.Context, id string) (*responses.NisitInfoFormResponse, error)
	Upload(ctx context.Context, file *multipart.FileHeader) (string, error)
}

type nisitInfoService struct {
	nisitInfoRepo       repositories.NisitInfoRepository
	applicationInfoRepo repositories.ApplicationInfoRepository
	s3Client            storage.S3Client
	cfg                 *configs.Config
}

func NewNisitInfoService(
	nisitInfoRepo repositories.NisitInfoRepository,
	applicationInfoRepo repositories.ApplicationInfoRepository,
	s3Client storage.S3Client,
	cfg *configs.Config,
) NisitInfoUseCase {
	return &nisitInfoService{
		nisitInfoRepo:       nisitInfoRepo,
		applicationInfoRepo: applicationInfoRepo,
		s3Client:            s3Client,
		cfg:                 cfg,
	}
}

func (n *nisitInfoService) Create(ctx context.Context, req *requests.NisitInfoCreateRequest, userId string) error {
	// Create Application Info First
	id, err := n.applicationInfoRepo.Create(ctx, req)
	if err != nil {
		return err
	}

	// Create Nisit Info
	return n.nisitInfoRepo.Create(ctx, req, userId, id)
}

func (n *nisitInfoService) Edit(ctx context.Context, req *requests.NisitInfoEditRequest, id uuid.UUID) error {
	return n.nisitInfoRepo.Update(ctx, req, id)
}

func (n *nisitInfoService) GetNisitInfoById(ctx context.Context, id string) (*responses.NisitInfoResponse, error) {
	nisitInfo, err := n.nisitInfoRepo.FindNisitInfoById(ctx, id)

	if err != nil {
		return nil, err
	}

	if nisitInfo == nil {
		return nil, exceptions.ErrNisitInfoNotFound
	}
	b, o := utils.ExtractS3ObjectInfo(nisitInfo.ImageURL)
	pictureSignedURL, err := n.s3Client.GetSignedURL(ctx, b, o, 12*time.Hour)
	if err != nil {
		return nil, err
	}

	return &responses.NisitInfoResponse{
		ID:                nisitInfo.ID,
		UserId:            nisitInfo.UserId,
		NisitId:           nisitInfo.NisitId,
		Name:              nisitInfo.Name,
		Lastname:          nisitInfo.Lastname,
		Nickname:          nisitInfo.Nickname,
		TypeOfDpm:         nisitInfo.TypeOfDpm,
		SocialContact:     nisitInfo.SocialContact,
		PhoneNumber:       nisitInfo.PhoneNumber,
		CurrentLiving:     nisitInfo.CurrentLiving,
		ImageName:         o,
		ImageURL:          pictureSignedURL,
		ApplicationInfoId: nisitInfo.ApplicationInfoId,
		CreatedAt:         nisitInfo.CreatedAt,
		UpdatedAt:         nisitInfo.UpdatedAt,
	}, nil
}

func (n *nisitInfoService) GetNisitInfos(ctx context.Context, filter *requests.NisitInfosFilter) ([]responses.NisitInfoWithYearResponse, error) {
	res, err := n.nisitInfoRepo.GetNisitInfos(ctx, filter)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	var wg sync.WaitGroup
	errChan := make(chan error, len(res))
	for i := range res {
		wg.Add(1)
		go func(nisit *responses.NisitInfoWithYearResponse) {
			defer wg.Done()
			b, o := utils.ExtractS3ObjectInfo(nisit.ImageURL)
			imageURL, err := n.s3Client.GetSignedURL(ctx, b, o, 12*time.Hour)
			if err != nil {
				errChan <- err
				return
			}
			nisit.ImageURL = imageURL
			nisit.ImageName = o
		}(&res[i])
	}
	wg.Wait()
	close(errChan)
	if len(errChan) > 0 {
		return nil, <-errChan
	}

	return res, nil
}

// GetNisitInfosForm implements NisitInfoUseCase.
func (n *nisitInfoService) GetNisitInfosForm(ctx context.Context, userId string) (*responses.NisitInfoFormResponse, error) {
	if userId == "" {
		return nil, exceptions.ErrFieldRequired
	}

	res, err := n.nisitInfoRepo.GetNisitForm(ctx, userId)
	if err != nil {
		return nil, err
	}

	if res == nil {
		return nil, nil
	}
	b1, o1 := utils.ExtractS3ObjectInfo(res.ImageURL)
	imageURL, err := n.s3Client.GetSignedURL(ctx, b1, o1, 12*time.Hour)
	if err != nil {
		return nil, err
	}
	b2, o2 := utils.ExtractS3ObjectInfo(res.TranscriptURL)
	transcriptURL, err := n.s3Client.GetSignedURL(ctx, b2, o2, 12*time.Hour)
	if err != nil {
		return nil, err
	}

	res.ImageURL = imageURL
	res.ImageName = o1
	res.ImageBucket = b1
	res.TranscriptURL = transcriptURL
	res.TranscriptName = o2
	res.TranscriptBucket = b2
	return res, nil
}

// GetNisitInfoFormByNisitUuid implements NisitInfoUseCase.
func (n *nisitInfoService) GetNisitInfoFormByNisitUuid(ctx context.Context, id string) (*responses.NisitInfoFormResponse, error) {
	if id == "" {
		return nil, exceptions.ErrFieldRequired
	}

	res, err := n.nisitInfoRepo.GetNisitFormByNisitUuid(ctx, id)
	if err != nil {
		return nil, err
	}

	if res == nil {
		return nil, nil
	}
	b1, o1 := utils.ExtractS3ObjectInfo(res.ImageURL)
	imageURL, err := n.s3Client.GetSignedURL(ctx, b1, o1, 12*time.Hour)
	if err != nil {
		return nil, err
	}
	b2, o2 := utils.ExtractS3ObjectInfo(res.TranscriptURL)
	transcriptURL, err := n.s3Client.GetSignedURL(ctx, b2, o2, 12*time.Hour)
	if err != nil {
		return nil, err
	}
	res.ImageURL = imageURL
	res.TranscriptURL = transcriptURL
	res.ImageName = o1
	res.ImageBucket = b1
	res.TranscriptName = o2
	return res, nil
}

func (n *nisitInfoService) Upload(ctx context.Context, file *multipart.FileHeader) (string, error) {
	buffer, err := file.Open()
	if err != nil {
		return "", err
	}

	defer buffer.Close()

	objectName := file.Filename
	fileBuffer := buffer
	contentType := file.Header["Content-Type"][0]
	fileSize := file.Size

	// Allow only image and pdf
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "application/pdf" {
		return "", exceptions.ErrInvalidFileFormat
	}
	var bucket string
	if contentType == "application/pdf" {
		bucket = "cnc-recruit-pdf-dev"
	} else {
		bucket = "cnc-recruit-image-dev"
	}
	return n.s3Client.Upload(ctx, bucket, objectName, fileBuffer, fileSize, contentType)
}
