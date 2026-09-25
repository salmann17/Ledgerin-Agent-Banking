package app

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/ledgerin/backend/internal/httpx"
)

func (a *App) requirePermission(key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := a.can(r.Context(), identityOf(r), key); err != nil {
				httpx.Fail(w, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (a *App) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer, cors)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.Data(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir(a.Cfg.UploadDir))))

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/register", a.Register)
		r.Post("/auth/login", a.Login)
		r.Post("/auth/refresh", a.Refresh)
		r.Post("/auth/logout", a.Logout)

		r.Group(func(r chi.Router) {
			r.Use(a.requireAuth)

			r.Get("/me", a.Me)

			r.Route("/outlets", func(r chi.Router) {
				r.Get("/", a.ListOutlets)
				r.With(a.requireRole("owner")).Post("/", a.CreateOutlet)
				r.Route("/{outletID}", func(r chi.Router) {
					r.Get("/", a.GetOutlet)
					r.With(a.requireRole("owner")).Put("/", a.UpdateOutlet)
					r.With(a.requireRole("owner")).Delete("/", a.DeleteOutlet)
					r.With(a.requireRole("owner")).Patch("/24h", a.ToggleOutlet24h)
					r.With(a.requireRole("owner")).Patch("/auto-admin", a.ToggleOutletAutoAdmin)

					r.Get("/users", a.ListOutletUsers)
					r.Get("/recorders", a.ListOutletRecorders)
					r.Get("/funding-sources", a.ListFundingSources)
					r.With(a.requirePermission("funding_source.create")).Post("/funding-sources", a.CreateFundingSource)
					r.With(a.requirePermission("funding_source.edit")).Patch("/funding-sources/reorder", a.ReorderFundingSources)
					r.Get("/balances", a.OutletBalances)

					r.Get("/transactions", a.ListTransactions)
					r.Get("/transactions/summary", a.TransactionSummary)
					r.Get("/balance-transfers", a.ListTransfers)
					r.Get("/balance-adjustments", a.ListAdjustments)
					r.Get("/expenses", a.ListExpenses)
					r.Get("/auto-admin-rules", a.ListAutoAdminRules)

					r.Get("/receipt-settings", a.GetReceiptSettings)
					r.With(a.requireRole("owner", "supervisor")).Put("/receipt-settings", a.UpdateReceiptSettings)
					r.With(a.requireRole("owner", "supervisor")).Post("/receipt-settings/logo", a.UploadReceiptLogo)

					r.With(a.requirePermission("transaction.export_excel")).Get("/reports/transactions.xlsx", a.TransactionReport)
					r.With(a.requirePermission("transaction.export_excel")).Get("/reports/digital.xlsx", a.DigitalReport)
					r.With(a.requirePermission("transaction.export_excel")).Get("/reports/cashflow.xlsx", a.CashflowReport)
					r.With(a.requirePermission("transaction.wa_total_profit")).Get("/reports/whatsapp", a.WhatsAppPreview)
				})
			})

			r.With(a.requireRole("owner")).Get("/users", a.ListTenantUsers)
			r.With(a.requireRole("owner")).Post("/users", a.CreateUser)
			r.With(a.requireRole("owner")).Put("/users/{userID}", a.UpdateUser)
			r.With(a.requireRole("owner")).Patch("/users/{userID}/status", a.ToggleUserStatus)

			r.With(a.requireRole("owner")).Get("/settings/supervisor", a.GetSupervisorSettings)
			r.With(a.requireRole("owner")).Put("/settings/supervisor-mode", a.UpdateSupervisorMode)
			r.With(a.requireRole("owner")).Post("/supervisors", a.AssignSupervisor)
			r.With(a.requireRole("owner")).Delete("/supervisors/{assignmentID}", a.RemoveSupervisor)

			r.With(a.requireRole("owner")).Get("/permissions/{role}", a.GetPermissions)
			r.With(a.requireRole("owner")).Put("/permissions/{role}", a.UpdatePermissions)

			r.With(a.requirePermission("funding_source.edit")).Put("/funding-sources/{fundingID}", a.UpdateFundingSource)
			r.With(a.requirePermission("funding_source.delete")).Delete("/funding-sources/{fundingID}", a.DeleteFundingSource)

			r.Post("/transactions", a.CreateTransaction)
			r.With(a.requirePermission("transaction.edit")).Put("/transactions/{documentID}", a.UpdateTransaction)
			r.With(a.requirePermission("transaction.delete")).Delete("/transactions/{documentID}", a.DeleteTransaction)

			r.With(a.requirePermission("balance_transfer.create")).Post("/balance-transfers", a.CreateTransfer)
			r.With(a.requirePermission("balance_transfer.delete")).Delete("/balance-transfers/{documentID}", a.DeleteTransfer)

			r.Post("/balance-adjustments", a.CreateAdjustment)
			r.With(a.requirePermission("balance_adjustment.withdraw_delete")).Delete("/balance-adjustments/{documentID}", a.DeleteAdjustment)

			r.With(a.requirePermission("expense.create")).Post("/expenses", a.CreateExpense)
			r.With(a.requirePermission("expense.edit")).Put("/expenses/{expenseID}", a.UpdateExpense)
			r.With(a.requirePermission("expense.delete")).Delete("/expenses/{expenseID}", a.DeleteExpense)

			r.With(a.requireRole("owner", "supervisor")).Get("/payrolls", a.ListPayrolls)
			r.With(a.requireRole("owner", "supervisor")).Get("/payrolls/summary", a.PayrollSummary)
			r.With(a.requireRole("owner", "supervisor")).Post("/payrolls", a.CreatePayroll)
			r.With(a.requireRole("owner", "supervisor")).Put("/payrolls/{payrollID}", a.UpdatePayroll)
			r.With(a.requireRole("owner", "supervisor")).Patch("/payrolls/{payrollID}/status", a.UpdatePayrollStatus)
			r.With(a.requireRole("owner", "supervisor")).Delete("/payrolls/{payrollID}", a.DeletePayroll)

			r.Get("/customers", a.ListCustomers)
			r.With(a.requirePermission("customer.create")).Post("/customers", a.CreateCustomer)
			r.With(a.requirePermission("customer.edit")).Put("/customers/{customerID}", a.UpdateCustomer)
			r.With(a.requirePermission("customer.delete")).Delete("/customers/{customerID}", a.DeleteCustomer)

			r.Get("/debts", a.ListDebts)
			r.With(a.requirePermission("debt.create")).Post("/debts", a.CreateDebt)
			r.With(a.requirePermission("debt.update_status")).Post("/debts/{debtID}/payment", a.PayDebt)
			r.With(a.requireRole("owner", "supervisor")).Delete("/debts/{debtID}", a.DeleteDebt)

			r.Get("/bank-accounts", a.ListBankAccounts)
			r.With(a.requireRole("owner", "supervisor")).Post("/bank-accounts", a.CreateBankAccount)
			r.With(a.requireRole("owner", "supervisor")).Put("/bank-accounts/{accountID}", a.UpdateBankAccount)
			r.With(a.requireRole("owner", "supervisor")).Delete("/bank-accounts/{accountID}", a.DeleteBankAccount)

			r.Get("/receipts", a.ListReceipts)
			r.Post("/receipts", a.CreateReceipt)
			r.Get("/receipts/{receiptID}", a.GetReceipt)

			r.With(a.requireRole("owner")).Post("/auto-admin-rules", a.CreateAutoAdminRule)
			r.With(a.requireRole("owner")).Put("/auto-admin-rules/{ruleID}", a.UpdateAutoAdminRule)
			r.With(a.requireRole("owner")).Delete("/auto-admin-rules/{ruleID}", a.DeleteAutoAdminRule)

			r.Get("/dashboard/summary", a.DashboardSummary)
			r.Get("/dashboard/outlets", a.DashboardOutlets)
		})
	})

	return r
}
