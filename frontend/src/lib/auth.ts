export type LoginInput = {
  email: string;
  password: string;
};

/**
 * Mock login for the MVP. The backend does not have an auth endpoint yet, so
 * this function performs client-side validation only and writes a mock token
 * to localStorage. Replace with a real API call once the backend supports
 * authentication.
 */
export async function loginManager(input: LoginInput): Promise<void> {
  if (!input.email.trim() || !input.password.trim()) {
    throw new Error("Please enter your email and password.");
  }

  // Simulate a short network round-trip for realistic UX.
  await new Promise((resolve) => setTimeout(resolve, 400));

  localStorage.setItem("zagenda.token", "mock-token");
  localStorage.setItem("zagenda.email", input.email.trim());
}

export function getStoredTenantId(): string {
  const tenantId = localStorage.getItem("zagenda.tenantId");
  if (!tenantId) {
    throw new Error("Tenant not found. Please register your business first.");
  }
  return tenantId;
}
