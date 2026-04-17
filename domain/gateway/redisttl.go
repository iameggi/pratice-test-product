package gateway

import "fmt"

const (
	keyProductDetail  = "product:%d"
	keyProductList    = "product:list:%s:%s:%d:%d:%s:%s"
	keyProductCount   = "product:count:%s:%s"
	patternProductAll = "product:*"

	keyTypeProductDetail  = "type_product:%d"
	keyTypeProductList    = "type_product:list:%s:%d:%d"
	keyTypeProductCount   = "type_product:count:%s"
	patternTypeProductAll = "type_product:*"
)

func productDetailKey(id int64) string {
	return fmt.Sprintf(keyProductDetail, id)
}

func productListKey(name, typeID string, limit, offset int, sortBy, sortOrder string) string {
	return fmt.Sprintf(keyProductList, name, typeID, limit, offset, sortBy, sortOrder)
}

func productCountKey(name, typeID string) string {
	return fmt.Sprintf(keyProductCount, name, typeID)
}

// Type Product Cache Keys

func typeProductDetailKey(id int64) string {
	return fmt.Sprintf(keyTypeProductDetail, id)
}

func typeProductListKey(name string, limit, offset int) string {
	return fmt.Sprintf(keyTypeProductList, name, limit, offset)
}

func typeProductCountKey(name string) string {
	return fmt.Sprintf(keyTypeProductCount, name)
}
