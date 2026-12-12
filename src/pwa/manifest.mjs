export function manifestResponse(request) {
  if (!['GET', 'HEAD'].includes(request.method)) return new Response(null, { status: 405 });
  const body = { name: 'きっぷナビ', short_name: 'きっぷナビ', lang: 'ja', id: '/', start_url: '/',
    scope: '/', display: 'standalone', theme_color: '#155dfc', background_color: '#f8fafc',
    icons: [192, 512].map(size => ({ src: `/icons/icon-${size}.png`, sizes: `${size}x${size}`, type: 'image/png', purpose: 'any' })) };
  return new Response(request.method === 'HEAD' ? null : JSON.stringify(body), {
    headers: { 'Content-Type': 'application/manifest+json; charset=utf-8', 'Cache-Control': 'no-cache', 'X-Content-Type-Options': 'nosniff' },
  });
}
