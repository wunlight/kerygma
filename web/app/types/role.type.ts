export interface RoleDTO {
  id: string;
  name: string;
  label: string;
  level: number;
  permission_ids: string[];
}

export interface RoleForm {
  name: string;
  label: string;
  level: number;
  permission_ids: string[];
}
