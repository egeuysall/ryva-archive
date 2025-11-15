// Waitlist types matching the backend API

export interface JoinWaitlistRequest {
  email: string;
  name?: string;
}

// Standardized API response structure
export interface APIResponse<T = unknown> {
  success: boolean;
  data?: T;
  error?: APIError;
  meta?: APIMeta;
}

export interface APIError {
  code: string;
  message: string;
  details?: string;
}

export interface APIMeta {
  request_id?: string;
  timestamp?: string;
}

// Waitlist specific data
export interface WaitlistData {
  message: string;
  position?: number;
}

// Type aliases for common responses
export type JoinWaitlistResponse = APIResponse<WaitlistData>;
