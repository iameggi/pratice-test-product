package handler

import "pratice-test/middleware"

func (h *Router) RegisterRoutes() {
	h.Router.Use(middleware.TraceId())

	app := h.Router.Group("/api/v1")
	{
		app.POST("/authx/login", h.authLoginHandler(h.AuthLoginInport))
		app.POST("/authx/register", h.authRegistrationHandler(h.AuthRegistrationInport))

		app.POST("/products", h.createProductHandler(h.CreateProductInport))
		app.GET("/products", h.getAllProductsHandler(h.ReadAllProductInport))
		app.GET("/products/:id", h.getOneProductHandler(h.ReadOneProductInport))
		app.PUT("/products/:id", h.updateProductHandler(h.UpdateProductInport))
		app.DELETE("/products/:id", h.deleteProductHandler(h.DeleteProductInport))
		app.GET("/products/:id/recommendations", h.getProductRecommendationsHandler(h.ProductRecommendationInport))

		app.POST("/type-products", h.createTypeProductHandler(h.CreateTypeProductInport))
		app.GET("/type-products", h.getAllTypeProductsHandler(h.ReadAllTypeProductInport))
		app.GET("/type-products/:id", h.getOneTypeProductHandler(h.ReadOneTypeProductInport))
		app.PUT("/type-products/:id", h.updateTypeProductHandler(h.UpdateTypeProductInport))
		app.DELETE("/type-products/:id", h.deleteTypeProductHandler(h.DeleteTypeProductInport))
	}
}
