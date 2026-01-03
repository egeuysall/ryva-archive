// Base API response structure that matches the Go backend
export interface APIResponse<T = unknown> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
    details?: Record<string, unknown>;
  };
  meta?: {
    request_id: string;
    timestamp: string;
  };
}

// API Error interface for type-safe error handling
export interface APIError {
  error?: {
    code?: string;
    message?: string;
    details?: Record<string, unknown>;
  };
}
