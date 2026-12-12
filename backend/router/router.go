package router

import (
	"fmt"
	"time"

	auth "github.com/N0tAScooby/MALIS/api/auth/v1/handler"
	burdenAccount "github.com/N0tAScooby/MALIS/api/burdenAccounts/v1/handler"
	mail "github.com/N0tAScooby/MALIS/api/mail/v1/handler"
	globals_roles "github.com/N0tAScooby/MALIS/globals"

	admin "github.com/N0tAScooby/MALIS/api/admin/v1/handler"
	auth_middleware "github.com/N0tAScooby/MALIS/api/auth/v1/middleware"
	handout "github.com/N0tAScooby/MALIS/api/handout/v1/handler"
	item "github.com/N0tAScooby/MALIS/api/item/v1/handler"
	purchase "github.com/N0tAScooby/MALIS/api/purchase/v1/handler"
	user "github.com/N0tAScooby/MALIS/api/user/v1/handler"
	_ "github.com/N0tAScooby/MALIS/docs" // docs package to be hosted by http-swagger
	"github.com/N0tAScooby/MALIS/utils/Logger"
	OIDC "github.com/N0tAScooby/MALIS/utils/OIDC"

	"github.com/N0tAScooby/MALIS/api/config"
	"github.com/N0tAScooby/MALIS/api/healthcheck"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
	httpSwagger "github.com/swaggo/http-swagger"

	// chi middleware
	chi_middleware "github.com/go-chi/chi/v5/middleware"
)

// EnableSwagger serves the API docs without login. Only meant for debugging.
var EnableSwagger = false

/*
BASE_URL = "example.com"
BASE_PATH = "/malis"

Example: example.com/malis
*/
func Router(BASE_URL string, BASE_PATH string, provider *OIDC.Provider, logger *Logger.Logger) *chi.Mux {

	//allowBlockedUsers := true
	denyBlockedUsers := false

	adminRoles := globals_roles.AdminRoles
	//clothesRoles := globals_roles.ClothesRoles

	clothesAndAdmins := []string{globals_roles.ADMIN, globals_roles.HAUSEL, globals_roles.KLAMOTTENMEISTER}

	router := chi.NewRouter()

	// Base stack first so every response (incl. 401s from the session check)
	// gets a request id, is logged, recovered from panics and carries the
	// security headers.
	router.Use(chi_middleware.RequestID)
	router.Use(chi_middleware.RealIP)
	router.Use(chi_middleware.Logger)
	router.Use(chi_middleware.Recoverer)
	router.Use(chi_middleware.Timeout(90 * time.Second))
	router.Use(SecurityHeaders)
	router.Use(LimitRequestBody(MaxRequestBodyBytes))
	// Generous global per-IP limit; the OIDC endpoints get a stricter one below.
	router.Use(httprate.LimitByRealIP(GlobalRateLimitPerMinute, time.Minute))

	// No CORS middleware: in production the SPA and the API are served from the
	// same origin, and local development uses the Angular dev-server proxy.
	// Without CORS headers browsers refuse cross-origin reads of the API.

	// OIDC session middleware — verifies the signed session cookie on every
	// request except the public OIDC/health/swagger paths.
	router.Use(provider.SessionMiddleware(logger))

	router.Use(chi_middleware.RedirectSlashes)

	authLimiter := httprate.LimitByRealIP(AuthRateLimitPerMinute, time.Minute)

	//---------------------------

	// OIDC callback stays at the root so the IdP redirect URI
	// (OIDC_REDIRECT_URI) is a stable path that doesn't move with BASE_PATH.
	// It is public — bypassed by SessionMiddleware.
	router.With(authLimiter).Get("/auth/callback", auth.OIDCCallbackHandler(provider))

	router.Route(fmt.Sprintf("%vapi/v1", BASE_PATH), func(router chi.Router) {

		// public OIDC routes, under /api/v1 so they don't collide with the
		// frontend's /login page
		router.With(authLimiter).Get("/login", provider.LoginHandler())
		router.Get("/logout", provider.LogoutHandler(""))

		// Public: branding for the SPA, needed before login.
		router.Get("/config", config.HandleConfig)

		router.Post("/profile", auth.CreateProfile)
		router.Get("/profile", auth.GetProfile)

		//Admin (for User Management)
		router.Get("/admin/users", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(adminRoles, denyBlockedUsers, admin.GetUsers)))
		router.Put("/admin/user/role", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(adminRoles, denyBlockedUsers, admin.AdminChangeUserRole)))
		router.Put("/admin/user/block", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(adminRoles, denyBlockedUsers, admin.SetUserBlockedStatus)))
		router.Delete("/admin/user/{id}", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(adminRoles, denyBlockedUsers, admin.AdminDeleteUser)))
		//Admin User Linking (merge new OIDC users onto old SuperTokens users)
		router.Get("/admin/users-for-merge", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(adminRoles, denyBlockedUsers, auth.GetUsersForMerge)))
		router.Post("/admin/link-user", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(adminRoles, denyBlockedUsers, auth.LinkUser)))
		router.Post("/admin/unlink-user", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(adminRoles, denyBlockedUsers, auth.UnlinkUser)))

		//Users
		router.Get("/users/roles/all", auth_middleware.ProfileCreated(user.GetAllRoles))
		router.Get("/users/roles/admin", auth_middleware.ProfileCreated(user.GetAdminRoles))
		router.Get("/users/roles/clothes", auth_middleware.ProfileCreated(user.GetClothesRoles))
		router.Put("/user/updateinfo", auth_middleware.ProfileCreated(user.UpdateUserInfos))
		// DSGVO Art. 17: users may anonymize their own account — also when blocked.
		router.Delete("/user/me", auth_middleware.ProfileCreatedAllowBlocked(user.DeleteOwnAccount(provider)))
		router.Get("/user/{UserID}", auth_middleware.ProfileCreated(user.GetUser)) // changes behaviour based on user role

		//Items
		router.Get("/item/{ItemID}", auth_middleware.ProfileCreated(item.GetItem))
		router.Get("/items", auth_middleware.ProfileCreated(item.GetItems))

		// Items Admin
		router.Get("/items/inventoryprintout", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.GetInventoryPrintout)))
		router.Get("/items/deleted", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.GetDeletedItems)))
		router.Put("/item/softdelete", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.SoftDeleteItem))
		router.Put("/item/undosoftdelete", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.UndoSoftDeleteItem))
		router.Post("/items", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.CreateItem))
		router.Put("/items", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.UpdateItem))
		router.Put("/item/availability", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.UpdateAvailableStatus))
		router.Put("/item/amount", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.UpdateAmount))
		router.Put("/item/wantedamount", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.UpdateWantedAmount))
		router.Delete("/item/{itemid}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, item.DeleteItem))

		//Purchases
		router.Post("/purchases", auth_middleware.ProfileCreated(auth_middleware.RoleChecker(globals_roles.AllRoles, denyBlockedUsers, purchase.CreatePurchase)))
		router.Get("/purchase/{id}", auth_middleware.ProfileCreated(purchase.GetAllUserPurchases))                                   // changes behaviour based on role
		router.Get("/purchases/user/{id}/{closed}", auth_middleware.ProfileCreated(purchase.GetUserPurchasesByClosed))               // changes behaviour based on role
		router.Get("/purchase/items/{id}", auth_middleware.ProfileCreated(purchase.GetPurchasedItems))                               // changes behaviour based on role
		router.Put("/purchase/{orderid}/item/{itemid}/{amount}", auth_middleware.ProfileCreated(purchase.UpdatePurchasedItemAmount)) // changes behaviour based on role

		// Purchases Admin
		router.Put("/purchase/close/{id}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.MarkOrderClosed))
		router.Put("/purchase/open/{id}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.MarkOrderOpen))
		router.Get("/purchases", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.GetPurchases)) // gets all so admin only
		router.Put("/purchase/item/price", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.UpdateHandoutItemPrice))
		router.Delete("/purchase/{id}/item/{itemid}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.DeletePurchasedItem))
		router.Put("/purchase/{id}/usage", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.UpdateOrderUsage))
		router.Get("/purchase/{id}/usage", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.GetOrderUsage))
		router.Put("/purchase/{id}/items/add", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.AddItemsToOrder))
		router.Post("/purchase/bill/{id}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.GetBillingPDF))
		router.Get("/purchase/picklist/{id}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.GetPickListPDF))
		router.With(httprate.LimitByRealIP(MailRateLimitPerMinute, time.Minute)).Post("/purchase/bill/mail/{id}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, purchase.MailBillingPDF))

		// Handouts
		router.Get("/handouts/{userid}/{date}/{id}", auth_middleware.ProfileCreated(handout.GetUserHandoutsPaginated)) // changes behaviour based on role
		router.Get("/handouts/{id}", auth_middleware.ProfileCreated(handout.GetFirstUserHandouts))                     // changes behaviour based on role
		router.Get("/handouts/summary/{id}", auth_middleware.ProfileCreated(handout.GetHandoutSummaryForOrder))        // changes behaviour based on role
		router.Get("/handouts/order/{id}", auth_middleware.ProfileCreated(handout.GetHandoutsByOrder))                 // changes behaviour based on role
		router.Get("/handout/{id}", auth_middleware.ProfileCreated(handout.GetHandout))
		// changes behaviour based on role
		// Handouts Admin, items with no price %
		router.Get("/handouts/all/{date}/{id}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, handout.GetHandoutsPaginated)) // gets all so admin only
		router.Get("/handouts/all", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, handout.GetFirstHandouts))                 // gets all so admin only
		router.Post("/handouts", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, handout.CreateHandout))
		router.Get("/handouts/admin/{id}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, handout.GetFirstAdminHandouts))                      // gets handouts filtered by admin
		router.Get("/handouts/admin/{adminid}/{date}/{id}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, handout.GetAdminHandoutsPaginated)) // gets handouts filtered by admin
		router.Get("/handouts/cleanups", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, handout.GetFirstExpirationCleanouts))
		router.Get("/handouts/cleanups/{created_at}/{handoutid}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, handout.GetExpirationCleanupsPaginated))
		router.Delete("/handout/{id}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, handout.DeleteHandout))

		// Mails
		router.Get("/mail/all", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, mail.GetAllMails))                       // gets all so admin only
		router.Get("/mail/attachment/{emailid}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, mail.GetPDFAttachment)) // gets all so admin only

		//BurdenAccounts
		router.Get("/burdenaccounts", auth_middleware.ProfileCreated(burdenAccount.GetBurdenAccounts))
		router.Post("/burdenaccounts", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, burdenAccount.CreateBurdenAccount))                     // gets all so admin only
		router.Delete("/burdenaccounts/{burdenAccountID}", auth_middleware.RoleChecker(clothesAndAdmins, denyBlockedUsers, burdenAccount.DeleteBurdenAccount)) // gets all so admin only

	})

	//Health Check Routes---------------
	router.Get("/health/alive", healthcheck.HandleAlive)
	router.Get("/health/dbalive", healthcheck.HandleDBAlive)

	// Swagger Docs Route
	if EnableSwagger {
		router.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("doc.json"), // relative, so it works behind any host
		))
	}

	return router
}
