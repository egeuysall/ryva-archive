import { ReactElement } from 'react';
import { render, RenderOptions } from '@testing-library/react';

/**
 * Custom render function that wraps components with common providers
 * Add your providers here (ThemeProvider, QueryClientProvider, etc.)
 */
type CustomRenderOptions = Omit<RenderOptions, 'wrapper'>;

interface MockRouter {
  push: ReturnType<typeof vi.fn>;
  replace: ReturnType<typeof vi.fn>;
  prefetch: ReturnType<typeof vi.fn>;
  back: ReturnType<typeof vi.fn>;
  forward: ReturnType<typeof vi.fn>;
  refresh: ReturnType<typeof vi.fn>;
  pathname: string;
  query: Record<string, string | string[]>;
  asPath: string;
  route: string;
}

function customRender(ui: ReactElement, options?: CustomRenderOptions) {
  // Wrapper component that includes all necessary providers
  const Wrapper = ({ children }: { children: React.ReactNode }) => {
    return (
      <>
        {/* Add your providers here */}
        {/* Example: */}
        {/* <ThemeProvider theme={testTheme}> */}
        {/*   <QueryClientProvider client={queryClient}> */}
        {children}
        {/*   </QueryClientProvider> */}
        {/* </ThemeProvider> */}
      </>
    );
  };

  return render(ui, { wrapper: Wrapper, ...options });
}

/**
 * Mock fetch response helper
 */
export function mockFetchResponse<T>(data: T, options?: { ok?: boolean; status?: number }) {
  return {
    ok: options?.ok ?? true,
    status: options?.status ?? 200,
    json: async () => data,
    text: async () => JSON.stringify(data),
    headers: new Headers({ 'Content-Type': 'application/json' }),
  } as Response;
}

/**
 * Mock fetch error helper
 */
export function mockFetchError(message: string, status: number = 500) {
  return {
    ok: false,
    status,
    statusText: message,
    json: async () => ({ error: message }),
    text: async () => JSON.stringify({ error: message }),
    headers: new Headers({ 'Content-Type': 'application/json' }),
  } as Response;
}

/**
 * Wait for async operations with timeout
 */
export function waitFor(ms: number): Promise<void> {
  return new Promise(resolve => setTimeout(resolve, ms));
}

/**
 * Create mock router params
 */
export function createMockRouter(overrides?: Partial<MockRouter>) {
  return {
    push: vi.fn(),
    replace: vi.fn(),
    prefetch: vi.fn(),
    back: vi.fn(),
    forward: vi.fn(),
    refresh: vi.fn(),
    pathname: '/',
    query: {},
    asPath: '/',
    route: '/',
    ...overrides,
  };
}

/**
 * Create mock search params
 */
export function createMockSearchParams(params: Record<string, string> = {}) {
  return new URLSearchParams(params);
}

/**
 * Local storage mock helper
 */
export const mockLocalStorage = (() => {
  let store: Record<string, string> = {};

  return {
    getItem: (key: string) => store[key] || null,
    setItem: (key: string, value: string) => {
      store[key] = value.toString();
    },
    removeItem: (key: string) => {
      delete store[key];
    },
    clear: () => {
      store = {};
    },
    get length() {
      return Object.keys(store).length;
    },
    key: (index: number) => {
      const keys = Object.keys(store);
      return keys[index] || null;
    },
  };
})();

/**
 * Session storage mock helper
 */
export const mockSessionStorage = (() => {
  let store: Record<string, string> = {};

  return {
    getItem: (key: string) => store[key] || null,
    setItem: (key: string, value: string) => {
      store[key] = value.toString();
    },
    removeItem: (key: string) => {
      delete store[key];
    },
    clear: () => {
      store = {};
    },
    get length() {
      return Object.keys(store).length;
    },
    key: (index: number) => {
      const keys = Object.keys(store);
      return keys[index] || null;
    },
  };
})();

/**
 * Mock IntersectionObserver
 */
export function mockIntersectionObserver() {
  global.IntersectionObserver = class IntersectionObserver {
    constructor() {}
    disconnect() {}
    observe() {}
    takeRecords(): IntersectionObserverEntry[] {
      return [];
    }
    unobserve() {}
  } as unknown as typeof global.IntersectionObserver;
}

/**
 * Mock ResizeObserver
 */
export function mockResizeObserver() {
  global.ResizeObserver = class ResizeObserver {
    constructor() {}
    disconnect() {}
    observe() {}
    unobserve() {}
  } as unknown as typeof global.ResizeObserver;
}

/**
 * Mock matchMedia
 */
export function mockMatchMedia(matches: boolean = true) {
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: vi.fn().mockImplementation((query: string) => ({
      matches,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })),
  });
}

interface TestUser {
  id: string;
  name: string;
  email: string;
  createdAt: string;
}

/**
 * Create test user object
 */
export function createTestUser(overrides?: Partial<TestUser>) {
  return {
    id: 'test-user-id',
    name: 'Test User',
    email: 'test@example.com',
    createdAt: new Date().toISOString(),
    ...overrides,
  };
}

/**
 * Suppress console errors/warnings in tests
 */
export function suppressConsole() {
  const originalError = console.error;
  const originalWarn = console.warn;

  beforeAll(() => {
    console.error = vi.fn();
    console.warn = vi.fn();
  });

  afterAll(() => {
    console.error = originalError;
    console.warn = originalWarn;
  });
}

// Re-export everything from @testing-library/react
export * from '@testing-library/react';

// Export custom render as default render
export { customRender as render };
