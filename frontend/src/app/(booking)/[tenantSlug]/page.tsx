"use client";

import { useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { useParams } from "next/navigation";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Input";
import {
  ApiError,
  createAppointment,
  getAvailableSlots,
  getTenantBySlug,
  listProfessionals,
  listServices,
  type Professional,
  type Service,
  type Tenant,
} from "@/lib/api";

function formatPrice(cents: number): string {
  return new Intl.NumberFormat("pt-BR", {
    style: "currency",
    currency: "BRL",
  }).format(cents / 100);
}

function todayDateString(): string {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function formatDateLabel(dateString: string): string {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(dateString)) {
    return "";
  }
  const [year, month, day] = dateString.split("-").map(Number);
  const date = new Date(year, month - 1, day);
  return date.toLocaleDateString("pt-BR", {
    day: "numeric",
    month: "long",
    year: "numeric",
  });
}

function useIsClient() {
  return useSyncExternalStore(
    () => () => {},
    () => true,
    () => false,
  );
}

export default function BookingPage() {
  const params = useParams<{ tenantSlug: string }>();
  const tenantSlug = params?.tenantSlug;

  const [currentStep, setCurrentStep] = useState(1);
  const [tenant, setTenant] = useState<Tenant | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [services, setServices] = useState<Service[]>([]);
  const [professionals, setProfessionals] = useState<Professional[]>([]);
  const [selectedService, setSelectedService] = useState<Service | null>(null);
  const [selectedProfessional, setSelectedProfessional] =
    useState<Professional | null>(null);
  const [selectedDate, setSelectedDate] = useState<string>("");
  const [selectedTime, setSelectedTime] = useState<string | null>(null);
  const [availableSlots, setAvailableSlots] = useState<string[]>([]);
  const isClient = useIsClient();
  const [isFetchingSlots, setIsFetchingSlots] = useState(false);
  const [customerForm, setCustomerForm] = useState({ name: "", phone: "" });

  const [isLoadingServices, setIsLoadingServices] = useState(false);
  const [isLoadingProfessionals, setIsLoadingProfessionals] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isSuccess, setIsSuccess] = useState(false);
  const [stepError, setStepError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  const slugIsValid = typeof tenantSlug === "string" && tenantSlug.length > 0;

  const effectiveDate = selectedDate || (isClient ? todayDateString() : "");

  useEffect(() => {
    if (!slugIsValid) {
      return;
    }

    let cancelled = false;

    async function loadTenant() {
      try {
        const data = await getTenantBySlug(tenantSlug);
        if (!cancelled) {
          setTenant(data);
        }
      } catch (err) {
        if (cancelled) return;

        if (err instanceof ApiError && err.status === 404) {
          setError("Store not found");
        } else if (err instanceof ApiError) {
          setError(err.message);
        } else if (err instanceof Error) {
          setError(err.message);
        } else {
          setError("Unable to load the store. Please try again.");
        }
      } finally {
        if (!cancelled) {
          setIsLoading(false);
        }
      }
    }

    void loadTenant();

    return () => {
      cancelled = true;
    };
  }, [tenantSlug, slugIsValid]);

  useEffect(() => {
    if (!tenant) {
      return;
    }

    let cancelled = false;

    async function loadServices() {
      setIsLoadingServices(true);
      setStepError(null);
      try {
        const data = await listServices(tenant.id);
        if (!cancelled) {
          setServices(data);
        }
      } catch (err) {
        if (cancelled) return;
        if (err instanceof ApiError) {
          setStepError(err.message);
        } else if (err instanceof Error) {
          setStepError(err.message);
        } else {
          setStepError("Unable to load services. Please try again.");
        }
      } finally {
        if (!cancelled) {
          setIsLoadingServices(false);
        }
      }
    }

    void loadServices();

    return () => {
      cancelled = true;
    };
  }, [tenant]);

  useEffect(() => {
    if (currentStep !== 2 || !tenant) {
      return;
    }

    let cancelled = false;

    async function loadProfessionals() {
      setIsLoadingProfessionals(true);
      setStepError(null);
      try {
        const data = await listProfessionals(tenant.id);
        if (!cancelled) {
          setProfessionals(data);
        }
      } catch (err) {
        if (cancelled) return;
        if (err instanceof ApiError) {
          setStepError(err.message);
        } else if (err instanceof Error) {
          setStepError(err.message);
        } else {
          setStepError("Unable to load professionals. Please try again.");
        }
      } finally {
        if (!cancelled) {
          setIsLoadingProfessionals(false);
        }
      }
    }

    void loadProfessionals();

    return () => {
      cancelled = true;
    };
  }, [currentStep, tenant]);

  useEffect(() => {
    if (
      currentStep !== 3 ||
      !tenant ||
      !selectedProfessional ||
      !selectedService
    ) {
      return;
    }

    let cancelled = false;

    async function loadSlots() {
      setIsFetchingSlots(true);
      setStepError(null);
      try {
        const data = await getAvailableSlots(
          tenant.id,
          selectedProfessional.id,
          effectiveDate,
          selectedService.id,
        );
        if (!cancelled) {
          setAvailableSlots(data.available_slots);
        }
      } catch (err) {
        if (cancelled) return;
        if (err instanceof ApiError) {
          setStepError(err.message);
        } else if (err instanceof Error) {
          setStepError(err.message);
        } else {
          setStepError("Unable to load available times. Please try again.");
        }
      } finally {
        if (!cancelled) {
          setIsFetchingSlots(false);
        }
      }
    }

    void loadSlots();

    return () => {
      cancelled = true;
    };
  }, [currentStep, tenant, selectedProfessional, selectedService, effectiveDate]);

  const selectedDateLabel = useMemo(
    () => formatDateLabel(effectiveDate),
    [effectiveDate],
  );

  if (!isClient) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-zinc-200">
        <div
          className="max-w-md rounded-2xl bg-white p-8 text-center shadow-xl"
          role="status"
          aria-live="polite"
        >
          <h1 className="text-lg font-semibold text-zinc-900">Loading store…</h1>
        </div>
      </div>
    );
  }

  if (!slugIsValid) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-zinc-200 px-6">
        <div
          className="w-full max-w-md rounded-2xl bg-white p-8 text-center shadow-xl"
          role="alert"
        >
          <h1 className="text-xl font-semibold text-zinc-900">Store not found</h1>
          <p className="mt-2 text-sm text-zinc-600">
            We couldn&apos;t find the store you&apos;re looking for. Please check the
            link and try again.
          </p>
        </div>
      </div>
    );
  }

  if (isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-zinc-200">
        <div
          className="max-w-md rounded-2xl bg-white p-8 text-center shadow-xl"
          role="status"
          aria-live="polite"
        >
          <h1 className="text-lg font-semibold text-zinc-900">Loading store…</h1>
        </div>
      </div>
    );
  }

  if (error || !tenant) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-zinc-200 px-6">
        <div
          className="w-full max-w-md rounded-2xl bg-white p-8 text-center shadow-xl"
          role="alert"
        >
          <h1 className="text-xl font-semibold text-zinc-900">
            {error ?? "Store not found"}
          </h1>
          <p className="mt-2 text-sm text-zinc-600">
            We couldn&apos;t find the store you&apos;re looking for. Please check the
            link and try again.
          </p>
        </div>
      </div>
    );
  }

  function handleSelectService(service: Service) {
    setSelectedService(service);
    setSelectedProfessional(null);
    setSelectedTime(null);
    setAvailableSlots([]);
    setStepError(null);
    setCurrentStep(2);
  }

  function handleSelectProfessional(professional: Professional) {
    setSelectedProfessional(professional);
    setSelectedTime(null);
    setAvailableSlots([]);
    setStepError(null);
    setCurrentStep(3);
  }

  function handleDateChange(date: string) {
    setSelectedDate(date);
    setSelectedTime(null);
    setAvailableSlots([]);
    setStepError(null);
  }

  function handleSelectTime(time: string) {
    setSelectedTime(time);
    setStepError(null);
    setCurrentStep(4);
  }

  function handleCustomerChange(event: React.ChangeEvent<HTMLInputElement>) {
    const { name, value } = event.target;
    setCustomerForm((previous) => ({ ...previous, [name]: value }));
    setFieldErrors((previous) => {
      const next = { ...previous };
      delete next[name];
      return next;
    });
  }

  function validateCustomerForm(): boolean {
    const errors: Record<string, string> = {};
    if (!customerForm.name.trim()) {
      errors.name = "Please enter your name.";
    }
    if (!customerForm.phone.trim()) {
      errors.phone = "Please enter your WhatsApp number.";
    }
    setFieldErrors(errors);
    return Object.keys(errors).length === 0;
  }

  async function handleConfirm(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setStepError(null);

    if (
      !tenant ||
      !selectedService ||
      !selectedProfessional ||
      !selectedTime ||
      !validateCustomerForm()
    ) {
      return;
    }

    setIsSubmitting(true);

    try {
      await createAppointment({
        tenant_id: tenant.id,
        professional_id: selectedProfessional.id,
        service_id: selectedService.id,
        customer_name: customerForm.name.trim(),
        customer_phone: customerForm.phone.trim(),
        start_time: `${effectiveDate}T${selectedTime}:00`,
      });
      setIsSuccess(true);
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        setStepError(
          "That time was just taken. Go back and pick another one.",
        );
      } else if (err instanceof ApiError) {
        setStepError(err.message);
      } else if (err instanceof Error) {
        setStepError(err.message);
      } else {
        setStepError("Unable to confirm the booking. Please try again.");
      }
    } finally {
      setIsSubmitting(false);
    }
  }

  function renderBackButton() {
    if (isSuccess || currentStep === 1) {
      return null;
    }
    return (
      <button
        type="button"
        onClick={() => setCurrentStep((previous) => previous - 1)}
        className="absolute left-4 top-1/2 -translate-y-1/2 flex min-h-11 items-center text-sm font-medium text-zinc-700 hover:text-zinc-900"
        aria-label="Go back"
      >
        ← Back
      </button>
    );
  }

  function renderStep() {
    if (isSuccess) {
      return (
        <div className="flex flex-col items-center gap-4 py-6 text-center">
          <div className="flex h-16 w-16 items-center justify-center rounded-full bg-green-100 text-3xl text-green-600">
            ✓
          </div>
          <h2 className="text-xl font-semibold text-zinc-900">
            Booking Confirmed!
          </h2>
          <p className="text-sm text-zinc-600">
            You will receive a WhatsApp message shortly.
          </p>
        </div>
      );
    }

    switch (currentStep) {
      case 1:
        return renderServiceStep();
      case 2:
        return renderProfessionalStep();
      case 3:
        return renderDateTimeStep();
      case 4:
        return renderConfirmationStep();
      default:
        return renderServiceStep();
    }
  }

  function renderServiceStep() {
    return (
      <div className="flex flex-col gap-5 text-left">
        <h2 className="text-lg font-semibold text-zinc-900">Choose a service</h2>
        {isLoadingServices ? (
          <p className="py-8 text-center text-sm text-zinc-500">Loading…</p>
        ) : services.length === 0 ? (
          <p className="py-8 text-center text-sm text-zinc-500">
            No services available.
          </p>
        ) : (
          <div className="flex flex-col gap-3">
            {services.map((service) => (
              <button
                key={service.id}
                type="button"
                onClick={() => handleSelectService(service)}
                className="flex min-h-14 flex-col gap-1 rounded-xl border border-zinc-200 bg-white p-4 text-left transition-colors hover:border-blue-500 focus:border-blue-500 focus:outline-none"
              >
                <span className="font-medium text-zinc-900">{service.name}</span>
                <span className="text-sm text-zinc-600">
                  {service.duration_minutes} min · {formatPrice(service.price)}
                </span>
              </button>
            ))}
          </div>
        )}
      </div>
    );
  }

  function renderProfessionalStep() {
    return (
      <div className="flex flex-col gap-5 text-left">
        <h2 className="text-lg font-semibold text-zinc-900">
          Choose a professional
        </h2>
        {isLoadingProfessionals ? (
          <p className="py-8 text-center text-sm text-zinc-500">Loading…</p>
        ) : professionals.length === 0 ? (
          <p className="py-8 text-center text-sm text-zinc-500">
            No professionals available.
          </p>
        ) : (
          <div className="flex flex-col gap-3">
            {professionals.map((professional) => (
              <button
                key={professional.id}
                type="button"
                onClick={() => handleSelectProfessional(professional)}
                className="flex min-h-14 items-center rounded-xl border border-zinc-200 bg-white p-4 text-left transition-colors hover:border-blue-500 focus:border-blue-500 focus:outline-none"
              >
                <span className="font-medium text-zinc-900">
                  {professional.name}
                </span>
              </button>
            ))}
          </div>
        )}
      </div>
    );
  }

  function renderDateTimeStep() {
    return (
      <div className="flex flex-col gap-5 text-left">
        <h2 className="text-lg font-semibold text-zinc-900">
          Select date and time
        </h2>
        <div>
          <label htmlFor="booking-date" className="sr-only">
            Date
          </label>
          <input
            id="booking-date"
            type="date"
            min={todayDateString()}
            value={effectiveDate}
            onChange={(event) => handleDateChange(event.target.value)}
            className="min-h-11 w-full rounded-lg border border-zinc-200 bg-white px-4 py-2.5 text-sm text-zinc-900 focus:border-zinc-900 focus:outline-none focus:ring-1 focus:ring-zinc-900"
          />
        </div>
        <div className="text-sm font-medium text-zinc-700">
          {selectedDateLabel}
        </div>
        {isFetchingSlots ? (
          <p className="py-4 text-center text-sm text-zinc-500">
            Loading available times…
          </p>
        ) : availableSlots.length === 0 ? (
          <p className="py-4 text-center text-sm text-zinc-500">
            No slots available on this date.
          </p>
        ) : (
          <div className="grid grid-cols-3 gap-3">
            {availableSlots.map((slot) => (
              <button
                key={slot}
                type="button"
                onClick={() => handleSelectTime(slot)}
                className="flex min-h-11 items-center justify-center rounded-lg border border-zinc-200 bg-white text-sm font-medium text-zinc-900 transition-colors hover:border-blue-500 hover:text-blue-600 focus:border-blue-500 focus:outline-none"
              >
                {slot}
              </button>
            ))}
          </div>
        )}
      </div>
    );
  }

  function renderConfirmationStep() {
    return (
      <form onSubmit={handleConfirm} className="flex flex-col gap-5 text-left">
        <h2 className="text-lg font-semibold text-zinc-900">Confirm booking</h2>
        <div className="rounded-xl bg-zinc-50 p-4 text-sm text-zinc-700">
          <p>
            <span className="font-medium">Service:</span> {selectedService?.name}
          </p>
          <p>
            <span className="font-medium">Professional:</span>{" "}
            {selectedProfessional?.name}
          </p>
          <p>
            <span className="font-medium">Date:</span> {selectedDateLabel}
          </p>
          <p>
            <span className="font-medium">Time:</span> {selectedTime}
          </p>
          <p className="mt-2 text-base font-semibold text-zinc-900">
            Total: {selectedService ? formatPrice(selectedService.price) : "—"}
          </p>
        </div>
        <Input
          label="Your Name"
          name="name"
          type="text"
          autoComplete="name"
          placeholder="Maria Silva"
          value={customerForm.name}
          onChange={handleCustomerChange}
          error={fieldErrors.name}
          required
          className="min-h-11"
        />
        <Input
          label="WhatsApp Number"
          name="phone"
          type="tel"
          autoComplete="tel"
          placeholder="11999999999"
          value={customerForm.phone}
          onChange={handleCustomerChange}
          error={fieldErrors.phone}
          required
          className="min-h-11"
        />
        <Button
          type="submit"
          isLoading={isSubmitting}
          className="mt-2 w-full min-h-12"
        >
          Confirm Booking
        </Button>
      </form>
    );
  }

  return (
    <div className="max-w-md mx-auto min-h-screen bg-gray-50 shadow-xl relative">
      <header className="relative flex min-h-16 items-center justify-center border-b border-gray-200 bg-white px-6 py-5">
        {renderBackButton()}
        <h1 className="text-center text-xl font-bold tracking-tight text-zinc-900">
          {tenant.name}
        </h1>
      </header>

      <main className="px-5 py-6">
        {stepError && (
          <div
            className="mb-4 rounded-xl bg-red-50 p-4 text-sm text-red-700"
            role="alert"
          >
            {stepError}
          </div>
        )}
        <section
          aria-label="Booking step"
          className="rounded-2xl bg-white p-6 text-base font-medium text-zinc-700 shadow-sm"
        >
          {renderStep()}
        </section>
      </main>
    </div>
  );
}
