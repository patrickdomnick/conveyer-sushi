const CACHE_NAME = 'conveyor-sushi-v3';
const CORE_PRECACHE_URLS = [
  './',
  './index.html',
  './manifest.webmanifest',
  './levels.json',
  './icon.svg',
  './apple-touch-icon.png',
  './icon-512.png',
  './game.wasm',
];

async function precacheAtomicBundle() {
  const cache = await caches.open(CACHE_NAME);
  const urls = new Set(CORE_PRECACHE_URLS);

  try {
    const htmlRes = await fetch(new Request('./index.html', { cache: 'no-cache' }));
    if (htmlRes.ok) {
      const htmlText = await htmlRes.clone().text();
      await cache.put('./index.html', htmlRes.clone());
      await cache.put('./', htmlRes);

      const assetRe = /(?:src|href)=["'](\.\/assets\/[^"']+)["']/g;
      let m;
      while ((m = assetRe.exec(htmlText)) !== null) {
        urls.add(m[1]);
      }
    }
  } catch {
    // Offline fallback
  }

  urls.delete('./');
  urls.delete('./index.html');

  await Promise.all(
    Array.from(urls).map(async (url) => {
      try {
        const res = await fetch(new Request(url, { cache: 'no-cache' }));
        if (res.ok) {
          await cache.put(url, res);
        }
      } catch {
        // Non-fatal
      }
    }),
  );
}

self.addEventListener('install', (event) => {
  event.waitUntil(precacheAtomicBundle());
});

self.addEventListener('message', (event) => {
  if (event.data && event.data.type === 'SKIP_WAITING') {
    self.skipWaiting();
  }
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    (async () => {
      const keys = await caches.keys();
      await Promise.all(keys.filter((k) => k !== CACHE_NAME).map((k) => caches.delete(k)));
      await self.clients.claim();
    })(),
  );
});

self.addEventListener('fetch', (event) => {
  if (event.request.method !== 'GET') return;

  const url = new URL(event.request.url);
  if (url.origin !== self.location.origin) return;

  if (url.pathname.endsWith('/version.json') || url.pathname === '/version.json') {
    event.respondWith(fetch(event.request, { cache: 'no-store' }));
    return;
  }

  if (url.pathname.includes('/assets/')) {
    event.respondWith(
      caches.open(CACHE_NAME).then(async (cache) => {
        const cached = await cache.match(event.request);
        if (cached) return cached;
        const fresh = await fetch(event.request);
        if (fresh.ok) {
          cache.put(event.request, fresh.clone());
        }
        return fresh;
      }),
    );
    return;
  }

  const isNav = event.request.mode === 'navigate';
  event.respondWith(
    caches.open(CACHE_NAME).then(async (cache) => {
      try {
        const fresh = await fetch(new Request(event.request, { cache: 'no-cache' }));
        if (fresh.ok) {
          cache.put(isNav ? './index.html' : event.request, fresh.clone());
        }
        return fresh;
      } catch {
        const cached = (await cache.match(event.request)) || (isNav ? await cache.match('./index.html') : undefined);
        if (cached) return cached;
        throw new Error('Offline and not cached');
      }
    }),
  );
});
