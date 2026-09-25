const DAYS = ["Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"];
const MONTHS = [
  "Januari", "Februari", "Maret", "April", "Mei", "Juni",
  "Juli", "Agustus", "September", "Oktober", "November", "Desember",
];

export function rupiah(value: number | null | undefined) {
  if (value === null || value === undefined) return "Rp 0";
  const sign = value < 0 ? "-" : "";
  return `Rp ${sign}${Math.abs(value).toLocaleString("id-ID")}`;
}

export function angka(value: number | null | undefined) {
  if (value === null || value === undefined) return "0";
  return value.toLocaleString("id-ID");
}

export function tanggalPanjang(iso: string) {
  const d = new Date(iso);
  return `${DAYS[d.getDay()]}, ${d.getDate()} ${MONTHS[d.getMonth()]} ${d.getFullYear()}`;
}

export function tanggalSingkat(iso: string) {
  const d = new Date(iso);
  return `${DAYS[d.getDay()]}, ${pad(d.getDate())}/${pad(d.getMonth() + 1)}/${d.getFullYear()}`;
}

export function jam(iso: string) {
  const d = new Date(iso);
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function tanggalInput(iso?: string) {
  const d = iso ? new Date(iso) : new Date();
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export function namaBulan(month: number) {
  return MONTHS[month - 1] ?? "";
}

export const DAFTAR_BULAN = MONTHS.map((label, index) => ({ value: index + 1, label }));

export function tahunPilihan(range = 4) {
  const now = new Date().getFullYear();
  return Array.from({ length: range }, (_, i) => now - i);
}

function pad(value: number) {
  return value.toString().padStart(2, "0");
}

export const LABEL_JENIS: Record<string, string> = {
  cash_withdrawal: "Tarik Tunai",
  transfer: "Transfer",
  transfer_service: "Jasa Transfer",
  pulsa: "Mode Pulsa",
  agent_fee: "Fee Agen",
  digital_payment: "Pembayaran Digital",
  operational: "Operasional",
  balance_transfer: "Pindah Saldo",
  balance_adjustment: "Ambil/Tambah Saldo",
  debt: "Hutang Pelanggan",
  debt_payment: "Pelunasan Hutang",
  expense: "Pengeluaran",
  payroll: "Penggajian",
  opening_balance: "Saldo Awal",
};

export const LABEL_TIPE_TRANSFER: Record<string, string> = {
  same_bank: "Sesama Bank",
  interbank: "Antar Bank",
  ewallet: "E-Wallet",
  bpjs: "BPJS",
  pdam: "PDAM",
  va: "Virtual Account",
  internet: "Internet",
  other: "Lainnya",
};

export const LABEL_JENIS_SALDO: Record<string, string> = {
  cash_drawer: "Laci Cash",
  bank: "Bank",
  ewallet: "E-Wallet",
  pulsa_server: "Server Pulsa",
  other: "Lainnya",
};

export function labelJenis(kind: string) {
  return LABEL_JENIS[kind] ?? kind;
}

const LABEL_ROLE: Record<string, string> = {
  owner: "Pemilik",
  supervisor: "Supervisor",
  admin: "Admin Toko",
  staff: "Pegawai",
};

export function roleLabel(role: string) {
  return LABEL_ROLE[role] ?? role;
}

export function namaPencatat(nama: string, role: string) {
  return role === "owner" || role === "supervisor" ? `${nama} (${roleLabel(role)})` : nama;
}
