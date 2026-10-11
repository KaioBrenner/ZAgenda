"use client";

import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { ApiError, connectWhatsApp } from "@/lib/api";

function qrImageSrc(base64: string): string {
  if (base64.startsWith("data:")) {
    return base64;
  }
  return `data:image/png;base64,${base64}`;
}

export default function WhatsAppPage() {
  const [isLoading, setIsLoading] = useState(false);
  const [qrCode, setQrCode] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleConnectWhatsApp = async (
    event: React.MouseEvent<HTMLButtonElement>,
  ) => {
    event.preventDefault();
    setError(null);
    setIsLoading(true);

    try {
      const tenantId = localStorage.getItem("zagenda.tenantId");
      if (!tenantId) {
        throw new Error(
          "Tenant not found. Please register your business first.",
        );
      }

      const response = await connectWhatsApp(tenantId);
      setQrCode(response.qr_code_base64);
    } catch (error) {
      if (error instanceof ApiError) {
        setError(error.message);
      } else if (error instanceof Error) {
        setError(error.message);
      } else {
        setError("An unexpected error occurred. Please try again.");
      }
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div>
      <h1 className="text-2xl font-semibold tracking-tight">
        Connect your WhatsApp
      </h1>
      <p className="mt-2 text-gray-600">
        Link your number to start receiving automatic bookings and sending
        reminders.
      </p>

      <div className="mt-8 max-w-md rounded-2xl bg-white p-8 shadow-sm">
        {qrCode ? (
          <div className="flex flex-col items-center text-center">
            <img
              src={qrImageSrc(qrCode)}
              alt="WhatsApp QR code"
              className="h-64 w-64 rounded-xl border object-contain"
            />
            <div className="mt-6 text-sm text-gray-600">
              <p className="font-medium text-black">Almost there</p>
              <p className="mt-1">
                Open WhatsApp on your phone, go to <strong>Linked Devices</strong>,
                and scan the code above.
              </p>
            </div>
            <Button
              onClick={handleConnectWhatsApp}
              isLoading={isLoading}
              className="mt-6"
            >
              Generate a new QR code
            </Button>
          </div>
        ) : (
          <div className="flex flex-col items-center text-center">
            <div className="flex h-16 w-16 items-center justify-center rounded-full bg-zinc-100">
              <svg
                xmlns="http://www.w3.org/2000/svg"
                fill="none"
                viewBox="0 0 24 24"
                strokeWidth={1.5}
                stroke="currentColor"
                className="h-8 w-8 text-zinc-700"
                aria-hidden="true"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  d="M7.5 8.25h9m-9 3h9m-9 3h9m-9 3h9M4.5 19.5h15a2.25 2.25 0 0 0 2.25-2.25V6.75A2.25 2.25 0 0 0 19.5 4.5h-15a2.25 2.25 0 0 0-2.25 2.25v10.5A2.25 2.25 0 0 0 4.5 19.5Z"
                />
              </svg>
            </div>
            <h2 className="mt-5 text-lg font-semibold tracking-tight text-black">
              Link your WhatsApp number
            </h2>
            <p className="mt-2 text-sm text-gray-600">
              Connect once and start automating bookings and reminders for your
              customers.
            </p>

            {error && (
              <div
                role="alert"
                className="mt-6 w-full rounded-lg bg-red-50 p-3 text-sm text-red-700"
              >
                {error}
              </div>
            )}

            <Button
              onClick={handleConnectWhatsApp}
              isLoading={isLoading}
              className="mt-6 w-full"
            >
              Connect WhatsApp
            </Button>
          </div>
        )}
      </div>
    </div>
  );
}
