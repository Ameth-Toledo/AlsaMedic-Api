package entities

// LegacyBackup es el respaldo (.json) que exportaba el sistema anterior.
type LegacyBackup struct {
	Meta      LegacyMeta          `json:"meta"`
	Projects  []LegacyProject     `json:"projects"`
	Clients   []LegacyClient      `json:"clients"`
	Suppliers []LegacySupplier    `json:"suppliers"`
	Products  []LegacyProduct     `json:"products"`
	Stock     []LegacyStockMove   `json:"stockMoves"`
	Sales     []LegacySale        `json:"sales"`
	Txns      []LegacyTransaction `json:"txns"`
	SupMoves  []LegacySupplierMov `json:"supMoves"`
	Quotes    []LegacyQuote       `json:"quotes"`
	Credits   []LegacyCredit      `json:"credits"`
	Orders    []any               `json:"pos"`
}

type LegacyMeta struct {
	Business    string   `json:"business"`
	Tagline     string   `json:"tagline"`
	Currency    string   `json:"currency"`
	Theme       string   `json:"theme"`
	IncomeCats  []string `json:"incomeCats"`
	ExpenseCats []string `json:"expenseCats"`
}

type LegacyClient struct {
	ID        string `json:"id"`
	Folio     string `json:"folio"`
	CreatedAt string `json:"createdAt"`
	Name      string `json:"name"`
	Contact   string `json:"contact"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	RFC       string `json:"rfc"`
	Address   string `json:"addr"`
	Notes     string `json:"notes"`
}

type LegacySupplier struct {
	ID        string `json:"id"`
	Folio     string `json:"folio"`
	CreatedAt string `json:"createdAt"`
	Name      string `json:"name"`
	Contact   string `json:"contact"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	RFC       string `json:"rfc"`
	Notes     string `json:"notes"`
}

type LegacyProject struct {
	ID        string  `json:"id"`
	Folio     string  `json:"folio"`
	CreatedAt string  `json:"createdAt"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	Status    string  `json:"status"`
	ClientID  string  `json:"clientId"`
	Goal      float64 `json:"goal"`
	StartDate string  `json:"startDate"`
	EndDate   string  `json:"endDate"`
	Desc      string  `json:"desc"`
}

type LegacyProduct struct {
	ID        string  `json:"id"`
	Folio     string  `json:"folio"`
	CreatedAt string  `json:"createdAt"`
	Name      string  `json:"name"`
	SKU       string  `json:"sku"`
	Unit      string  `json:"unit"`
	Stock     float64 `json:"stock"`
	Min       float64 `json:"min"`
	Cost      float64 `json:"cost"`
	Price     float64 `json:"price"`
	ProjectID string  `json:"projectId"`
}

type LegacyStockMove struct {
	ID        string  `json:"id"`
	ProductID string  `json:"productId"`
	Type      string  `json:"type"`
	Qty       float64 `json:"qty"`
	Date      string  `json:"date"`
	Note      string  `json:"note"`
	// Ref: venta (su id), compra (`sup:` + id), `adjust` o `init`.
	Ref string `json:"ref"`
}

type LegacySaleItem struct {
	Desc      string  `json:"desc"`
	Kind      string  `json:"kind"`
	ProductID string  `json:"productId"`
	Qty       float64 `json:"qty"`
	Price     float64 `json:"price"`
}

type LegacySaleMovement struct {
	ID     string  `json:"id"`
	Type   string  `json:"type"`
	Amount float64 `json:"amount"`
	Date   string  `json:"date"`
	Method string  `json:"method"`
	Ref    string  `json:"ref"`
	Note   string  `json:"note"`
}

type LegacySale struct {
	ID        string               `json:"id"`
	Folio     string               `json:"folio"`
	Quote     string               `json:"quote"`
	ClientID  string               `json:"clientId"`
	ProjectID string               `json:"projectId"`
	Date      string               `json:"date"`
	Items     []LegacySaleItem     `json:"items"`
	Movs      []LegacySaleMovement `json:"movs"`
	Notes     string               `json:"notes"`
}

type LegacyTransaction struct {
	ID         string  `json:"id"`
	Folio      string  `json:"folio"`
	Date       string  `json:"date"`
	Auto       bool    `json:"auto"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
	Category   string  `json:"category"`
	Desc       string  `json:"desc"`
	ProjectID  string  `json:"projectId"`
	SupplierID string  `json:"supplierId"`
	// Ref: `venta|abono`, `sup:`, `cred:` o `credpay:` + id.
	Ref string `json:"ref"`
}

type LegacySupplierItem struct {
	ProductID string  `json:"productId"`
	Desc      string  `json:"desc"`
	Qty       float64 `json:"qty"`
	Cost      float64 `json:"cost"`
}

// LegacySupplierMov es un movimiento de proveedor; en el respaldo solo hay compras.
type LegacySupplierMov struct {
	ID         string               `json:"id"`
	SupplierID string               `json:"supplierId"`
	Type       string               `json:"type"`
	Concept    string               `json:"concept"`
	Note       string               `json:"note"`
	Items      []LegacySupplierItem `json:"items"`
	Subtotal   float64              `json:"subtotal"`
	Shipping   float64              `json:"shipping"`
	IVA        float64              `json:"iva"`
	RetIVA     float64              `json:"retIva"`
	RetISR     float64              `json:"retIsr"`
	Amount     float64              `json:"amount"`
	Credit     bool                 `json:"credit"`
	Date       string               `json:"date"`
	ProjectID  string               `json:"projectId"`
}

type LegacyQuoteItem struct {
	Desc      string  `json:"desc"`
	ProductID string  `json:"productId"`
	Qty       float64 `json:"qty"`
	Price     float64 `json:"price"`
}

type LegacyQuote struct {
	ID         string            `json:"id"`
	Folio      string            `json:"folio"`
	CreatedAt  string            `json:"createdAt"`
	ClientID   string            `json:"clientId"`
	ClientName string            `json:"clientName"`
	Date       string            `json:"date"`
	Validez    int               `json:"validez"`
	IVARate    float64           `json:"ivaRate"`
	Notes      string            `json:"notes"`
	Status     string            `json:"status"`
	Items      []LegacyQuoteItem `json:"items"`
	SaleID     string            `json:"saleId"`
}

type LegacyCreditPayment struct {
	ID      string  `json:"id"`
	Date    string  `json:"date"`
	Amount  float64 `json:"amount"`
	Interes float64 `json:"interes"`
	Capital float64 `json:"capital"`
	Note    string  `json:"note"`
}

type LegacyCredit struct {
	ID         string                `json:"id"`
	Folio      string                `json:"folio"`
	CreatedAt  string                `json:"createdAt"`
	Creditor   string                `json:"acreedor"`
	Amount     float64               `json:"monto"`
	Mode       string                `json:"mode"`
	Rate       float64               `json:"tasa"`
	TotalToPay float64               `json:"totalPagar"`
	Term       int                   `json:"plazo"`
	StartDate  string                `json:"fechaInicio"`
	Note       string                `json:"note"`
	Payments   []LegacyCreditPayment `json:"pagos"`
}
