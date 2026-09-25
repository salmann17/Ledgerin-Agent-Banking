export type Role = "owner" | "supervisor" | "admin" | "staff";

export type User = {
  id: number;
  tenant_id: number;
  outlet_id: number | null;
  email: string;
  username: string;
  full_name: string;
  role: Role;
};

export type OutletUser = {
  id: number;
  outlet_id: number | null;
  email: string;
  username: string;
  full_name: string;
  first_name: string | null;
  last_name: string | null;
  whatsapp: string | null;
  role: Role;
  is_active: boolean;
};

export type Session = {
  access_token: string;
  refresh_token: string;
  expires_at: string;
  user: User;
};

export type Me = {
  user: User;
  outlet_name: string | null;
  supervisor_mode: "central" | "per_outlet";
  permissions: Record<string, boolean>;
  accessible_outlet: number[] | null;
};

export type Outlet = {
  id: number;
  name: string;
  address: string | null;
  is_24h: boolean;
  auto_admin_enabled: boolean;
  total_staff: number;
};

export type FundingSource = {
  id: number;
  outlet_id: number;
  kind: "cash_drawer" | "bank" | "ewallet" | "pulsa_server" | "other";
  name: string;
  balance: number;
  opening_balance: number;
  opening_balance_at: string | null;
  sort_order: number;
  note: string | null;
  updated_at: string;
};

export type LedgerEntry = {
  funding_source_id: number;
  funding_name: string;
  funding_kind: string;
  outlet_id: number;
  delta: number;
  balance_before: number;
  balance_after: number;
};

export type LedgerRow = {
  id: number;
  doc_no: string;
  doc_type: string;
  kind: string;
  status: string;
  occurred_at: string;
  outlet_id: number;
  created_by_id: number | null;
  created_by_name: string | null;
  transfer_kind: string | null;
  source_name: string | null;
  destination_name: string | null;
  amount: number;
  admin_in: number;
  admin_out: number;
  admin_counter: number;
  admin_bank: number;
  admin_amount: number;
  cost_price: number;
  sell_price: number;
  gross_profit: number;
  cash_direction: "in" | "out" | null;
  note: string | null;
  entries: LedgerEntry[];
};

export type TransactionSummary = {
  transfer: number;
  cash_withdrawal: number;
  omset: number;
  admin_bank: number;
  operational: number;
  bank_ops_fee: number;
  gross_profit: number;
  profit: number;
  total_transaction: number;
  asset_cash: number;
  asset_balance: number;
  total_asset: number;
};

export type OutletMetrics = {
  outlet_id: number;
  outlet_name: string;
  total_transaction: number;
  omset: number;
  gross_profit: number;
  bank_ops_fee: number;
  profit: number;
  expense: number;
  net_profit: number;
  asset_cash: number;
  asset_balance: number;
  total_asset: number;
};

export type Meta = {
  page: number;
  per_page: number;
  total: number;
  total_page: number;
};

export type TransferRow = {
  document_id: number;
  doc_no: string;
  occurred_at: string;
  moved_by_name: string | null;
  from_outlet_name: string;
  to_outlet_name: string;
  from_funding_name: string;
  to_funding_name: string;
  amount: number;
  admin_amount: number;
  operational_borne_by: "sender" | "receiver" | "none";
  is_cross_outlet: boolean;
  note: string | null;
  entries: LedgerEntry[];
};

export type AdjustmentRow = {
  document_id: number;
  doc_no: string;
  occurred_at: string;
  created_by_name: string | null;
  funding_name: string;
  kind: "deposit" | "withdrawal";
  amount: number;
  admin_amount: number;
  note: string | null;
  entries: LedgerEntry[];
};

export type ExpenseRow = {
  id: number;
  outlet_id: number;
  document_id: number | null;
  source: "manual" | "debt" | "payroll";
  funding_name: string | null;
  expense_date: string;
  amount: number;
  note: string | null;
  created_by_name: string | null;
};

export type PayrollRow = {
  id: number;
  outlet_id: number;
  outlet_name: string;
  user_id: number;
  user_name: string;
  period_year: number;
  period_month: number;
  base_salary: number;
  allowance: number;
  deduction: number;
  total_salary: number;
  status: "pending" | "paid";
  paid_at: string | null;
  record_as_expense: boolean;
  note: string | null;
};

export type Customer = {
  id: number;
  name: string;
  whatsapp: string | null;
  address: string | null;
};

export type DebtRow = {
  id: number;
  outlet_id: number;
  outlet_name: string;
  customer_id: number;
  customer_name: string;
  customer_whatsapp: string | null;
  funding_name: string;
  borrowed_at: string;
  amount: number;
  description: string | null;
  record_as_expense: boolean;
  status: "unpaid" | "paid";
  paid_at: string | null;
  entries: LedgerEntry[];
};

export type BankAccount = {
  id: number;
  bank_name: string;
  account_holder: string;
  account_number: string;
};

export type Receipt = {
  id: number;
  outlet_id: number;
  receipt_no: string;
  sender_bank_name: string | null;
  sender_account_holder: string | null;
  sender_account_number: string | null;
  receiver_bank_name: string;
  receiver_account_holder: string;
  receiver_account_number: string;
  transferred_at: string;
  amount: number;
  admin_bank: number;
  admin_counter: number;
  total_paid: number;
  footer_text: string | null;
  created_at: string;
};

export type ReceiptSettings = {
  outlet_id: number;
  store_name: string | null;
  address: string | null;
  footer_text: string | null;
  logo_path: string | null;
};

export type AutoAdminRule = {
  id: number;
  outlet_id: number;
  tx_type: "cash_withdrawal" | "transfer";
  transfer_kind: string | null;
  amount_from: number;
  amount_to: number;
  admin_amount: number;
  admin_type: "in" | "out";
  is_active: boolean;
};

export type PermissionEntry = {
  key: string;
  group: string;
  label: string;
  allowed: boolean;
};

export type SupervisorAssignment = {
  id: number;
  user_id: number;
  user_name: string;
  outlet_id: number | null;
  outlet_name: string | null;
};

export type StaffOption = { id: number; full_name: string; role: string };
