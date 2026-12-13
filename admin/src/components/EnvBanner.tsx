'use client';

import { useEffect, useState } from 'react';

type Banner = { env: string; label: string; host: string; database: string; via?: string };

export function EnvBanner() {
  const [banner, setBanner] = useState<Banner | null>(null);

  useEffect(() => {
    void fetch('/api/env')
      .then((res) => res.json())
      .then((json: Banner) => setBanner(json))
      .catch(() => setBanner(null));
  }, []);

  if (!banner) {
    return null;
  }

  return (
    <div className={`env-banner env-${banner.env}`}>
      <strong>{banner.label}</strong>
      <span>
        {banner.host} / {banner.database}
        {banner.via ? ` · ${banner.via}` : ''}
      </span>
    </div>
  );
}
