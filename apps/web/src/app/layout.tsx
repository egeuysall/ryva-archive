import type { Metadata } from 'next';
import { Providers } from '@/lib/providers';
import { fontSans, fontMono, fontSerif } from '@/lib/fonts';
import '@/styles/globals.css';

export const metadata: Metadata = {
  title: 'Ryva',
  description: 'Modern SaaS platform',
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className={`${fontSans.variable} ${fontMono.variable} ${fontSerif.variable}`}>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
