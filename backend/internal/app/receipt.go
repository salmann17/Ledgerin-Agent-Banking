package app

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ledgerin/backend/internal/httpx"
)

const maxLogoSize = 2 << 20

type receiptSettings struct {
	OutletID   int64   `json:"outlet_id"`
	StoreName  *string `json:"store_name"`
	Address    *string `json:"address"`
	FooterText *string `json:"footer_text"`
	LogoPath   *string `json:"logo_path"`
}

func (a *App) GetReceiptSettings(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var s receiptSettings
	err = a.Pool.QueryRow(r.Context(), `
		SELECT rs.outlet_id, COALESCE(rs.store_name, o.name), COALESCE(rs.address, o.address),
		       rs.footer_text, rs.logo_path
		FROM outlets o
		LEFT JOIN receipt_settings rs ON rs.outlet_id = o.id
		WHERE o.tenant_id = $1 AND o.id = $2`, id.TenantID, outletID).
		Scan(&s.OutletID, &s.StoreName, &s.Address, &s.FooterText, &s.LogoPath)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "outlet tidak ditemukan"))
		return
	}
	s.OutletID = outletID
	httpx.Data(w, http.StatusOK, s)
}

type receiptSettingsRequest struct {
	StoreName  *string `json:"store_name"`
	Address    *string `json:"address"`
	FooterText *string `json:"footer_text"`
}

func (a *App) UpdateReceiptSettings(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req receiptSettingsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var s receiptSettings
	if err := a.Pool.QueryRow(r.Context(), `
		INSERT INTO receipt_settings (tenant_id, outlet_id, store_name, address, footer_text)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (outlet_id) DO UPDATE SET
			store_name = COALESCE(EXCLUDED.store_name, receipt_settings.store_name),
			address = COALESCE(EXCLUDED.address, receipt_settings.address),
			footer_text = COALESCE(EXCLUDED.footer_text, receipt_settings.footer_text),
			updated_at = now()
		RETURNING outlet_id, store_name, address, footer_text, logo_path`,
		id.TenantID, outletID, req.StoreName, req.Address, req.FooterText).
		Scan(&s.OutletID, &s.StoreName, &s.Address, &s.FooterText, &s.LogoPath); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, s)
}

func (a *App) UploadReceiptLogo(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	if err := r.ParseMultipartForm(maxLogoSize + 1024); err != nil {
		httpx.Fail(w, httpx.BadRequest("gagal membaca file upload"))
		return
	}
	file, header, err := r.FormFile("logo")
	if err != nil {
		httpx.Fail(w, httpx.BadRequest("file logo wajib diunggah dengan field bernama logo"))
		return
	}
	defer file.Close()

	if header.Size > maxLogoSize {
		httpx.Fail(w, httpx.Unprocessable("ukuran logo maksimal 2 MB"))
		return
	}
	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp":
	default:
		httpx.Fail(w, httpx.Unprocessable("format logo harus png, jpg, atau webp"))
		return
	}

	dir := filepath.Join(a.Cfg.UploadDir, "receipt-logo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		httpx.Fail(w, err)
		return
	}
	name := fmt.Sprintf("outlet-%d-%d%s", outletID, time.Now().Unix(), ext)
	target := filepath.Join(dir, name)

	dst, err := os.Create(target)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, io.LimitReader(file, maxLogoSize)); err != nil {
		httpx.Fail(w, err)
		return
	}

	stored := filepath.ToSlash(filepath.Join("receipt-logo", name))
	if _, err := a.Pool.Exec(r.Context(), `
		INSERT INTO receipt_settings (tenant_id, outlet_id, logo_path)
		VALUES ($1,$2,$3)
		ON CONFLICT (outlet_id) DO UPDATE SET logo_path = EXCLUDED.logo_path, updated_at = now()`,
		id.TenantID, outletID, stored); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, map[string]any{"logo_path": stored})
}

type receiptResponse struct {
	ID                    int64     `json:"id"`
	OutletID              int64     `json:"outlet_id"`
	ReceiptNo             string    `json:"receipt_no"`
	SenderBankName        *string   `json:"sender_bank_name"`
	SenderAccountHolder   *string   `json:"sender_account_holder"`
	SenderAccountNumber   *string   `json:"sender_account_number"`
	ReceiverBankName      string    `json:"receiver_bank_name"`
	ReceiverAccountHolder string    `json:"receiver_account_holder"`
	ReceiverAccountNumber string    `json:"receiver_account_number"`
	TransferredAt         time.Time `json:"transferred_at"`
	Amount                int64     `json:"amount"`
	AdminBank             int64     `json:"admin_bank"`
	AdminCounter          int64     `json:"admin_counter"`
	TotalPaid             int64     `json:"total_paid"`
	FooterText            *string   `json:"footer_text"`
	CreatedAt             time.Time `json:"created_at"`
}

const receiptColumns = `id, outlet_id, receipt_no, sender_bank_name, sender_account_holder,
	sender_account_number, receiver_bank_name, receiver_account_holder, receiver_account_number,
	transferred_at, amount, admin_bank, admin_counter, total_paid, footer_text, created_at`

func (a *App) ListReceipts(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	page, perPage := httpx.Pagination(r)

	outletIDs, err := a.accessibleOutletIDs(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if len(outletIDs) == 0 {
		httpx.List(w, []receiptResponse{}, httpx.BuildMeta(page, perPage, 0), nil)
		return
	}

	var total int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT count(*) FROM receipts WHERE tenant_id = $1 AND outlet_id = ANY($2)`,
		id.TenantID, outletIDs).Scan(&total); err != nil {
		httpx.Fail(w, err)
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		SELECT `+receiptColumns+` FROM receipts
		WHERE tenant_id = $1 AND outlet_id = ANY($2)
		ORDER BY created_at DESC, id DESC
		LIMIT $3 OFFSET $4`, id.TenantID, outletIDs, perPage, (page-1)*perPage)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []receiptResponse{}
	for rows.Next() {
		rec, err := scanReceipt(rows)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, rec)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.List(w, list, httpx.BuildMeta(page, perPage, total), nil)
}

type scannable interface {
	Scan(dest ...any) error
}

func scanReceipt(row scannable) (receiptResponse, error) {
	var rec receiptResponse
	err := row.Scan(&rec.ID, &rec.OutletID, &rec.ReceiptNo, &rec.SenderBankName,
		&rec.SenderAccountHolder, &rec.SenderAccountNumber, &rec.ReceiverBankName,
		&rec.ReceiverAccountHolder, &rec.ReceiverAccountNumber, &rec.TransferredAt,
		&rec.Amount, &rec.AdminBank, &rec.AdminCounter, &rec.TotalPaid, &rec.FooterText, &rec.CreatedAt)
	return rec, err
}

type receiptRequest struct {
	OutletID              int64   `json:"outlet_id"`
	SenderBankName        *string `json:"sender_bank_name"`
	SenderAccountHolder   *string `json:"sender_account_holder"`
	SenderAccountNumber   *string `json:"sender_account_number"`
	ReceiverBankName      string  `json:"receiver_bank_name"`
	ReceiverAccountHolder string  `json:"receiver_account_holder"`
	ReceiverAccountNumber string  `json:"receiver_account_number"`
	TransferredAt         string  `json:"transferred_at"`
	Amount                int64   `json:"amount"`
	AdminBank             int64   `json:"admin_bank"`
	AdminCounter          int64   `json:"admin_counter"`
	FooterText            *string `json:"footer_text"`
}

func (a *App) CreateReceipt(w http.ResponseWriter, r *http.Request) {
	var req receiptRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.ReceiverBankName == "" || req.ReceiverAccountHolder == "" || req.ReceiverAccountNumber == "" {
		httpx.Fail(w, httpx.BadRequest("data penerima wajib diisi lengkap"))
		return
	}
	if req.Amount <= 0 {
		httpx.Fail(w, httpx.BadRequest("nominal transfer wajib lebih dari nol"))
		return
	}
	if req.AdminBank < 0 || req.AdminCounter < 0 {
		httpx.Fail(w, httpx.BadRequest("admin tidak boleh negatif"))
		return
	}
	id := identityOf(r)
	if err := a.authorizeOutlet(r.Context(), id, req.OutletID); err != nil {
		httpx.Fail(w, err)
		return
	}
	transferredAt, err := a.parseOccurredAt(req.TransferredAt)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var seq int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT COALESCE(max(substring(receipt_no FROM 5)::bigint), 0) + 1
		FROM receipts WHERE tenant_id = $1 AND receipt_no LIKE 'STR-%'`, id.TenantID).Scan(&seq); err != nil {
		httpx.Fail(w, err)
		return
	}
	receiptNo := fmt.Sprintf("STR-%06d", seq)

	rec, err := scanReceipt(a.Pool.QueryRow(r.Context(), `
		INSERT INTO receipts (tenant_id, outlet_id, receipt_no, sender_bank_name, sender_account_holder,
			sender_account_number, receiver_bank_name, receiver_account_holder, receiver_account_number,
			transferred_at, amount, admin_bank, admin_counter, footer_text, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,
			COALESCE($14, (SELECT footer_text FROM receipt_settings WHERE outlet_id = $2)), $15)
		RETURNING `+receiptColumns,
		id.TenantID, req.OutletID, receiptNo, req.SenderBankName, req.SenderAccountHolder,
		req.SenderAccountNumber, req.ReceiverBankName, req.ReceiverAccountHolder,
		req.ReceiverAccountNumber, transferredAt, req.Amount, req.AdminBank, req.AdminCounter,
		req.FooterText, id.UserID))
	if err != nil {
		httpx.Fail(w, translateConflict(err, "nomor struk sudah dipakai, coba lagi"))
		return
	}
	httpx.Data(w, http.StatusCreated, rec)
}

func (a *App) GetReceipt(w http.ResponseWriter, r *http.Request) {
	receiptID, err := pathID(r, "receiptID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	rec, err := scanReceipt(a.Pool.QueryRow(r.Context(), `
		SELECT `+receiptColumns+` FROM receipts WHERE tenant_id = $1 AND id = $2`,
		id.TenantID, receiptID))
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "struk tidak ditemukan"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, rec.OutletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	var settings receiptSettings
	_ = a.Pool.QueryRow(r.Context(), `
		SELECT COALESCE(rs.store_name, o.name), COALESCE(rs.address, o.address), rs.footer_text, rs.logo_path
		FROM outlets o LEFT JOIN receipt_settings rs ON rs.outlet_id = o.id
		WHERE o.id = $1`, rec.OutletID).
		Scan(&settings.StoreName, &settings.Address, &settings.FooterText, &settings.LogoPath)

	httpx.Data(w, http.StatusOK, map[string]any{"receipt": rec, "settings": settings})
}
