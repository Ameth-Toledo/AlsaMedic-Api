package usecases

import (
	"context"
	"errors"
	"testing"

	"AlsaMedic-Api/src/features/inventory/application/dtos/request"
	"AlsaMedic-Api/src/features/inventory/domain"
	"AlsaMedic-Api/src/features/inventory/domain/entities"
)

type fakeRepository struct {
	savedProduct  *entities.Product
	initial       *entities.Movement
	adjustment    *entities.Movement
	registered    *entities.Movement
	previousStock float64
	err           error
}

func (f *fakeRepository) SaveProduct(_ context.Context, product *entities.Product, initial *entities.Movement) error {
	f.savedProduct = product
	f.initial = initial
	product.ID = "prd-id"
	product.Number = 1
	return f.err
}

func (f *fakeRepository) UpdateProduct(_ context.Context, product *entities.Product, adjustment func(float64) *entities.Movement) error {
	f.savedProduct = product
	f.adjustment = adjustment(f.previousStock)
	return f.err
}

func (f *fakeRepository) DeleteProduct(context.Context, string) error { return f.err }

func (f *fakeRepository) FindProductByID(context.Context, string) (*entities.Product, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &entities.Product{ID: "prd-id", Name: "Jeringas", Stock: 7}, nil
}

func (f *fakeRepository) FindAllProducts(context.Context) ([]entities.Product, error) {
	return nil, f.err
}

func (f *fakeRepository) RegisterMovement(_ context.Context, movement *entities.Movement) error {
	f.registered = movement
	return f.err
}

func (f *fakeRepository) FindMovements(context.Context, *string) ([]entities.Movement, error) {
	return nil, f.err
}

func ptr[T any](value T) *T { return &value }

func validCreate() request.CreateProductRequest {
	return request.CreateProductRequest{
		Name:         "Jeringas",
		Stock:        ptr(10.0),
		MinimumStock: ptr(2.0),
		Cost:         ptr(5.555),
		Price:        ptr(12.0),
	}
}

func TestCreateProductNormalizesAndRegistersInitialStock(t *testing.T) {
	repo := &fakeRepository{}
	req := validCreate()
	req.Name = "  Jeringas  "
	req.SKU = ptr(" jer-01 ")
	req.MovementDate = ptr("2026-12-01")

	result, err := NewCreateProductUseCase(repo).Execute(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	product := repo.savedProduct
	if product.Name != "Jeringas" || product.Unit != "pza" {
		t.Errorf("name/unit = %q/%q", product.Name, product.Unit)
	}
	if product.SKU == nil || *product.SKU != "JER-01" {
		t.Errorf("sku = %v, want JER-01", product.SKU)
	}
	if product.Cost != 5.56 {
		t.Errorf("cost = %v, want 5.56", product.Cost)
	}
	if repo.initial == nil || repo.initial.Type != "Entrada" || repo.initial.Quantity != 10 {
		t.Fatalf("initial movement = %+v", repo.initial)
	}
	if repo.initial.Date.Format("2006-01-02") != "2026-12-01" || *repo.initial.Note != "Existencia inicial" {
		t.Errorf("initial movement = %+v", repo.initial)
	}
	if result.ID != "prd-id" {
		t.Errorf("response = %+v", result)
	}
}

func TestCreateProductWithoutStockHasNoInitialMovement(t *testing.T) {
	repo := &fakeRepository{}
	req := validCreate()
	req.Stock = ptr(0.0)

	if _, err := NewCreateProductUseCase(repo).Execute(context.Background(), req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.initial != nil {
		t.Error("no initial movement expected for zero stock")
	}
}

func TestCreateProductValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*request.CreateProductRequest)
		want   error
	}{
		{"nombre vacío", func(r *request.CreateProductRequest) { r.Name = " " }, ErrNameRequired},
		{"sin existencia", func(r *request.CreateProductRequest) { r.Stock = nil }, ErrInvalidStock},
		{"existencia negativa", func(r *request.CreateProductRequest) { r.Stock = ptr(-1.0) }, ErrInvalidStock},
		{"existencia decimal", func(r *request.CreateProductRequest) { r.Stock = ptr(1.5) }, ErrInvalidStock},
		{"mínimo inválido", func(r *request.CreateProductRequest) { r.MinimumStock = ptr(-2.0) }, ErrInvalidMinimum},
		{"costo negativo", func(r *request.CreateProductRequest) { r.Cost = ptr(-1.0) }, ErrInvalidCost},
		{"sin precio", func(r *request.CreateProductRequest) { r.Price = nil }, ErrInvalidPrice},
		{"fecha inválida", func(r *request.CreateProductRequest) { r.MovementDate = ptr("01/12/2026") }, ErrInvalidDate},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			req := validCreate()
			tc.mutate(&req)

			_, err := NewCreateProductUseCase(repo).Execute(context.Background(), req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.savedProduct != nil {
				t.Error("must not save an invalid product")
			}
		})
	}
}

func TestUpdateProductAdjustsStockByDifference(t *testing.T) {
	cases := []struct {
		name         string
		previous     float64
		stock        float64
		wantNil      bool
		wantType     string
		wantQuantity float64
	}{
		{"aumenta", 10, 15, false, "Entrada", 5},
		{"disminuye", 10, 4, false, "Salida", 6},
		{"sin cambio", 10, 10, true, "", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{previousStock: tc.previous}
			req := request.UpdateProductRequest(validCreate())
			req.Stock = ptr(tc.stock)

			if _, err := NewUpdateProductUseCase(repo).Execute(context.Background(), "abc", req); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if repo.savedProduct.ID != "abc" {
				t.Errorf("id = %q", repo.savedProduct.ID)
			}
			if tc.wantNil {
				if repo.adjustment != nil {
					t.Errorf("no adjustment expected, got %+v", repo.adjustment)
				}
				return
			}
			if repo.adjustment == nil || repo.adjustment.Type != tc.wantType || repo.adjustment.Quantity != tc.wantQuantity {
				t.Errorf("adjustment = %+v", repo.adjustment)
			}
			if *repo.adjustment.Note != "Ajuste de existencia" {
				t.Errorf("note = %q", *repo.adjustment.Note)
			}
		})
	}
}

func TestUpdateProductRequiresStock(t *testing.T) {
	req := request.UpdateProductRequest(validCreate())
	req.Stock = nil

	_, err := NewUpdateProductUseCase(&fakeRepository{}).Execute(context.Background(), "abc", req)
	if !errors.Is(err, ErrInvalidStock) {
		t.Errorf("err = %v, want ErrInvalidStock (una omisión no debe vaciar el inventario)", err)
	}
}

func TestRegisterMovement(t *testing.T) {
	repo := &fakeRepository{}
	uc := NewRegisterMovementUseCase(repo)

	result, err := uc.Execute(context.Background(), "prd-id", request.RegisterMovementRequest{
		Type: "Salida", Quantity: 3, Date: "2026-12-02", Note: ptr("  venta mostrador "),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.registered.ProductID != "prd-id" || repo.registered.Type != "Salida" || *repo.registered.Note != "venta mostrador" {
		t.Errorf("registered = %+v", repo.registered)
	}
	if result.Product.Stock != 7 || result.Movement.Date != "2026-12-02" {
		t.Errorf("response = %+v", result)
	}
}

func TestRegisterMovementValidation(t *testing.T) {
	cases := []struct {
		name string
		req  request.RegisterMovementRequest
		want error
	}{
		{"tipo inválido", request.RegisterMovementRequest{Type: "Otro", Quantity: 1, Date: "2026-12-02"}, ErrInvalidMovement},
		{"cantidad cero", request.RegisterMovementRequest{Type: "Entrada", Quantity: 0, Date: "2026-12-02"}, ErrInvalidQuantity},
		{"cantidad negativa", request.RegisterMovementRequest{Type: "Entrada", Quantity: -2, Date: "2026-12-02"}, ErrInvalidQuantity},
		{"cantidad decimal", request.RegisterMovementRequest{Type: "Entrada", Quantity: 1.5, Date: "2026-12-02"}, ErrQuantityNotInteger},
		{"sin fecha", request.RegisterMovementRequest{Type: "Entrada", Quantity: 1}, ErrInvalidDate},
		{"fecha inválida", request.RegisterMovementRequest{Type: "Entrada", Quantity: 1, Date: "2/12/2026"}, ErrInvalidDate},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			_, err := NewRegisterMovementUseCase(repo).Execute(context.Background(), "prd-id", tc.req)

			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if repo.registered != nil {
				t.Error("must not register an invalid movement")
			}
		})
	}
}

func TestRegisterMovementPropagatesStockError(t *testing.T) {
	repo := &fakeRepository{err: domain.ErrInsufficientStock}
	_, err := NewRegisterMovementUseCase(repo).Execute(context.Background(), "prd-id", request.RegisterMovementRequest{
		Type: "Salida", Quantity: 99, Date: "2026-12-02",
	})

	if !errors.Is(err, domain.ErrInsufficientStock) {
		t.Errorf("err = %v", err)
	}
}
