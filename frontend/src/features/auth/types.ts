export type LoginRequest = {
  email: string;
  password: string;
};

export type LoginResponse = {
  message: string;
};

export type ApiErrorResponse = {
  error?: string;
};
