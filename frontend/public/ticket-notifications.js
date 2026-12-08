self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

const ticketPath = (path) => typeof path === 'string' && /^\/ticket\/[a-f0-9]{64}$/i.test(path);

self.addEventListener('push', (event) => {
  let payload;
  try { payload = event.data?.json(); } catch { return; }
  if (!ticketPath(payload?.path) || typeof payload.number !== 'string') return;
  event.waitUntil(self.registration.showNotification('Вас приглашают к столу', {
    body: `Подойдите к хостес и назовите талон ${payload.number}.`,
    tag: payload.path,
    data: { path: payload.path },
  }));
});

self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  const path = event.notification.data?.path;
  if (!ticketPath(path)) return;
  const url = new URL(path, self.location.origin).href;
  event.waitUntil((async () => {
    const open = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
    const ticket = open.find((client) => client.url === url);
    if (ticket) return ticket.focus();
    return self.clients.openWindow(url);
  })());
});
