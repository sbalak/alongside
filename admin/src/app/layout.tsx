import type { Metadata } from 'next';
import Link from 'next/link';

import { EnvBanner } from '@/components/EnvBanner';

import './globals.css';

export const metadata: Metadata = {
  title: 'With Me · Catalogue',
  description: 'Local topic catalogue dashboard for The World with Me',
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <body>
        <EnvBanner />
        <nav>
          <span className="brand">With Me · Catalogue</span>
          <Link href="/">Overview</Link>
          <Link href="/topics">Topics</Link>
          <Link href="/generate">Generate</Link>
          <Link href="/runs">Runs</Link>
        </nav>
        <main>{children}</main>
      </body>
    </html>
  );
}
