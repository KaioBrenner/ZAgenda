"use client";

import { useEffect, useState } from "react";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Input";
import {
  ApiError,
  createProfessional,
  deleteProfessional,
  listProfessionals,
  type Professional,
} from "@/lib/api";
import { getStoredTenantId } from "@/lib/auth";

function formatHour(value: string): string {
  return value.slice(0, 5);
}

function formatHoursWindow(
  start: string,
  end: string,
): string | null {
  if (!start || !end) {
    return null;
  }
  return `${formatHour(start)} – ${formatHour(end)}`;
}

export default function ProfessionalsPage() {
  const [professionals, setProfessionals] = useState<Professional[]>([]);
  const [isLoadingList, setIsLoadingList] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  const [formData, setFormData] = useState({
    name: "",
    workStart: "",
    workEnd: "",
    pauseStart: "",
    pauseEnd: "",
  });

  useEffect(() => {
    async function loadProfessionals() {
      try {
        const tenantId = getStoredTenantId();
        const data = await listProfessionals(tenantId);
        setProfessionals(data);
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

    void loadProfessionals();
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

  const validateForm = (): boolean => {
    const errors: Record<string, string> = {};

    if (!formData.name.trim()) {
      errors.name = "Name is required.";
    }

    if (!formData.workStart || !formData.workEnd) {
      if (!formData.workStart) errors.workStart = "Work start time is required.";
      if (!formData.workEnd) errors.workEnd = "Work end time is required.";
    } else if (formData.workStart >= formData.workEnd) {
      errors.workEnd = "Work end time must be after start time.";
    }

    const hasPauseStart = Boolean(formData.pauseStart);
    const hasPauseEnd = Boolean(formData.pauseEnd);
    if (hasPauseStart !== hasPauseEnd) {
      if (!hasPauseStart) errors.pauseStart = "Both pause times are required.";
      if (!hasPauseEnd) errors.pauseEnd = "Both pause times are required.";
    } else if (hasPauseStart && hasPauseEnd && formData.pauseStart >= formData.pauseEnd) {
      errors.pauseEnd = "Pause end time must be after start time.";
    }

    setFieldErrors(errors);
    return Object.keys(errors).length === 0;
  };

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError(null);

    if (!validateForm()) {
      return;
    }

    setIsSubmitting(true);

    try {
      const tenantId = getStoredTenantId();
      const input = {
        name: formData.name.trim(),
        working_hours: {
          start: formatHour(formData.workStart),
          end: formatHour(formData.workEnd),
        },
        ...(formData.pauseStart && formData.pauseEnd
          ? {
              pause_hours: {
                start: formatHour(formData.pauseStart),
                end: formatHour(formData.pauseEnd),
              },
            }
          : {}),
      };

      const created = await createProfessional(tenantId, input);
      setProfessionals((previous) => [...previous, created]);
      setFormData({
        name: "",
        workStart: "",
        workEnd: "",
        pauseStart: "",
        pauseEnd: "",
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
      await deleteProfessional(tenantId, id);
      setProfessionals((previous) => previous.filter((item) => item.id !== id));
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
      <h1 className="text-2xl font-semibold tracking-tight">Professionals</h1>
      <p className="mt-2 text-gray-600">
        Add the people who provide services in your business.
      </p>

      <div className="mt-8 grid grid-cols-1 gap-8 lg:grid-cols-2 lg:items-start">
        <div className="rounded-2xl bg-white p-8 shadow-sm">
          <h2 className="text-lg font-semibold tracking-tight">
            Add a professional
          </h2>
          <p className="mt-1 text-sm text-gray-600">
            Fill in their name and working hours.
          </p>

          <form onSubmit={handleSubmit} className="mt-6 flex flex-col gap-5">
            <Input
              label="Name"
              name="name"
              type="text"
              value={formData.name}
              onChange={handleChange}
              placeholder="e.g. Ana Silva"
              error={fieldErrors.name}
              required
            />

            <div className="grid grid-cols-2 gap-4">
              <Input
                label="Work start"
                name="workStart"
                type="time"
                value={formData.workStart}
                onChange={handleChange}
                error={fieldErrors.workStart}
                required
              />
              <Input
                label="Work end"
                name="workEnd"
                type="time"
                value={formData.workEnd}
                onChange={handleChange}
                error={fieldErrors.workEnd}
                required
              />
            </div>

            <div className="grid grid-cols-2 gap-4">
              <Input
                label="Pause start"
                name="pauseStart"
                type="time"
                value={formData.pauseStart}
                onChange={handleChange}
                error={fieldErrors.pauseStart}
              />
              <Input
                label="Pause end"
                name="pauseEnd"
                type="time"
                value={formData.pauseEnd}
                onChange={handleChange}
                error={fieldErrors.pauseEnd}
              />
            </div>

            {error && (
              <div
                role="alert"
                className="rounded-lg bg-red-50 p-3 text-sm text-red-700"
              >
                {error}
              </div>
            )}

            <Button type="submit" isLoading={isSubmitting} className="w-full">
              Add professional
            </Button>
          </form>
        </div>

        <div className="rounded-2xl bg-white p-8 shadow-sm">
          <h2 className="text-lg font-semibold tracking-tight">
            Your professionals
          </h2>

          {isLoadingList ? (
            <p className="mt-4 text-sm text-gray-600">Loading...</p>
          ) : professionals.length === 0 ? (
            <p className="mt-4 text-sm text-gray-600">
              No professionals added yet. Add your first one above!
            </p>
          ) : (
            <ul className="mt-4 divide-y divide-zinc-100">
              {professionals.map((professional) => (
                <li
                  key={professional.id}
                  className="flex items-start justify-between py-4"
                >
                  <div>
                    <p className="font-medium text-zinc-900">
                      {professional.name}
                    </p>
                    <p className="mt-1 text-sm text-gray-600">
                      {formatHoursWindow(
                        professional.working_hours?.start ?? "",
                        professional.working_hours?.end ?? "",
                      ) ?? "No working hours"}
                    </p>
                    <p className="text-sm text-gray-500">
                      {professional.pause_hours
                        ? formatHoursWindow(
                            professional.pause_hours.start,
                            professional.pause_hours.end,
                          )
                        : "No pause"}
                    </p>
                  </div>

                  <button
                    type="button"
                    onClick={() => handleDelete(professional.id)}
                    disabled={deletingId === professional.id}
                    className="rounded-lg p-2 text-zinc-500 transition-colors hover:bg-red-50 hover:text-red-700 disabled:opacity-60"
                    aria-label={`Delete ${professional.name}`}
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
