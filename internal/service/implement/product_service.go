package serviceimplement

import (
	"math"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/pna/management-app-backend/internal/bean"
	"github.com/pna/management-app-backend/internal/domain/entity"
	"github.com/pna/management-app-backend/internal/domain/model"
	"github.com/pna/management-app-backend/internal/repository"
	"github.com/pna/management-app-backend/internal/service"
	"github.com/pna/management-app-backend/internal/utils/error_utils"
	log "github.com/sirupsen/logrus"
)

type ProductService struct {
	productRepository         repository.ProductRepository
	inventoryRepository       repository.InventoryRepository
	categoryRepository        repository.ProductCategoryRepository
	unitRepository            repository.UnitOfMeasureRepository
	bomRepository             repository.ProductBomRepository
	unitOfWork                repository.UnitOfWork
	productImageRepository    repository.ProductImageRepository
	customerProductRepository repository.CustomerProductRepository
	s3Service                 bean.S3Service
}

func NewProductService(
	productRepository repository.ProductRepository,
	inventoryRepository repository.InventoryRepository,
	categoryRepository repository.ProductCategoryRepository,
	unitRepository repository.UnitOfMeasureRepository,
	bomRepository repository.ProductBomRepository,
	unitOfWork repository.UnitOfWork,
	productImageRepository repository.ProductImageRepository,
	customerProductRepository repository.CustomerProductRepository,
	s3Service bean.S3Service,
) service.ProductService {
	return &ProductService{
		productRepository:         productRepository,
		inventoryRepository:       inventoryRepository,
		categoryRepository:        categoryRepository,
		unitRepository:            unitRepository,
		bomRepository:             bomRepository,
		unitOfWork:                unitOfWork,
		productImageRepository:    productImageRepository,
		customerProductRepository: customerProductRepository,
		s3Service:                 s3Service,
	}
}

// Helper function to build complete ProductResponse with all related information
func (s *ProductService) buildProductResponse(ctx *gin.Context, product *entity.Product) (*model.ProductResponse, string) {
	return s.buildProductResponseWithOptions(ctx, product, false, false, false)
}

func (s *ProductService) buildProductResponseWithOptions(ctx *gin.Context, product *entity.Product, noBom bool, withPDF bool, lowStock bool) (*model.ProductResponse, string) {
	response := &model.ProductResponse{
		ID:            product.ID,
		Code:          product.Code,
		Name:          product.Name,
		Cost:          product.Cost,
		CategoryID:    product.CategoryID,
		UnitID:        product.UnitID,
		Description:   product.Description,
		OperationType: product.OperationType,
		MinQuantity:   product.MinQuantity,
		HasBom:        product.HasBom,
		CustomerPrice: product.CustomerPrice,
	}

	// Get inventory info
	inventory, err := s.inventoryRepository.GetOneByProductIDQuery(ctx, product.ID, nil)
	if err == nil && inventory != nil {
		response.Inventory = &model.InventoryInfo{
			Quantity: inventory.Quantity,
			Version:  inventory.Version,
		}

		// LowStock filtering is now handled in the repository layer
	}

	// Get category info
	if product.CategoryID != nil {
		category, err := s.categoryRepository.GetOneByIDQuery(ctx, *product.CategoryID, nil)
		if err == nil && category != nil {
			response.Category = &model.ProductCategoryResponse{
				ID:          category.ID,
				Name:        category.Name,
				Code:        category.Code,
				Description: category.Description,
			}
		}
	}

	// Get unit info
	if product.UnitID != nil {
		unit, err := s.unitRepository.GetOneByIDQuery(ctx, *product.UnitID, nil)
		if err == nil && unit != nil {
			response.Unit = &model.UnitOfMeasureResponse{
				ID:          unit.ID,
				Name:        unit.Name,
				Code:        unit.Code,
				Description: unit.Description,
			}
		}
	}

	// Get product images
	images, err := s.productImageRepository.GetByProductIDQuery(ctx, product.ID, nil)
	if err == nil && len(images) > 0 {
		imageResponses := make([]model.ProductImageResponse, 0)
		for _, image := range images {
			// Generate signed URL for response
			signedURL, err := s.s3Service.GenerateSignedDownloadURL(ctx, image.ImageKey, 5*time.Minute)
			if err != nil {
				log.Error("ProductService.buildProductResponse Error generating signed URL: " + err.Error())
				signedURL = "" // Continue without signed URL
			}

			if !withPDF {
				// need to check the extension of the image
				if strings.HasSuffix(image.ImageKey, ".pdf") {
					continue
				}
			}

			imageResponses = append(imageResponses, model.ProductImageResponse{
				ID:        image.ID,
				ProductID: image.ProductID,
				ImageURL:  signedURL,
				ImageKey:  image.ImageKey,
			})
		}
		response.Images = imageResponses
	}

	return response, ""
}

func (s *ProductService) Create(ctx *gin.Context, request model.CreateProductRequest) (*model.ProductResponse, string) {
	// Begin transaction
	tx, err := s.unitOfWork.Begin(ctx)
	if err != nil {
		log.Error("ProductService.Create Error when begin transaction: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	// Defer rollback in case of error
	defer func() {
		if rollbackErr := s.unitOfWork.Rollback(tx); rollbackErr != nil {
			log.Error("ProductService.Create Error when rollback transaction: " + rollbackErr.Error())
		}
	}()

	// Create product entity
	product := &entity.Product{
		Name:          request.Name,
		Cost:          request.Cost,
		CategoryID:    request.CategoryID,
		UnitID:        request.UnitID,
		Description:   request.Description,
		OperationType: request.OperationType,
		MinQuantity:   request.MinQuantity,
	}

	// Save product to database
	err = s.productRepository.CreateCommand(ctx, product, tx)
	if err != nil {
		log.Error("ProductService.Create Error when create product: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	// Create inventory for the product
	inventory := &entity.Inventory{
		ProductID: product.ID,
		Quantity:  0, // Start with 0 quantity
		Version:   uuid.New().String(),
	}

	err = s.inventoryRepository.CreateCommand(ctx, inventory, tx)
	if err != nil {
		log.Error("ProductService.Create Error when create inventory: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	// Commit transaction
	err = s.unitOfWork.Commit(tx)
	if err != nil {
		log.Error("ProductService.Create Error when commit transaction: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	// Return complete response with all related info
	response, errCode := s.buildProductResponse(ctx, product)
	if errCode != "" {
		return nil, errCode
	}
	return response, ""
}

func (s *ProductService) Update(ctx *gin.Context, request model.UpdateProductRequest) (*model.ProductResponse, string) {
	// Check if product exists
	existingProduct, err := s.productRepository.GetOneByIDQuery(ctx, request.ID, nil)
	if err != nil {
		log.Error("ProductService.Update Error when get product: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	if existingProduct == nil {
		return nil, error_utils.ErrorCode.NOT_FOUND
	}

	// Update product entity
	product := &entity.Product{
		ID:            request.ID,
		Name:          request.Name,
		Cost:          request.Cost,
		CategoryID:    request.CategoryID,
		UnitID:        request.UnitID,
		Description:   request.Description,
		OperationType: request.OperationType,
		MinQuantity:   request.MinQuantity,
	}

	// Save to database
	err = s.productRepository.UpdateCommand(ctx, product, nil)
	if err != nil {
		log.Error("ProductService.Update Error when update product: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	// Return complete response with all related info
	response, errCode := s.buildProductResponse(ctx, product)
	if errCode != "" {
		return nil, errCode
	}
	return response, ""
}

func (s *ProductService) GetAll(ctx *gin.Context, categoryFilter string, operationTypeFilter string, noBom bool, withPDF bool, lowStock bool) (*model.GetAllProductsResponse, string) {
	// Get all products with category filter
	products, err := s.productRepository.GetAllQuery(ctx, categoryFilter, operationTypeFilter, nil)
	if err != nil {
		log.Error("ProductService.GetAll Error when get products: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	// Convert to response models with complete info
	productResponses := make([]model.ProductResponse, 0, len(products))
	for _, product := range products {
		response, errCode := s.buildProductResponseWithOptions(ctx, &product, noBom, withPDF, lowStock)
		if errCode != "" {
			log.Error("ProductService.GetAll Error when build product response for product " + string(rune(product.ID)) + ": " + errCode)
			continue
		}

		// If response is nil, it means the product was filtered out (lowStock filter)
		if response != nil {
			productResponses = append(productResponses, *response)
		}
	}

	return &model.GetAllProductsResponse{
		Products: productResponses,
	}, ""
}

func (s *ProductService) GetAllWithPagination(ctx *gin.Context, categoryFilter string, operationTypeFilter string, searchTerm string, lowStock bool, page int, limit int, noBom bool, withPDF bool, customerId int) (*model.GetAllProductsResponse, string) {
	// Get products with pagination from repository
	products, totalCount, err := s.productRepository.GetAllWithPaginationQuery(ctx, categoryFilter, operationTypeFilter, searchTerm, lowStock, customerId, page, limit, nil)
	if err != nil {
		log.Error("ProductService.GetAllWithPagination Error when get products: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	// Convert to response models with complete info
	productResponses := make([]model.ProductResponse, 0, len(products))
	for _, product := range products {
		response, errCode := s.buildProductResponseWithOptions(ctx, &product, noBom, withPDF, false) // lowStock filtering is now done in repository
		if errCode != "" {
			log.Error("ProductService.GetAllWithPagination Error when build product response for product " + string(rune(product.ID)) + ": " + errCode)
			continue
		}

		if response != nil {
			productResponses = append(productResponses, *response)
		}
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))

	return &model.GetAllProductsResponse{
		Products: productResponses,
		Pagination: model.PaginationInfo{
			Page:       page,
			Limit:      limit,
			TotalPages: totalPages,
			TotalItems: totalCount,
		},
	}, ""
}

func (s *ProductService) GetOne(ctx *gin.Context, productCode string) (*model.GetOneProductResponse, string) {
	// Get product by ID
	product, err := s.productRepository.GetOneByCodeQuery(ctx, productCode, nil)
	if err != nil {
		log.Error("ProductService.GetOne Error when get product: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	if product == nil {
		return nil, error_utils.ErrorCode.NOT_FOUND
	}

	// Return complete response with all related info
	response, errCode := s.buildProductResponseWithOptions(ctx, product, false, true, false)
	if errCode != "" {
		return nil, errCode
	}

	return &model.GetOneProductResponse{
		Product: *response,
	}, ""
}

func (s *ProductService) GetOneByID(ctx *gin.Context, productID int) (*model.GetOneProductResponse, string) {
	// Get product by ID
	product, err := s.productRepository.GetOneByIDQuery(ctx, productID, nil)
	if err != nil {
		log.Error("ProductService.GetOneByID Error when get product: " + err.Error())
		return nil, error_utils.ErrorCode.DB_DOWN
	}

	if product == nil {
		return nil, error_utils.ErrorCode.NOT_FOUND
	}

	// Return complete response with all related info
	response, errCode := s.buildProductResponseWithOptions(ctx, product, false, true, false)
	if errCode != "" {
		return nil, errCode
	}

	return &model.GetOneProductResponse{
		Product: *response,
	}, ""
}

func (s *ProductService) Delete(ctx *gin.Context, id int) string {
	tx, err := s.unitOfWork.Begin(ctx)
	if err != nil {
		log.Error("ProductService.Delete Error when begin transaction: " + err.Error())
		return error_utils.ErrorCode.DB_DOWN
	}

	defer func() {
		if rollbackErr := s.unitOfWork.Rollback(tx); rollbackErr != nil {
			log.Error("ProductService.Delete Error when rollback transaction: " + rollbackErr.Error())
		}
	}()

	// Soft delete product
	err = s.productRepository.SoftDeleteCommand(ctx, id, tx)
	if err != nil {
		log.Error("ProductService.Delete Error when delete product: " + err.Error())
		return error_utils.ErrorCode.DB_DOWN
	}

	// Hard delete product BOMs
	err = s.bomRepository.DeleteByParentOrComponentProductIDCommand(ctx, id, id, tx)
	if err != nil {
		log.Error("ProductService.Delete Error when delete product BOMs: " + err.Error())
		return error_utils.ErrorCode.DB_DOWN
	}

	// Hard delete customer products
	err = s.customerProductRepository.DeleteByProductIDCommand(ctx, id, tx)
	if err != nil {
		log.Error("ProductService.Delete Error when delete customer products: " + err.Error())
		return error_utils.ErrorCode.DB_DOWN
	}

	tx.Commit()

	return ""
}
