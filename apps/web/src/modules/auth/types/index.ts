// Re-export API types
export type {
  User,
  OrganizationMembership,
  GetMeResponse,
  UpdateProfileRequest,
  UpdateProfileResponse,
  CompleteOnboardingResponse,
  GetPreferencesResponse,
  UpdatePreferencesRequest,
  UpdatePreferencesResponse,
} from '@/lib/api/types';

// Auth form types
export interface LoginFormData {
  email: string;
  password: string;
}

export interface SignupFormData {
  email: string;
  password: string;
  full_name?: string;
}

// OAuth provider types
export type OAuthProvider = 'google' | 'github';

// Auth error types
export interface AuthError {
  message: string;
  code?: string;
}
