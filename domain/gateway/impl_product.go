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
	logger.Info(ctx, "Called impl repository save product repo", "product>>", product.Id, product.Name, product.TypeProductID, product.Description, product.Price, product.Unit, product.Stock)

	query := `INSERT INTO products (sku, name, type_product_id, description, price, unit, stock) VALUES (? , ? , ? , ? , ? , ? , ?)`

	result, err := g.db.ExecContext(ctx, query,
		product.SKU,
		product.Name,
		product.TypeProductID,
		product.Description,
		product.Price,
		product.Unit,
		product.Stock)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	product.Id = id

	_ = g.cache.DeleteByPattern(ctx, patternProductAll)
	return nil
}

func (g *Gateway) GetProductByID(ctx context.Context, id int64) (*entity.Product, error) {
	logger.Info(ctx, "Called impl repository update this id>>", id)
	key := productDetailKey(id)

	var product entity.Product
	err := g.cache.Get(ctx, key, &product)
	if err == nil {
		return &product, nil
	}
	if !rediscache.IsNotFound(err) {

		_ = err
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

	err = g.db.QueryRowContext(ctx, query, id).Scan(
		&p.Id, &p.SKU, &p.Name, &p.TypeProductID, &typeName,
		&p.Description, &p.Price, &p.Unit, &p.Stock, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domerror.ErrProductNotFound
		}
		return nil, err
	}

	if typeName.Valid {
		p.TypeProductName = typeName.String
	}

	_ = g.cache.Set(ctx, key, product, g.ttl.ProductDetail)
	return &p, nil
}

func (g *Gateway) GetAllProducts(ctx context.Context, name string, typeID string, limit int, offset int, sortBy string, sortOrder string) ([]entity.Product, error) {
	logger.Info(ctx, "Called impl repository get all product repo")

	key := productListKey(name, typeID, limit, offset, sortBy, sortOrder)

	var products []entity.Product
	if err := g.cache.Get(ctx, key, &products); err == nil {
		return products, nil
	}

	query := `
            SELECT 
                  p.id, p.sku, p.name, p.type_product_id, pt.name AS type_name, 
                  p.description, p.unit, p.stock, p.price, p.created_at, p.updated_at 
            FROM products p
            LEFT JOIN type_products pt ON p.type_product_id = pt.id
            WHERE 1=1
      `
	var args []interface{}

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
		return nil, err
	}
	defer rows.Close()

	// var products []entity.Product
	for rows.Next() {
		var p entity.Product

		var typeName sql.NullString

		if err := rows.Scan(
			&p.Id, &p.SKU, &p.Name, &p.TypeProductID, &typeName,
			&p.Description, &p.Unit, &p.Stock, &p.Price, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}

		if typeName.Valid {
			p.TypeProductName = typeName.String
		}

		products = append(products, p)
	}

	if err = rows.Err(); err != nil {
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
	}

	query := `SELECT COUNT(id) FROM products WHERE 1=1`
	var args []interface{}

	if name != "" {
		query += ` AND name LIKE ?`
		args = append(args, "%"+name+"%")
	}

	if typeID != "" {
		query += ` AND type_product_id = ?`
		args = append(args, typeID)
	}

	// var total int64
	err := g.db.QueryRowContext(ctx, query, args...).Scan(&total)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}

	_ = g.cache.Set(ctx, key, total, g.ttl.ProductList)
	return total, nil
}

func (g *Gateway) UpdateProduct(ctx context.Context, product *entity.Product) error {
	logger.Info(ctx, "Called impl repository update this id>>", product.Id)

	query := `UPDATE products SET sku = ?, name = ?, type_product_id = ?, description = ?, price = ?, unit = ?, stock = ? WHERE id = ?`

	result, err := g.db.ExecContext(ctx, query, product.SKU, product.Name, product.TypeProductID, product.Description, product.Price, product.Unit, product.Stock, product.Id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domerror.ErrProductNotFound
	}

	_ = g.cache.DeleteByPattern(ctx, patternProductAll)
	return nil
}

func (g *Gateway) DeleteProduct(ctx context.Context, id int64) error {
	logger.Info(ctx, "Called impl repository delete this id>>", id)
	query := `DELETE FROM products WHERE id = ?`

	result, err := g.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domerror.ErrProductNotFound
	}

	_ = g.cache.DeleteByPattern(ctx, patternProductAll)
	return nil
}
