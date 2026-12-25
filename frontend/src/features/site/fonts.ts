import { Amiri, Cairo } from "next/font/google";

// Extra typefaces of event pages, fetched by the browser only when a page uses them.
const amiri = Amiri({ weight: ["400", "700"], subsets: ["latin", "latin-ext", "arabic"], variable: "--font-amiri", preload: false });
const cairo = Cairo({ subsets: ["latin", "latin-ext", "arabic"], variable: "--font-cairo", preload: false });

export const siteFonts = `${amiri.variable} ${cairo.variable}`;
