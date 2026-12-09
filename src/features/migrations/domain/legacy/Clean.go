package legacy

import (
	"fmt"
	"strings"

	"AlsaMedic-Api/src/features/migrations/domain/entities"
)

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func clean(value string, log *Log) string { return deref(Tidy(value, log)) }

func cleanNote(value string, log *Log) string { return deref(TidyMultiline(value, log)) }

// uniqueKeys recuerda los ids y folios ya vistos: la base exige que sean únicos.
type uniqueKeys struct {
	ids    map[string]bool
	folios map[string]bool
}

func newUniqueKeys() *uniqueKeys {
	return &uniqueKeys{ids: map[string]bool{}, folios: map[string]bool{}}
}

// accept dice si el registro se queda; si no, anota por qué se omitió.
func (u *uniqueKeys) accept(label, id, folio string, log *Log) bool {
	id = strings.TrimSpace(id)
	folio = strings.TrimSpace(folio)
	if !ValidKey(id) {
		log.Warn(fmt.Sprintf("%s: se omitió un registro con id vacío o inválido (%q).", label, id))
		log.Fixed("Registros con id inválido omitidos")

		return false
	}
	if u.ids[id] || (folio != "" && u.folios[folio]) {
		log.Warn(fmt.Sprintf("%s: el id o folio %s está repetido; se omitió el duplicado.", label, firstNonEmpty(folio, id)))
		log.Fixed("Registros con id o folio repetido omitidos")

		return false
	}
	u.ids[id] = true
	if folio != "" {
		u.folios[folio] = true
	}

	return true
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}

	return ""
}

// known deja la referencia solo si apunta a algo que existe.
func known(ref string, ids map[string]bool, owner, what string, log *Log) string {
	ref = strings.TrimSpace(ref)
	if ref == "" || ids[ref] {
		return ref
	}
	log.Warn(fmt.Sprintf("%s: %s ya no existe; quedó sin ese dato.", owner, what))
	log.Fixed("Referencias a registros que no existen quitadas")

	return ""
}

func validDate(value string) bool {
	_, ok := ParseDate(value)
	return ok
}

// Clean deja el respaldo listo para convertirse: textos sin espacios de más, vacíos como nulos,
// correos y RFC válidos, importes y fechas válidos, y solo referencias que existen. No toca el original.
func Clean(source *entities.LegacyBackup, log *Log) *entities.LegacyBackup {
	backup := &entities.LegacyBackup{Meta: cleanMeta(source.Meta, log), Orders: source.Orders}

	clients := newUniqueKeys()
	clientIDs := map[string]bool{}
	for _, item := range source.Clients {
		item.ID, item.Folio = strings.TrimSpace(item.ID), strings.TrimSpace(item.Folio)
		if !clients.accept("Clientes", item.ID, item.Folio, log) {
			continue
		}
		name := Text(item.Name, "Sin nombre", log)
		owner := name
		item.Name = name
		item.Contact = clean(item.Contact, log)
		item.Phone = clean(item.Phone, log)
		item.Email = deref(Email(item.Email, owner, log))
		item.RFC = deref(RFC(item.RFC, owner, log))
		item.Address = clean(item.Address, log)
		item.Notes = cleanNote(item.Notes, log)
		clientIDs[item.ID] = true
		backup.Clients = append(backup.Clients, item)
	}

	suppliers := newUniqueKeys()
	supplierIDs := map[string]bool{}
	for _, item := range source.Suppliers {
		item.ID, item.Folio = strings.TrimSpace(item.ID), strings.TrimSpace(item.Folio)
		if !suppliers.accept("Proveedores", item.ID, item.Folio, log) {
			continue
		}
		item.Name = Text(item.Name, "Sin nombre", log)
		item.Contact = clean(item.Contact, log)
		item.Phone = clean(item.Phone, log)
		item.Email = deref(Email(item.Email, item.Name, log))
		item.RFC = deref(RFC(item.RFC, item.Name, log))
		item.Notes = cleanNote(item.Notes, log)
		supplierIDs[item.ID] = true
		backup.Suppliers = append(backup.Suppliers, item)
	}

	projects := newUniqueKeys()
	projectIDs := map[string]bool{}
	projectNames := map[string]bool{}
	for _, item := range source.Projects {
		item.ID, item.Folio = strings.TrimSpace(item.ID), strings.TrimSpace(item.Folio)
		if !projects.accept("Proyectos", item.ID, item.Folio, log) {
			continue
		}
		item.Name = Text(item.Name, "Sin nombre", log)
		if projectNames[Fold(item.Name)] {
			log.Warn(fmt.Sprintf("Proyectos: el nombre «%s» está repetido; se omitió el duplicado.", item.Name))
			log.Fixed("Registros con id o folio repetido omitidos")

			continue
		}
		projectNames[Fold(item.Name)] = true
		item.ClientID = known(item.ClientID, clientIDs, "Proyecto "+item.Name, "su cliente", log)
		item.Type = strings.ToLower(clean(item.Type, log))
		item.Status = strings.ToLower(clean(item.Status, log))
		item.Desc = cleanNote(item.Desc, log)
		if !ValidMoney(item.Goal) {
			item.Goal = 0
		}
		for _, date := range []*string{&item.StartDate, &item.EndDate} {
			*date = clean(*date, log)
			if *date != "" && !validDate(*date) {
				log.Warn(fmt.Sprintf("Proyecto %s: la fecha «%s» no es válida y se omitió.", item.Name, *date))
				*date = ""
			}
		}
		projectIDs[item.ID] = true
		backup.Projects = append(backup.Projects, item)
	}

	products := newUniqueKeys()
	productIDs := map[string]bool{}
	skus := map[string]bool{}
	for _, item := range source.Products {
		item.ID, item.Folio = strings.TrimSpace(item.ID), strings.TrimSpace(item.Folio)
		if !products.accept("Productos", item.ID, item.Folio, log) {
			continue
		}
		item.Name = Text(item.Name, "Sin nombre", log)
		item.SKU = clean(item.SKU, log)
		if item.SKU != "" && skus[Fold(item.SKU)] {
			log.Warn(fmt.Sprintf("Producto %s: el SKU «%s» ya lo tiene otro producto; se quitó.", item.Name, item.SKU))
			log.Fixed("SKU repetidos quitados (la base exige que sean únicos)")
			item.SKU = ""
		}
		if item.SKU != "" {
			skus[Fold(item.SKU)] = true
		}
		item.Unit = Text(item.Unit, "pza", log)
		item.ProjectID = known(item.ProjectID, projectIDs, "Producto "+item.Name, "su proyecto", log)
		item.Stock, item.Min, item.Cost, item.Price = nonNegative(item.Stock, item.Name, log), nonNegative(item.Min, item.Name, log), nonNegative(item.Cost, item.Name, log), nonNegative(item.Price, item.Name, log)
		productIDs[item.ID] = true
		backup.Products = append(backup.Products, item)
	}

	cleanSales(source, backup, clientIDs, projectIDs, productIDs, log)
	cleanQuotes(source, backup, clientIDs, productIDs, log)
	cleanPurchases(source, backup, supplierIDs, projectIDs, productIDs, log)
	cleanCredits(source, backup, log)
	cleanStock(source, backup, productIDs, log)
	cleanTransactions(source, backup, projectIDs, log)

	return backup
}

func nonNegative(value float64, owner string, log *Log) float64 {
	if ValidMoney(value) {
		return value
	}
	log.Warn(owner + ": un importe negativo se dejó en 0.")
	log.Fixed("Importes negativos de catálogo puestos en 0")

	return 0
}

func cleanMeta(meta entities.LegacyMeta, log *Log) entities.LegacyMeta {
	meta.Business = clean(meta.Business, log)
	meta.Tagline = clean(meta.Tagline, log)
	meta.Currency = strings.ToUpper(clean(meta.Currency, log))
	if meta.Theme != "light" && meta.Theme != "dark" {
		meta.Theme = ""
	}
	meta.IncomeCats = cleanList(meta.IncomeCats, log)
	meta.ExpenseCats = cleanList(meta.ExpenseCats, log)

	return meta
}

func cleanList(values []string, log *Log) []string {
	var result []string
	seen := map[string]bool{}
	for _, value := range values {
		text := clean(value, log)
		if text != "" && !seen[Fold(text)] {
			seen[Fold(text)] = true
			result = append(result, text)
		}
	}

	return result
}
