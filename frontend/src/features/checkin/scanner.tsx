"use client";

import { Camera } from "lucide-react";
import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";

type State = "off" | "starting" | "on" | "refused" | "missing" | "insecure";

/** The same code is ignored while it stays in front of the camera, and a little longer. */
const again = 3000;

/** Reads QR codes with the camera and calls onCode once for each code shown. */
export function Scanner({ onCode }: { onCode: (code: string) => void }) {
  const t = useTranslations("check_in");
  const video = useRef<HTMLVideoElement>(null);
  const report = useRef(onCode);
  const [state, setState] = useState<State>("off");
  const active = state === "starting" || state === "on";

  useEffect(() => {
    report.current = onCode;
  });

  useEffect(() => {
    if (!active) return;
    let stopped = false;
    let stream: MediaStream | undefined;
    let timer: ReturnType<typeof setTimeout>;

    (async () => {
      const [{ default: jsQR }, camera] = await Promise.all([
        import("jsqr"),
        navigator.mediaDevices.getUserMedia({ video: { facingMode: "environment", width: { ideal: 1280 } } }),
      ]);
      stream = camera;
      const view = video.current;
      if (stopped || !view) return camera.getTracks().forEach((track) => track.stop());
      view.srcObject = camera;
      await view.play();
      setState("on");

      const canvas = document.createElement("canvas");
      const pen = canvas.getContext("2d", { willReadFrequently: true })!;
      let last = { code: "", seen: 0 };
      const look = () => {
        if (stopped) return;
        const scale = Math.min(1, 640 / Math.max(view.videoWidth, view.videoHeight));
        canvas.width = Math.round(view.videoWidth * scale);
        canvas.height = Math.round(view.videoHeight * scale);
        if (canvas.width && canvas.height) {
          pen.drawImage(view, 0, 0, canvas.width, canvas.height);
          const { data, width, height } = pen.getImageData(0, 0, canvas.width, canvas.height);
          const code = jsQR(data, width, height, { inversionAttempts: "dontInvert" })?.data;
          const now = Date.now();
          if (code) {
            const isNew = code !== last.code || now - last.seen > again;
            last = { code, seen: now };
            if (isNew) report.current(code);
          }
        }
        timer = setTimeout(look, 120);
      };
      look();
    })().catch((error: unknown) => {
      if (stopped) return;
      stream?.getTracks().forEach((track) => track.stop());
      setState(error instanceof DOMException && error.name === "NotAllowedError" ? "refused" : "missing");
    });

    return () => {
      stopped = true;
      clearTimeout(timer);
      stream?.getTracks().forEach((track) => track.stop());
    };
    // "starting" and "on" are the same run of the camera.
  }, [active]);

  // Browsers only give the camera to pages served over HTTPS, or from this computer.
  const start = () => setState(navigator.mediaDevices ? "starting" : "insecure");
  if (!active) {
    return (
      <div className="grid justify-items-start gap-4">
        {state !== "off" && <Alert tone="danger">{t(`camera_${state as "refused"}`)}</Alert>}
        <Button onClick={start} className="h-14 px-7 text-lg">
          <Camera aria-hidden className="size-6" />
          {t("start")}
        </Button>
      </div>
    );
  }
  return (
    <div>
      <div className="relative aspect-square w-full overflow-hidden rounded-lg bg-ink sm:aspect-4/3">
        <video ref={video} muted playsInline aria-label={t("camera")} className="size-full object-cover" />
        <div aria-hidden className="absolute inset-0 m-auto aspect-square h-3/5 rounded-2xl border-4 border-white/85" />
      </div>
      <div className="mt-3 flex items-center justify-between gap-4">
        <p className="text-muted">{t("aim")}</p>
        <Button variant="secondary" size="sm" onClick={() => setState("off")}>
          {t("stop")}
        </Button>
      </div>
    </div>
  );
}
