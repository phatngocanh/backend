package serviceimplement

import (
	"context"
	"strings"
	"time"

	"github.com/pna/management-app-backend/internal/bean"
	"github.com/pna/management-app-backend/internal/domain/entity"
	"github.com/pna/management-app-backend/internal/domain/model"
	"github.com/pna/management-app-backend/internal/repository"
	"github.com/pna/management-app-backend/internal/service"
	"github.com/pna/management-app-backend/internal/utils/error_utils"
	log "github.com/sirupsen/logrus"
)

type CustomerProductService struct {
	customerRepository        repository.CustomerRepository
	customerProductRepository repository.CustomerProductRepository
	productImageRepository    repository.ProductImageRepository
	s3Service                 bean.S3Service
}

func NewCustomerProductService(
	customerRepository repository.CustomerRepository,
	customerProductRepository repository.CustomerProductRepository,
	productImageRepository repository.ProductImageRepository,
	s3Service bean.S3Service,
) service.CustomerProductService {
	return &CustomerProductService{customerRepository: customerRepository, customerProductRepository: customerProductRepository, productImageRepository: productImageRepository, s3Service: s3Service}
}

func (s *CustomerProductService) Create(ctx context.Context, customerID int, request model.CreateCustomerProductRequest) (*model.CustomerProductResponse, string) {
	customer, err := s.customerRepository.GetOneByIDQuery(ctx, customerID, nil)
	if err != nil {
		log.Error("CustomerProductService.Create Error when get customer: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	if customer == nil {
		return nil, error_utils.ErrorCode.NOT_FOUND
	}

	customerProduct := &entity.CustomerProduct{
		CustomerID: customer.ID,
		ProductID:  request.ProductID,
		Price:      request.Price,
	}

	err = s.customerProductRepository.CreateCommand(ctx, customerProduct, nil)
	if err != nil {
		log.Error("CustomerProductService.Create Error when create customer product: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	return &model.CustomerProductResponse{
		ID:         customerProduct.ID,
		CustomerID: customer.ID,
		ProductID:  request.ProductID,
		Price:      request.Price,
	}, ""
}

func (s *CustomerProductService) GetAllByCustomerID(ctx context.Context, customerID int) (*model.GetAllCustomerProductsResponse, string) {
	customer, err := s.customerRepository.GetOneByIDQuery(ctx, customerID, nil)
	if err != nil {
		log.Error("CustomerProductService.GetAllByCustomerID Error when get customer: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	customerProducts, err := s.customerProductRepository.GetAllByCustomerIDQuery(ctx, customer.ID, nil)
	if err != nil {
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	customerProductResponses := make([]model.CustomerProductResponse, 0)
	for _, customerProduct := range customerProducts {
		images, err := s.productImageRepository.GetByProductIDQuery(ctx, customerProduct.ProductID, nil)
		if err != nil {
			return nil, error_utils.ErrorCode.DB_DOWN
		}

		imageResponses := make([]model.ProductImageResponse, 0)
		for _, image := range images {
			if strings.HasSuffix(image.ImageKey, ".pdf") {
				continue
			}
			signedURL, err := s.s3Service.GenerateSignedDownloadURL(ctx, image.ImageKey, 5*time.Minute)
			if err != nil {
				log.Error("CustomerProductService.GetAllByCustomerID Error generating signed URL: " + err.Error())
				return nil, error_utils.ErrorCode.INTERNAL_SERVER_ERROR
			}
			imageResponses = append(imageResponses, model.ProductImageResponse{
				ID:        image.ID,
				ProductID: image.ProductID,
				ImageURL:  signedURL,
				ImageKey:  image.ImageKey,
			})
		}

		customerProductResponses = append(customerProductResponses, model.CustomerProductResponse{
			ID:         customerProduct.ID,
			CustomerID: customerProduct.CustomerID,
			ProductID:  customerProduct.ProductID,
			Price:      customerProduct.Price,
			Product: model.ProductForCustomerProductResponse{
				Code:   customerProduct.Code,
				Name:   customerProduct.Name,
				Images: imageResponses,
			},
		})
	}
	return &model.GetAllCustomerProductsResponse{CustomerProducts: customerProductResponses}, ""
}

func (s *CustomerProductService) DeleteByCustomerIDAndProductID(ctx context.Context, customerID int, productID int) string {
	customer, err := s.customerRepository.GetOneByIDQuery(ctx, customerID, nil)
	if err != nil {
		log.Error("CustomerProductService.DeleteByCustomerIDAndProductID Error when get customer: " + err.Error())
		return error_utils.ErrorCode.DB_DOWN
	}

	err = s.customerProductRepository.DeleteByCustomerIDAndProductIDCommand(ctx, customer.ID, productID, nil)
	if err != nil {
		log.Error("CustomerProductService.DeleteByCustomerIDAndProductID Error when delete customer product: " + err.Error())
		return error_utils.ErrorCode.DB_DOWN
	}

	return ""
}

func (s *CustomerProductService) Update(ctx context.Context, request model.UpdateCustomerProductRequest) (*model.CustomerProductResponse, string) {
	customerProduct, err := s.customerProductRepository.GetOneByIDQuery(ctx, request.ID, nil)
	if err != nil {
		log.Error("CustomerProductService.Update Error when get customer product: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	if customerProduct == nil {
		return nil, error_utils.ErrorCode.NOT_FOUND
	}

	if request.Price != nil {
		customerProduct.Price = *request.Price
	}

	err = s.customerProductRepository.UpdateCommand(ctx, customerProduct, nil)
	if err != nil {
		log.Error("CustomerProductService.Update Error when update customer product: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	return &model.CustomerProductResponse{
		CustomerID: customerProduct.CustomerID,
		ProductID:  customerProduct.ProductID,
		Price:      customerProduct.Price,
	}, ""
}
