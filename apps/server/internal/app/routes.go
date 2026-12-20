package app

import (
	"net/http"

	"doppio/server/internal/database"
	"doppio/server/internal/middleware"
	"doppio/server/internal/module/account"
	"doppio/server/internal/module/analytics"
	"doppio/server/internal/module/catalog"
	"doppio/server/internal/module/merchant"
	"doppio/server/internal/module/ordering"
	"doppio/server/internal/security"

	"github.com/zeromicro/go-zero/rest"
)

type routeDeps struct {
	account         *account.Handler
	merchant        *merchant.Handler
	catalog         *catalog.Handler
	ordering        *ordering.Handler
	analytics       *analytics.Handler
	adminTokens     *security.TokenManager
	merchantTokens  *security.TokenManager
	customerTokens  *security.TokenManager
	merchantSession middleware.MerchantSessionChecker
	db              *database.DB
}

func registerRoutes(server *rest.Server, deps routeDeps) {
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/health",
		Handler: healthHandler(deps.db),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/uploads/:name",
		Handler: deps.catalog.ServeUpload,
	})

	registerCustomerRoutes(server, deps)
	registerMerchantRoutes(server, deps)
	registerAdminRoutes(server, deps)
}

// registerCustomerRoutes 注册顾客端接口组（/api/customer/v1）。
func registerCustomerRoutes(server *rest.Server, deps routeDeps) {
	const prefix = "/api/customer/v1"

	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodPost,
			Path:    "/auth/sms/send",
			Handler: deps.account.SendCode,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/login",
			Handler: deps.account.CustomerLogin,
		},
		{
			Method:  http.MethodGet,
			Path:    "/stores",
			Handler: deps.merchant.PublicList,
		},
		{
			Method:  http.MethodGet,
			Path:    "/stores/:id/menu",
			Handler: deps.catalog.PublicMenu,
		},
		{
			Method:  http.MethodGet,
			Path:    "/products/:id",
			Handler: deps.catalog.PublicProduct,
		},
		{
			Method:  http.MethodGet,
			Path:    "/stores/:id/slots",
			Handler: deps.ordering.Slots,
		},
	}, rest.WithPrefix(prefix))

	auth := middleware.CustomerAuth(deps.customerTokens)
	protected := rest.WithMiddlewares([]rest.Middleware{auth},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/auth/profile",
			Handler: deps.account.CustomerProfile,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/favorites",
			Handler: deps.account.ListFavorites,
		},
		rest.Route{
			Method:  http.MethodPut,
			Path:    "/favorites/:productId",
			Handler: deps.account.AddFavorite,
		},
		rest.Route{
			Method:  http.MethodDelete,
			Path:    "/favorites/:productId",
			Handler: deps.account.RemoveFavorite,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/addresses",
			Handler: deps.account.ListAddresses,
		},
		rest.Route{
			Method:  http.MethodPost,
			Path:    "/addresses",
			Handler: deps.account.CreateAddress,
		},
		rest.Route{
			Method:  http.MethodPut,
			Path:    "/addresses/:id",
			Handler: deps.account.UpdateAddress,
		},
		rest.Route{
			Method:  http.MethodDelete,
			Path:    "/addresses/:id",
			Handler: deps.account.DeleteAddress,
		},
		rest.Route{
			Method:  http.MethodPut,
			Path:    "/addresses/:id/default",
			Handler: deps.account.SetDefaultAddress,
		},
		rest.Route{
			Method:  http.MethodPost,
			Path:    "/orders",
			Handler: deps.ordering.CreateOrder,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/orders",
			Handler: deps.ordering.ListCustomerOrders,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/orders/:id",
			Handler: deps.ordering.GetOrder,
		},
		rest.Route{
			Method:  http.MethodPost,
			Path:    "/orders/:id/cancel",
			Handler: deps.ordering.CancelOrder,
		},
	)
	server.AddRoutes(protected, rest.WithPrefix(prefix))
}

// registerMerchantRoutes 注册商家工作台接口组（/api/merchant/v1）。
func registerMerchantRoutes(server *rest.Server, deps routeDeps) {
	const prefix = "/api/merchant/v1"

	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodPost,
			Path:    "/auth/login",
			Handler: deps.account.MerchantLogin,
		},
	}, rest.WithPrefix(prefix))

	auth := middleware.MerchantAuth(deps.merchantTokens)
	session := middleware.MerchantSession(deps.merchantSession)

	protected := rest.WithMiddlewares([]rest.Middleware{auth, session},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/auth/profile",
			Handler: deps.account.Profile,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/overview",
			Handler: deps.analytics.MerchantOverview,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/store",
			Handler: deps.merchant.GetStore,
		},
		rest.Route{
			Method:  http.MethodPut,
			Path:    "/store",
			Handler: deps.merchant.UpdateStore,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/categories",
			Handler: deps.catalog.ListCategories,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/products",
			Handler: deps.catalog.ListProducts,
		},
		rest.Route{
			Method:  http.MethodPost,
			Path:    "/products",
			Handler: deps.catalog.CreateProduct,
		},
		rest.Route{
			Method:  http.MethodPut,
			Path:    "/products/:id",
			Handler: deps.catalog.UpdateProduct,
		},
		rest.Route{
			Method:  http.MethodPatch,
			Path:    "/products/:id/status",
			Handler: deps.catalog.UpdateProductStatus,
		},
		rest.Route{
			Method:  http.MethodPost,
			Path:    "/files",
			Handler: deps.catalog.UploadFile,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/orders",
			Handler: deps.ordering.ListMerchantOrders,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/orders/:id",
			Handler: deps.ordering.GetMerchantOrder,
		},
		rest.Route{
			Method:  http.MethodPost,
			Path:    "/orders/:id/actions",
			Handler: deps.ordering.ChangeOrderStatus,
		},
	)
	server.AddRoutes(protected, rest.WithPrefix(prefix))
}

// registerAdminRoutes 注册平台管理中心接口组（/api/admin/v1）。
func registerAdminRoutes(server *rest.Server, deps routeDeps) {
	const prefix = "/api/admin/v1"

	auth := middleware.AdminAuth(deps.adminTokens)
	platformAdminOnly := middleware.RequireRole(security.RolePlatformAdmin)

	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodPost,
			Path:    "/auth/login",
			Handler: deps.account.Login,
		},
	}, rest.WithPrefix(prefix))

	protected := rest.WithMiddlewares([]rest.Middleware{auth, platformAdminOnly},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/auth/profile",
			Handler: deps.account.Profile,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/overview",
			Handler: deps.analytics.PlatformOverview,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/merchants",
			Handler: deps.merchant.List,
		},
		rest.Route{
			Method:  http.MethodPost,
			Path:    "/merchants",
			Handler: deps.merchant.Create,
		},
		rest.Route{
			Method:  http.MethodPost,
			Path:    "/merchants/:id/actions",
			Handler: deps.merchant.UpdateStatus,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/orders",
			Handler: deps.ordering.ListAdminOrders,
		},
		rest.Route{
			Method:  http.MethodGet,
			Path:    "/orders/:id",
			Handler: deps.ordering.GetAdminOrder,
		},
	)
	server.AddRoutes(protected, rest.WithPrefix(prefix))
}
