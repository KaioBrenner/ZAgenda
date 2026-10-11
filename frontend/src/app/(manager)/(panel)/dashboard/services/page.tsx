"use client";

import { useEffect, useState } from "react";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Input";
import {
  ApiError,
  createService,
  deleteService,
  listServices,
  type Service,
} from "@/lib/api";
import { getStoredTenantId } from "@/lib/auth";

function reaisToCents(value: string): number | null {
  const parsed = Number.parseFloat(value.replace(",", "."));
  if (Number.isNaN(parsed) || parsed <= 0) {
    return null;
  }
  return Math.round(parsed * 100);
}

function formatPrice(cents: number): string {
  return new Intl.NumberFormat("pt-BR", {
    style: "currency",
    currency: "BRL",
  }).format(cents / 100);
}

export default function ServicesPage() {
  const [services, setServices] = useState<Service[]>([]);
  const [isLoadingList, setIsLoadingList] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  const [formData, setFormData] = useState({
    name: "",
    price: "",
    durationMinutes: "",
    reminderDays: "",
  });

  useEffect(() => {
    async function loadServices() {
      try {
        const tenantId = getStoredTenantId();
        const data = await listServices(tenantId);
        setServices(data);
      } catch (error) {
        if (error instanceof ApiError) {
          setError(error.message);
        } else if (error instanceof Error) {
          setError(error.message);
        } else {
          setError("An unexpected error occurred. Please try again.");
        }
      } finally {
        setIsLoadingList(false);
      }
    }

    void loadServices();
  }, []);

  const handleChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = event.target;
    setFormData((previous) => ({ ...previous, [name]: value }));
    setFieldErrors((previous) => {
      const next = { ...previous };
      delete next[name];
      return next;
    });
  };

  const validateForm = (): { isValid: boolean; priceCents: number | null } => {
    const errors: Record<string, string> = {};
    let priceCents: number | null = null;

    if (!formData.name.trim()) {
      errors.name = "Service name is required.";
    }

    priceCents = reaisToCents(formData.price);
    if (priceCents === null) {
      errors.price = "Enter a valid price greater than zero.";
    }

    const duration = Number.parseInt(formData.durationMinutes, 10);
    if (Number.isNaN(duration) || duration < 1) {
      errors.durationMinutes = "Duration must be at least 1 minute.";
    }

    const reminderDays = formData.reminderDays.trim()
      ? Number.parseInt(formData.reminderDays, 10)
      : 0;
    if (Number.isNaN(reminderDays) || reminderDays < 0) {
      errors.reminderDays = "Reminder days must be zero or more.";
    }

    setFieldErrors(errors);
    return { isValid: Object.keys(errors).length === 0, priceCents };
  };

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError(null);

    const { isValid, priceCents } = validateForm();
    if (!isValid || priceCents === null) {
      return;
    }

    setIsSubmitting(true);

    try {
      const tenantId = getStoredTenantId();
      const input = {
        name: formData.name.trim(),
        price: priceCents,
        duration_minutes: Number.parseInt(formData.durationMinutes, 10),
        reminder_days: formData.reminderDays.trim()
          ? Number.parseInt(formData.reminderDays, 10)
          : 0,
      };

      const created = await createService(tenantId, input);
      setServices((previous) => [...previous, created]);
      setFormData({
        name: "",
        price: "",
        durationMinutes: "",
        reminderDays: "",
      });
      setFieldErrors({});
    } catch (error) {
      if (error instanceof ApiError) {
        setError(error.message);
      } else if (error instanceof Error) {
        setError(error.message);
      } else {
        setError("An unexpected error occurred. Please try again.");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleDelete = async (id: string) => {
    setError(null);
    setDeletingId(id);

    try {
      const tenantId = getStoredTenantId();
      await deleteService(tenantId, id);
      setServices((previous) => previous.filter((item) => item.id !== id));
    } catch (error) {
      if (error instanceof ApiError) {
        setError(error.message);
      } else if (error instanceof Error) {
        setError(error.message);
      } else {
        setError("An unexpected error occurred. Please try again.");
      }
    } finally {
      setDeletingId(null);
    }
  };

  return (
    <div>
      <h1 className="text-2xl font-semibold tracking-tight">Services</h1>
      <p className="mt-2 text-gray-600">
        Add the services your business offers and their pricing.
      </p>

      <div className="mt-8 grid grid-cols-1 gap-8 lg:grid-cols-2 lg:items-start">
        <div className="rounded-2xl bg-white p-8 shadow-sm">
          <h2 className="text-lg font-semibold tracking-tight">
            Add a service
          </h2>
          <p className="mt-1 text-sm text-gray-600">
            Price is in reais (e.g. 45.00).
          </p>

          <form onSubmit={handleSubmit} className="mt-6 flex flex-col gap-5">
            <Input
              label="Service name"
              name="name"
              type="text"
              value={formData.name}
              onChange={handleChange}
              placeholder="e.g. Haircut"
              error={fieldErrors.name}
              required
            />

            <div className="grid grid-cols-2 gap-4">
              <Input
                label="Price (R$)"
                name="price"
                type="number"
                step="0.01"
                min="0.01"
                value={formData.price}
                onChange={handleChange}
                placeholder="45.00"
                error={fieldErrors.price}
                required
              />
              <Input
                label="Duration (min)"
                name="durationMinutes"
                type="number"
                min="1"
                value={formData.durationMinutes}
                onChange={handleChange}
                placeholder="30"
                error={fieldErrors.durationMinutes}
                required
              />
            </div>

            <Input
              label="Reminder days"
              name="reminderDays"
              type="number"
              min="0"
              value={formData.reminderDays}
              onChange={handleChange}
              placeholder="0"
              error={fieldErrors.reminderDays}
            />

            {error && (
              <div
                role="alert"
                className="rounded-lg bg-red-50 p-3 text-sm text-red-700"
              >
                {error}
              </div>
            )}

            <Button type="submit" isLoading={isSubmitting} className="w-full">
              Add service
            </Button>
          </form>
        </div>

        <div className="rounded-2xl bg-white p-8 shadow-sm">
          <h2 className="text-lg font-semibold tracking-tight">
            Active services
          </h2>

          {isLoadingList ? (
            <p className="mt-4 text-sm text-gray-600">Loading...</p>
          ) : services.length === 0 ? (
            <p className="mt-4 text-sm text-gray-600">
              No services added yet. Add your first one above!
            </p>
          ) : (
            <ul className="mt-4 divide-y divide-zinc-100">
              {services.map((service) => (
                <li
                  key={service.id}
                  className="flex items-start justify-between py-4"
                >
                  <div>
                    <p className="font-medium text-zinc-900">{service.name}</p>
                    <p className="mt-1 text-sm text-gray-600">
                      {formatPrice(service.price)} · {service.duration_minutes}{" "}
                      min
                    </p>
                    <p className="text-sm text-gray-500">
                      Reminder: {service.reminder_days}{" "}
                      {service.reminder_days === 1 ? "day" : "days"} before
                    </p>
                  </div>

                  <button
                    type="button"
                    onClick={() => handleDelete(service.id)}
                    disabled={deletingId === service.id}
                    className="rounded-lg p-2 text-zinc-500 transition-colors hover:bg-red-50 hover:text-red-700 disabled:opacity-60"
                    aria-label={`Delete ${service.name}`}
                  >
                    <svg
                      xmlns="http://www.w3.org/2000/svg"
                      fill="none"
                      viewBox="0 0 24 24"
                      strokeWidth={1.5}
                      stroke="currentColor"
                      className="h-5 w-5"
                      aria-hidden="true"
                    >
                      <path
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        d="M14.74 9l-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 01-2.244 2.077H8.084a2.25 2.25 0 01-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 00-3.478-.397M4.772 5.79H1.5M21 5.79h-3.272"
                      />
                    </svg>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </div>
  );
}
