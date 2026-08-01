import { PermissionEditor } from "@/components/PermissionEditor";

export default function HakAksesSupervisorPage() {
  return (
    <PermissionEditor
      role="supervisor"
      title="Hak Akses Supervisor"
      description="Centang fitur yang boleh diakses supervisor."
    />
  );
}
