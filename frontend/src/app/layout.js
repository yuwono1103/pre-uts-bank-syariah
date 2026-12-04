import "./globals.css";

export const metadata = {
  title: "Bank Syariah — Manajemen Rekening (3-Tier Pre-UTS)",
  description: "Aplikasi 3-Tier Sistem Terdistribusi: Next.js + Go REST API + PostgreSQL",
};

export default function RootLayout({ children }) {
  return (
    <html lang="id">
      <body>{children}</body>
    </html>
  );
}
