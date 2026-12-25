export type TicketImage = { rtl: boolean; title: string; lines: string[]; holder: string; type: string; reference: string; qr: string };

/** Draws a ticket as a picture that can be kept on a phone or printed. */
export async function ticketImage(ticket: TicketImage): Promise<Blob> {
  const qr = new Image();
  qr.src = ticket.qr;
  await Promise.all([qr.decode(), document.fonts.ready]);

  const width = 900;
  const margin = 70;
  const canvas = document.createElement("canvas");
  const pen = canvas.getContext("2d")!;
  const family = getComputedStyle(document.body).fontFamily;
  const font = (size: number, weight = 400) => `${weight} ${size}px ${family}`;

  const wrap = (text: string) => {
    const lines: string[] = [];
    let line = "";
    for (const word of text.split(/\s+/)) {
      const longer = line ? `${line} ${word}` : word;
      if (line && pen.measureText(longer).width > width - 2 * margin) {
        lines.push(line);
        line = word;
      } else line = longer;
    }
    return [...lines, line];
  };
  pen.font = font(48, 600);
  const title = wrap(ticket.title);
  pen.font = font(28);
  const facts = ticket.lines.filter(Boolean).flatMap(wrap);

  const head = 70 + title.length * 62 + 20 + facts.length * 42 + 50;
  canvas.width = width;
  canvas.height = head + 60 + 520 + 230;
  pen.fillStyle = "#ffffff";
  pen.fillRect(0, 0, canvas.width, canvas.height);
  pen.fillStyle = "#0b57a4";
  pen.fillRect(0, 0, width, head);

  pen.direction = ticket.rtl ? "rtl" : "ltr";
  pen.textAlign = "start";
  const x = ticket.rtl ? width - margin : margin;
  let y = 110;
  pen.fillStyle = "#ffffff";
  pen.font = font(48, 600);
  for (const line of title) {
    pen.fillText(line, x, y);
    y += 62;
  }
  y += 14;
  pen.font = font(28);
  for (const line of facts) {
    pen.fillText(line, x, y);
    y += 42;
  }

  pen.imageSmoothingEnabled = false; // sharp modules
  pen.drawImage(qr, (width - 520) / 2, head + 60, 520, 520);
  pen.textAlign = "center";
  pen.fillStyle = "#10243e";
  y = head + 60 + 520 + 60;
  pen.font = font(40, 600);
  pen.fillText(ticket.holder, width / 2, y, width - 2 * margin);
  pen.font = font(28);
  pen.fillText(ticket.type, width / 2, y + 50, width - 2 * margin);
  pen.fillStyle = "#4d6078";
  pen.fillText(ticket.reference, width / 2, y + 100);

  return new Promise((resolve, reject) =>
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("the picture could not be made"))), "image/png"),
  );
}

export function download(blob: Blob, name: string) {
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 10_000);
}
