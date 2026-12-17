export interface UserDTO {
  id: string;
  name: string;
  email: string;
  role_id: string;
  role_name: string;
}

export interface CreateUserForm {
  name: string;
  email: string;
  password: string;
  role_id: string;
}

export interface UpdateUserForm {
  name: string;
  role_id: string;
}
