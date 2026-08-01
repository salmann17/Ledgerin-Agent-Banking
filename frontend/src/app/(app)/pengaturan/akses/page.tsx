import { PermissionEditor } from "@/components/PermissionEditor";

export default function HakAksesPegawaiPage() {
  return (
    <PermissionEditor
      role="staff"
      title="Hak Akses Pegawai"
      description="Centang fitur yang boleh diakses pegawai dan admin toko."
    />
  );
}
