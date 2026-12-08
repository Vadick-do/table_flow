import http from 'node:http';
import https from 'node:https';
import { createStaffAPI, isJSON, json } from './staff-api.mjs';
import { createTicketEvents } from './ticket-events.mjs';
import QRCode from 'qrcode';
import { readFile } from 'node:fs/promises';

const upstream = new URL(process.env.API_URL || 'http://127.0.0.1:5050');
const transport = upstream.protocol === 'https:' ? https : http;
const port = Number(process.env.PORT || 3000);
const host = process.env.HOST || '127.0.0.1';

const configuredPublicURL = process.env.PUBLIC_BASE_URL ? new URL(process.env.PUBLIC_BASE_URL) : null;
const ticketEvents = createTicketEvents(upstream);
const staff = createStaffAPI(upstream, configuredPublicURL?.protocol === 'https:', ticketEvents.changed);

const guestRoutes = [
  ['GET', /^\/api\/v1\/public\/restaurants\/[a-z0-9-]+\/info$/],
  ['POST', /^\/api\/v1\/queue\/join$/],
  ['GET', /^\/api\/v1\/queue\/status\/[a-f0-9]{64}$/i],
  ['POST', /^\/api\/v1\/queue\/[a-f0-9]{64}\/action$/i],
  ['GET', /^\/api\/v1\/queue\/push-key$/],
  ['PUT', /^\/api\/v1\/queue\/[a-f0-9]{64}\/push$/i],
];

function qrOrigin(request) {
  try {
    const url = configuredPublicURL ?? new URL('http://' + request.headers.host);
    if (!['http:', 'https:'].includes(url.protocol)) return null;
    const host = url.hostname.replace(/\.$/, '');
    if (['localhost', '0.0.0.0', '[::1]', '[::]'].includes(host) || host.startsWith('127.')) return null;
    return url.origin;
  } catch {
    return null;
  }
}

async function serveQR(request, response, slug) {
  const origin = qrOrigin(request);
  if (!origin) {
    response.writeHead(422).end();
    return;
  }
  try {
    const image = await QRCode.toBuffer(new URL('/r/' + slug, origin).href, {
      width: 512,
      margin: 4,
      errorCorrectionLevel: 'M',
      color: { dark: '#172620ff', light: '#f6f7f1ff' },
    });
    response.writeHead(200, {
      'Content-Type': 'image/png',
      'Content-Disposition': 'inline; filename="tableflow-' + slug + '.png"',
    });
    response.end(image);
  } catch {
    response.writeHead(500).end();
  }
}

const assets = new Map(await Promise.all(Object.entries({
  '/index.html': 'text/html; charset=utf-8',
  '/app.js': 'text/javascript; charset=utf-8',
  '/staff-access.js': 'text/javascript; charset=utf-8',
  '/staff.js': 'text/javascript; charset=utf-8',
  '/shared.js': 'text/javascript; charset=utf-8',
  '/ticket-notifications.js': 'text/javascript; charset=utf-8',
  '/styles.css': 'text/css; charset=utf-8',
  '/manifest.webmanifest': 'application/manifest+json',
  '/icon-192.png': 'image/png',
  '/icon-512.png': 'image/png',
}).map(async ([path, mime]) => [
  path, { mime, content: await readFile(new URL('./public' + path, import.meta.url)) },
])));

function serve(request, response) {
  response.setHeader('Referrer-Policy', 'no-referrer');
  response.setHeader('X-Content-Type-Options', 'nosniff');
  response.setHeader('Cache-Control', 'no-store');

  const path = request.url.split('?')[0];
  const ticketStream = path.match(/^\/api\/v1\/queue\/status\/([a-f0-9]{64})\/events$/i);
  if (ticketStream && request.method === 'GET') {
    ticketEvents.stream(response, ticketStream[1]);
    return;
  }
  const apiPath = path.startsWith('/api/v1/');
  const guestAPI = apiPath && guestRoutes.some(([method, pattern]) => request.method === method && pattern.test(path));
  const qrSlug = path.match(/^\/hostess\/qr\/([a-z0-9-]{2,64})$/)?.[1];
  if (qrSlug) {
    const current = staff.session(request);
    if (!current) { json(response, 401, { message: 'Войдите как сотрудник.' }); return; }
    if (current.slug !== qrSlug) { json(response, 403, { message: 'Это QR-код другого ресторана.' }); return; }
  }
  if ((path === '/api/v1/queue/join' && request.method === 'POST') ||
    (path === '/api/v1/guest/ticket' && request.method === 'GET')) {
    void staff.guest(request, response);
    return;
  }
  if (apiPath && !guestAPI) {
    void staff.handle(request, response);
    return;
  }
  if (apiPath) {
    if (['POST', 'PATCH', 'PUT'].includes(request.method) &&
      !isJSON(request)) {
      response.writeHead(415).end();
      return;
    }
    const headers = {};
    for (const name of ['accept', 'content-type', 'content-length']) {
      if (request.headers[name]) headers[name] = request.headers[name];
    }
    const apiRequest = transport.request(upstream, {
      method: request.method,
      path: request.url,
      headers,
      timeout: 15000,
    }, (apiResponse) => {
      response.statusCode = apiResponse.statusCode;
      response.setHeader('Content-Type', apiResponse.headers['content-type'] || 'text/plain');
      apiResponse.on('error', () => response.destroy());
      apiResponse.pipe(response);
    });
    apiRequest.on('timeout', () => apiRequest.destroy());
    apiRequest.on('error', () => {
      if (response.headersSent) return response.destroy();
      response.writeHead(502, { 'Content-Type': 'application/json' });
      response.end(JSON.stringify({ message: 'Сервер очереди недоступен.' }));
    });
    response.on('close', () => {
      if (!response.writableEnded) apiRequest.destroy();
    });
    request.pipe(apiRequest);
    return;
  }

  if (request.method !== 'GET' && request.method !== 'HEAD') {
    response.writeHead(405, { Allow: 'GET, HEAD' }).end();
    return;
  }
  if (qrSlug && request.method === 'GET') {
    void serveQR(request, response, qrSlug);
    return;
  }
  const page = path === '/' || /^\/(?:r|ticket|hostess)(?:\/[^/]+)?\/?$/.test(path);
  const asset = assets.get(page ? '/index.html' : path);
  if (!asset) {
    response.writeHead(404).end();
    return;
  }
  response.writeHead(200, {
    'Content-Type': asset.mime,
    'Content-Security-Policy': "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'",
  });
  response.end(request.method === 'HEAD' ? undefined : asset.content);
}

if (process.env.TLS_CERT_FILE || process.env.TLS_KEY_FILE) {
  const [cert, key] = await Promise.all([
    readFile(process.env.TLS_CERT_FILE),
    readFile(process.env.TLS_KEY_FILE),
  ]);
  const tlsPort = Number(process.env.TLS_PORT || 3443);
  https.createServer({ cert, key }, serve).listen(tlsPort, host, () => {
    console.log(`TableFlow frontend: https://${host}:${tlsPort}`);
  });
}

http.createServer(serve).listen(port, host, () => {
  console.log(`TableFlow frontend: http://${host}:${port}`);
});
