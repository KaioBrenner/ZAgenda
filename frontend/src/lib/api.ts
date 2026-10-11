/**
 * Thin HTTP client for the Zagenda Go backend.
 *
 * Browser requests go to the same-origin `/api/v1` path, which is rewritten to
 * the Go backend by Next.js. This avoids CORS issues while the API does not
 * enable it. Server-side rendering falls back to the direct backend URL.
 */

const SERVER_API_BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080/api/v1";

export class ApiError extends Error {
  constructor(
    message: string,
    public readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export async function api<T>(
  path: string,
  init?: RequestInit,
): Promise<T | undefined> {
  const baseUrl = typeof window === "undefined" ? SERVER_API_BASE_URL : "/api/v1";
  const url = `${baseUrl}${path}`;

  const headers = new Headers({
    "Content-Type": "application/json",
  });
  if (init?.headers) {
    new Headers(init.headers).forEach((value, key) => {
      headers.set(key, value);
    });
  }

  try {
    const response = await fetch(url, {
      ...init,
      headers,
    });

    if (!response.ok) {
      let message = `Request failed with status ${response.status}`;
      try {
        const body = (await response.json()) as { error?: string };
        if (body.error) {
          message = body.error;
        }
      } catch {
        // response body is not JSON
      }
      throw new ApiError(message, response.status);
    }

    if (response.status === 204) {
      return undefined;
    }

    return response.json() as Promise<T>;
  } catch (error) {
    if (error instanceof ApiError) {
      throw error;
    }
    throw new ApiError("Unable to reach the server. Please try again.", 0);
  }
}

export type Tenant = {
  id: string;
  name: string;
  slug: string;
  phone: string;
  subscription_status: "trial" | "active";
  whatsapp_instance_name: string;
  whatsapp_connected: boolean;
  created_at: string;
  updated_at: string;
};

export type CreateTenantInput = {
  name: string;
  phone: string;
};

export function createTenant(input: CreateTenantInput): Promise<Tenant> {
  return api<Tenant>("/tenants", {
    method: "POST",
    body: JSON.stringify(input),
  }) as Promise<Tenant>;
}

export function getTenantBySlug(slug: string): Promise<Tenant> {
  return api<Tenant>(`/tenants/slug/${encodeURIComponent(slug)}`, {
    method: "GET",
  }) as Promise<Tenant>;
}

export type ConnectWhatsAppResponse = {
  qr_code_base64: string;
};

export function connectWhatsApp(
  tenantId: string,
): Promise<ConnectWhatsAppResponse> {
  return api<ConnectWhatsAppResponse>(
    `/tenants/${tenantId}/whatsapp/connect`,
    {
      method: "POST",
    },
  ) as Promise<ConnectWhatsAppResponse>;
}

export type HoursWindow = {
  start: string;
  end: string;
};

export type Professional = {
  id: string;
  tenant_id: string;
  name: string;
  working_hours?: HoursWindow;
  pause_hours?: HoursWindow;
  created_at: string;
};

export type CreateProfessionalInput = {
  name: string;
  working_hours?: HoursWindow;
  pause_hours?: HoursWindow;
};

export function listProfessionals(tenantId: string): Promise<Professional[]> {
  return api<Professional[]>(`/tenants/${tenantId}/professionals`, {
    method: "GET",
  }) as Promise<Professional[]>;
}

export function createProfessional(
  tenantId: string,
  input: CreateProfessionalInput,
): Promise<Professional> {
  return api<Professional>(`/tenants/${tenantId}/professionals`, {
    method: "POST",
    body: JSON.stringify(input),
  }) as Promise<Professional>;
}

export function deleteProfessional(
  tenantId: string,
  id: string,
): Promise<void> {
  return api<void>(`/tenants/${tenantId}/professionals/${id}`, {
    method: "DELETE",
  }) as Promise<void>;
}

export type Service = {
  id: string;
  tenant_id: string;
  name: string;
  price: number;
  duration_minutes: number;
  reminder_days: number;
  created_at: string;
};

export type CreateServiceInput = {
  name: string;
  price: number;
  duration_minutes: number;
  reminder_days: number;
};

export function listServices(tenantId: string): Promise<Service[]> {
  return api<Service[]>(`/tenants/${tenantId}/services`, {
    method: "GET",
  }) as Promise<Service[]>;
}

export function createService(
  tenantId: string,
  input: CreateServiceInput,
): Promise<Service> {
  return api<Service>(`/tenants/${tenantId}/services`, {
    method: "POST",
    body: JSON.stringify(input),
  }) as Promise<Service>;
}

export function deleteService(tenantId: string, id: string): Promise<void> {
  return api<void>(`/tenants/${tenantId}/services/${id}`, {
    method: "DELETE",
  }) as Promise<void>;
}

export type AvailableSlotsResponse = {
  available_slots: string[];
};

export function getAvailableSlots(
  tenantId: string,
  professionalId: string,
  date: string,
  serviceId: string,
): Promise<AvailableSlotsResponse> {
  const params = new URLSearchParams({
    date,
    serviceId,
  });
  return api<AvailableSlotsResponse>(
    `/tenants/${tenantId}/professionals/${professionalId}/available-slots?${params.toString()}`,
    { method: "GET" },
  ) as Promise<AvailableSlotsResponse>;
}

export type Appointment = {
  id: string;
  tenant_id: string;
  professional_id: string;
  customer_id: string;
  service_id: string;
  start_time: string;
  end_time: string;
  status: "scheduled" | "canceled" | "completed";
  created_at: string;
};

export type CreateAppointmentInput = {
  tenant_id: string;
  professional_id: string;
  service_id: string;
  customer_name: string;
  customer_phone: string;
  start_time: string;
};

export function createAppointment(
  input: CreateAppointmentInput,
): Promise<{ status: string }> {
  return api<{ status: string }>("/appointments", {
    method: "POST",
    body: JSON.stringify(input),
  }) as Promise<{ status: string }>;
}
