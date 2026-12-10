import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";

const geistSans = Geist({ variable: "--font-sans", subsets: ["latin"] });
const geistMono = Geist_Mono({ variable: "--font-geist-mono", subsets: ["latin"] });

export const metadata: Metadata = {
  title: "Open SSC Dashboard",
  description: "Manage the products Open SSC kiosks sell",
};

// Follow the OS light/dark setting. Runs before paint so there is no flash.
const themeScript = `(() => {
  const mq = window.matchMedia("(prefers-color-scheme: dark)");
  const apply = () => document.documentElement.classList.toggle("dark", mq.matches);
  apply();
  mq.addEventListener("change", apply);
})();`;

// `wails3 dev` serves the page from wails://localhost:<port>. Next's dev
// client picks wss:// for its hot-reload socket whenever the page isn't on
// http:, the plain-HTTP dev server can't answer that, and the app never
// renders. Downgrade that socket to ws://. Dev only; production has no socket.
const wailsDevSocketScript = `if (location.protocol === "wails:") {
  const NativeWebSocket = window.WebSocket;
  window.WebSocket = class extends NativeWebSocket {
    constructor(url, protocols) {
      super(String(url).replace(/^wss:/, "ws:"), protocols);
    }
  };
}`;

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      suppressHydrationWarning
      className={`${geistSans.variable} ${geistMono.variable} h-full antialiased`}
    >
      <head>
        {process.env.NODE_ENV === "development" && (
          <script dangerouslySetInnerHTML={{ __html: wailsDevSocketScript }} />
        )}
        <script dangerouslySetInnerHTML={{ __html: themeScript }} />
      </head>
      <body className="min-h-full flex flex-col">{children}</body>
    </html>
  );
}
