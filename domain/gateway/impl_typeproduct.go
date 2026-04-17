package gateway

import (
	"context"
	"database/sql"
	"pratice-test/domain/domerror"
	"pratice-test/domain/entity"
	"pratice-test/pkg/logger"
)

func (g *Gateway) SaveTypeProduct(ctx context.Context, typeproduct *entity.TypeProduct) error {
	logger.Info(ctx, "Called impl repository save type product repo", "typeproduct>>", typeproduct.Id, typeproduct.Name, typeproduct.Description)

	query := `INSERT INTO type_products (name, description) VALUES (?, ?)`

	result, err := g.db.ExecContext(ctx, query, typeproduct.Name, typeproduct.Description)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	typeproduct.Id = id

	_ = g.cache.DeleteByPattern(ctx, patternTypeProductAll)
	return nil
}

func (g *Gateway) GetAllTypeProducts(ctx context.Context, name string, limit int, offset int) ([]entity.TypeProduct, error) {
	logger.Info(ctx, "Called impl repo for get all type product")

	key := typeProductListKey(name, limit, offset)

	var productType []entity.TypeProduct
	if err := g.cache.Get(ctx, key, &productType); err == nil {
		return productType, nil
	}

	query := `SELECT id, name, description FROM type_products WHERE 1=1`
	var args []interface{}

	if name != "" {
		query += ` AND name LIKE ?`
		args = append(args, "%"+name+"%")
	}

	query += ` ORDER BY id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := g.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var typeProducts []entity.TypeProduct
	for rows.Next() {
		var tp entity.TypeProduct
		if err := rows.Scan(&tp.Id, &tp.Name, &tp.Description); err != nil {
			return nil, err
		}
		typeProducts = append(typeProducts, tp)
	}

	if err = rows.Err(); err != nil {
		return nil, domerror.ErrTypeProdukNotFound
	}

	_ = g.cache.Set(ctx, key, typeProducts, g.ttl.TypeProductList)
	return typeProducts, nil
}

func (g *Gateway) GetTypeProductByID(ctx context.Context, id int64) (*entity.TypeProduct, error) {
	logger.Info(ctx, "Called impl repository get type product by id repo", "id>>", id)

	key := typeProductDetailKey(id)

	var tp entity.TypeProduct
	if err := g.cache.Get(ctx, key, &tp); err == nil {
		return &tp, nil
	}

	query := `
            SELECT id, name, description, created_at, updated_at 
            FROM type_products 
            WHERE id = ?
      `

	// var tp entity.TypeProduct

	err := g.db.QueryRowContext(ctx, query, id).Scan(
		&tp.Id, &tp.Name, &tp.Description, &tp.CreatedAt, &tp.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domerror.ErrTypeProdukNotFound
		}
		return nil, err
	}

	_ = g.cache.Set(ctx, key, tp, g.ttl.TypeProductDetail)
	return &tp, nil
}

func (g *Gateway) UpdateTypeProduct(ctx context.Context, typeproduct *entity.TypeProduct) error {
	logger.Info(ctx, "Called impl repository update type product repo", "typeproduct>>", typeproduct.Id, typeproduct.Name, typeproduct.Description)

	query := `UPDATE type_products SET name = ?, description = ? WHERE id = ?`

	result, err := g.db.ExecContext(ctx, query, typeproduct.Name, typeproduct.Description, typeproduct.Id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domerror.ErrTypeProdukNotFound
	}

	_ = g.cache.DeleteByPattern(ctx, patternTypeProductAll)
	return nil
}

func (g *Gateway) DeleteTypeProduct(ctx context.Context, id int64) error {
	logger.Info(ctx, "Called impl repository delete type product repo", "id>>", id)

	query := `DELETE FROM type_products WHERE id = ?`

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

	_ = g.cache.DeleteByPattern(ctx, patternTypeProductAll)
	return nil
}

func (g *Gateway) CountTypeProducts(ctx context.Context, name string) (int64, error) {
	key := typeProductCountKey(name)

	var total int64
	if err := g.cache.Get(ctx, key, &total); err == nil {
		return total, nil
	}

	query := `SELECT COUNT(id) FROM type_products WHERE 1=1`
	var args []interface{}

	if name != "" {
		query += ` AND name LIKE ?`
		args = append(args, "%"+name+"%")
	}

	// var total int64
	err := g.db.QueryRowContext(ctx, query, args...).Scan(&total)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}

	_ = g.cache.Set(ctx, key, total, g.ttl.TypeProductList)
	return total, nil
}
