package gateway

import (
	"context"
	"database/sql"
	"fmt"
	"pratice-test/domain/domerror"
	"pratice-test/domain/entity"
	"pratice-test/pkg/logger"
	"pratice-test/pkg/rediscache"
	"strings"
)

func (g *Gateway) SaveProduct(ctx context.Context, product *entity.Product) error {
	logger.Info(ctx, "save product", "name", product.Name, "sku", product.SKU, "type_product_id", product.TypeProductID)

	query := `INSERT INTO products (sku, name, type_product_id, description, price, unit, stock) VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := g.db.ExecContext(ctx, query,
		product.SKU, product.Name, product.TypeProductID,
		product.Description, product.Price, product.Unit, product.Stock,
	)
	if err != nil {
		logger.Error(ctx, "save product db error", err)
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		logger.Error(ctx, "save product get last insert id failed", err)
		return err
	}
	product.Id = id

	_ = g.cache.DeleteByPattern(ctx, patternProductAll)

	// Fetch full product (with TypeProductName via JOIN) before syncing to search.
	full, err := g.GetProductByID(ctx, product.Id)
	if err != nil {
		logger.Error(ctx, "fetch product after insert failed, search sync skipped", err, "product_id", product.Id)
		return nil
	}

	g.syncToSearch(ctx, full, false)
	return nil
}

func (g *Gateway) GetProductByID(ctx context.Context, id int64) (*entity.Product, error) {
	logger.Info(ctx, "get product by id", "product_id", id)

	key := productDetailKey(id)

	var product entity.Product
	if err := g.cache.Get(ctx, key, &product); err == nil {
		return &product, nil
	} else if !rediscache.IsNotFound(err) {
		logger.Error(ctx, "Redis get product failed, fallback to DB", err, "product_id", id)
	}

	query := `
		SELECT
			p.id, p.sku, p.name, p.type_product_id, pt.name AS type_name,
			p.description, p.price, p.unit, p.stock, p.created_at, p.updated_at
		FROM products p
		LEFT JOIN type_products pt ON p.type_product_id = pt.id
		WHERE p.id = ?
	`

	var p entity.Product
	var typeName sql.NullString

	err := g.db.QueryRowContext(ctx, query, id).Scan(
		&p.Id, &p.SKU, &p.Name, &p.TypeProductID, &typeName,
		&p.Description, &p.Price, &p.Unit, &p.Stock, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domerror.ErrProductNotFound
		}
		logger.Error(ctx, "get product by id db error", err, "product_id", id)
		return nil, err
	}

	if typeName.Valid {
		p.TypeProductName = typeName.String
	}

	_ = g.cache.Set(ctx, key, p, g.ttl.ProductDetail)
	return &p, nil
}

func (g *Gateway) GetAllProducts(ctx context.Context, name string, typeID string, limit int, offset int, sortBy string, sortOrder string) ([]entity.Product, error) {
	logger.Info(ctx, "get all products", "name", name, "type_id", typeID, "limit", limit, "offset", offset)

	key := productListKey(name, typeID, limit, offset, sortBy, sortOrder)

	var products []entity.Product
	if err := g.cache.Get(ctx, key, &products); err == nil {
		return products, nil
	} else if !rediscache.IsNotFound(err) {
		logger.Error(ctx, "Redis get product list failed, fallback to DB", err)
	}

	query := `
		SELECT
			p.id, p.sku, p.name, p.type_product_id, pt.name AS type_name,
			p.description, p.unit, p.stock, p.price, p.created_at, p.updated_at
		FROM products p
		LEFT JOIN type_products pt ON p.type_product_id = pt.id
		WHERE 1=1
	`
	var args []any

	if name != "" {
		query += ` AND p.name LIKE ?`
		args = append(args, "%"+name+"%")
	}
	if typeID != "" {
		query += ` AND p.type_product_id = ?`
		args = append(args, typeID)
	}

	validSortColumns := map[string]string{
		"name":  "p.name",
		"price": "p.price",
		"date":  "p.created_at",
	}
	orderColumn := "p.id"
	if col, exists := validSortColumns[strings.ToLower(sortBy)]; exists {
		orderColumn = col
	}
	orderDirection := "DESC"
	if strings.ToUpper(sortOrder) == "ASC" {
		orderDirection = "ASC"
	}

	query += fmt.Sprintf(` ORDER BY %s %s LIMIT ? OFFSET ?`, orderColumn, orderDirection)
	args = append(args, limit, offset)

	rows, err := g.db.QueryContext(ctx, query, args...)
	if err != nil {
		logger.Error(ctx, "get all products db error", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p entity.Product
		var typeName sql.NullString
		if err := rows.Scan(
			&p.Id, &p.SKU, &p.Name, &p.TypeProductID, &typeName,
			&p.Description, &p.Unit, &p.Stock, &p.Price, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			logger.Error(ctx, "get all products scan error", err)
			return nil, err
		}
		if typeName.Valid {
			p.TypeProductName = typeName.String
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		logger.Error(ctx, "get all products rows error", err)
		return nil, err
	}

	_ = g.cache.Set(ctx, key, products, g.ttl.ProductList)
	return products, nil
}

func (g *Gateway) CountProducts(ctx context.Context, name string, typeID string) (int64, error) {
	key := productCountKey(name, typeID)

	var total int64
	if err := g.cache.Get(ctx, key, &total); err == nil {
		return total, nil
	} else if !rediscache.IsNotFound(err) {
		logger.Error(ctx, "Redis get product count failed, fallback to DB", err)
	}

	query := `SELECT COUNT(id) FROM products WHERE 1=1`
	var args []any

	if name != "" {
		query += ` AND name LIKE ?`
		args = append(args, "%"+name+"%")
	}
	if typeID != "" {
		query += ` AND type_product_id = ?`
		args = append(args, typeID)
	}

	if err := g.db.QueryRowContext(ctx, query, args...).Scan(&total); err != nil && err != sql.ErrNoRows {
		logger.Error(ctx, "count products db error", err)
		return 0, err
	}

	_ = g.cache.Set(ctx, key, total, g.ttl.ProductList)
	return total, nil
}

func (g *Gateway) UpdateProduct(ctx context.Context, product *entity.Product) error {
	logger.Info(ctx, "update product", "product_id", product.Id)

	query := `UPDATE products SET sku = ?, name = ?, type_product_id = ?, description = ?, price = ?, unit = ?, stock = ? WHERE id = ?`
	result, err := g.db.ExecContext(ctx, query,
		product.SKU, product.Name, product.TypeProductID,
		product.Description, product.Price, product.Unit, product.Stock,
		product.Id,
	)
	if err != nil {
		logger.Error(ctx, "update product db error", err, "product_id", product.Id)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logger.Error(ctx, "update product rows affected error", err, "product_id", product.Id)
		return err
	}
	if rowsAffected == 0 {
		return domerror.ErrProductNotFound
	}

	_ = g.cache.DeleteByPattern(ctx, patternProductAll)

	full, err := g.GetProductByID(ctx, product.Id)
	if err != nil {
		logger.Error(ctx, "fetch product after update failed, search sync skipped", err, "product_id", product.Id)
		return nil
	}

	g.syncToSearch(ctx, full, true)
	return nil
}

func (g *Gateway) DeleteProduct(ctx context.Context, id int64) error {
	logger.Info(ctx, "delete product", "product_id", id)

	query := `DELETE FROM products WHERE id = ?`
	result, err := g.db.ExecContext(ctx, query, id)
	if err != nil {
		logger.Error(ctx, "delete product db error", err, "product_id", id)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logger.Error(ctx, "delete product rows affected error", err, "product_id", id)
		return err
	}
	if rowsAffected == 0 {
		return domerror.ErrProductNotFound
	}

	_ = g.cache.DeleteByPattern(ctx, patternProductAll)
	g.syncDeleteFromSearch(ctx, id)
	return nil
}
