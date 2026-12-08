import { createStaffStore, passwordHash, passwordMatches, randomToken } from './staff-store.mjs';

const root = '/api/v1';
const duration = 8 * 60 * 60;
const slugPattern = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;
const uuid = '[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}';
const queueAction = new RegExp(`^/hostess/queue/(${uuid})/(call|seat|no-show|cancel|extend)$`);
const terminal = new Set(['seated', 'cancelled', 'no_show']);
const validID = new RegExp(`^${uuid}$`);
function tableFits(table, entry) {
  return (!entry.hall_id || entry.hall_id === table.hall_id) &&
    table.min_seats <= entry.guest_count && entry.guest_count <= table.max_seats;
}

const updateTable = new RegExp(`^/hostess/tables/(${uuid})/status$`);

export function json(response, status, value) {
  response.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8' });
  response.end(JSON.stringify(value));
}

export function isJSON(request) {
  return request.headers['content-type']?.split(';')[0].trim().toLowerCase() === 'application/json';
}

const fail = (status, message) => Object.assign(new Error(message), { status });
const forbidden = () => fail(403, 'У этой учётной записи нет доступа к выбранному ресторану или записи.');

async function readBody(request) {
  if (!isJSON(request)) throw fail(415, 'Ожидается JSON.');
  let size = 0;
  const chunks = [];
  for await (const chunk of request.iterator({ destroyOnReturn: false })) {
    size += chunk.length;
    if (size > 8192) {
      request.resume();
      throw fail(413, 'Превышен допустимый размер данных.');
    }
    chunks.push(chunk);
  }
  try {
    const data = JSON.parse(Buffer.concat(chunks));
    if (!data || Array.isArray(data) || typeof data !== 'object') throw new Error();
    return data;
  } catch {
    throw fail(400, 'Не удалось прочитать данные.');
  }
}

function credentials(body, registering = false) {
  const slug = typeof body.slug === 'string' ? body.slug.trim().toLowerCase() : '';
  const username = typeof body.username === 'string' ? body.username.trim().toLowerCase() : '';
  const password = body.password;
  if (slug.length < 2 || slug.length > 64 || !slugPattern.test(slug)) {
    throw fail(400, 'Код ресторана должен содержать 2–64 латинские буквы, цифры или дефисы между ними.');
  }
  if (!/^[a-z0-9._-]{2,64}$/.test(username)) throw fail(400, 'Используйте 2–64 латинские буквы, цифры, точки, дефисы или подчёркивания в логине.');
  if (typeof password !== 'string' || password.length > 128 || password.length < (registering ? 10 : 1)) {
    throw fail(400, registering ? 'Пароль должен содержать от 10 до 128 символов.' : 'Укажите пароль.');
  }
  return { slug, username, password };
}

export function createStaffAPI(upstream, secure, onTicketChanged = () => {}) {
  const store = createStaffStore(process.env.STAFF_DB || 'staff.sqlite');
  const legacy = { slug: process.env.STAFF_RESTAURANT_SLUG, username: (process.env.STAFF_USER || 'staff').toLowerCase(),
    password: process.env.STAFF_PASSWORD };
  const cookie = (token, age) => `tableflow_staff=${token}; Max-Age=${age}; Path=/; HttpOnly; SameSite=Strict${secure ? '; Secure' : ''}`;
  const tokenOf = (request) => request.headers.cookie?.match(/(?:^|;\s*)tableflow_staff=([a-f0-9]{64})(?:;|$)/)?.[1];
  const session = (request) => store.session(tokenOf(request));

  async function upstreamRequest(path, method = 'GET', body) {
    try {
      return await fetch(new URL(root + path, upstream), {
        method, redirect: 'manual', signal: AbortSignal.timeout(12000),
        headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch {
      throw fail(502, 'Сервер очереди недоступен. Попробуйте ещё раз.');
    }
  }

  async function upstreamData(path) {
    const response = await upstreamRequest(path);
    if (!response.ok) throw fail(response.status === 404 ? 404 : 502, 'Не удалось получить данные ресторана.');
    return response.json();
  }

  function signedIn(request, response, accountID, slug, role, status = 200) {
    store.endSession(tokenOf(request));
    const token = randomToken();
    store.startSession(token, accountID, Date.now() + duration * 1000);
    response.setHeader('Set-Cookie', cookie(token, duration));
    json(response, status, { signed_in: true, slug, role });
  }

  async function login(request, response) {
    const { slug, username, password } = credentials(await readBody(request));
    let account = store.account(slug, username);
    if (!account && slug === legacy.slug && username === legacy.username && legacy.password) {
      const encoded = await passwordHash(legacy.password);
      if (await passwordMatches(password, encoded)) {
        const restaurant = await upstreamData(`/public/restaurants/${slug}/info`);
        account = store.importTenant(slug, restaurant.id, username, encoded);
      }
    }
    if (!await passwordMatches(password, account?.password) || account.disabled) {
      throw fail(401, 'Проверьте код ресторана, логин и пароль.');
    }
    signedIn(request, response, account.id, account.slug, account.role);
  }

  async function register(request, response, action) {
    const body = await readBody(request);
    const { slug, username, password } = credentials(body, true);
    const encoded = await passwordHash(password);
    if (action === 'join') {
      const invite = typeof body.invite === 'string' ? body.invite.trim().toLowerCase() : '';
      const result = /^[a-f0-9]{32}$/.test(invite) ? store.join(slug, invite, username, encoded) : { error: 'invalid_invite' };
      if (result.error) throw fail(400, 'Приглашение недействительно, уже использовано или относится к другому ресторану.');
      signedIn(request, response, result.accountID, slug, 'staff', 201);
      return;
    }
    const name = typeof body.name === 'string' ? body.name.trim() : '';
    if (name.length < 2 || Buffer.byteLength(name) > 255) throw fail(400, 'Введите название ресторана допустимой длины.');
    if (!store.reserve(slug)) throw fail(409, 'Этот код уже занят или его регистрация не завершена.');
    let existing;
    try {
      existing = await upstreamRequest(`/public/restaurants/${slug}/info`);
    } catch (error) {
      store.release(slug);
      throw error;
    }
    if (existing.status !== 404) {
      store.release(slug);
      if (existing.ok) throw fail(409, 'Такой ресторан уже существует. Войдите или используйте приглашение владельца.');
      throw fail(502, 'Не удалось проверить код ресторана. Попробуйте ещё раз.');
    }
    let created;
    try {
      created = await upstreamRequest('/restaurants', 'POST', { name, slug });
    } catch {
      throw fail(502, 'Сервер не подтвердил создание ресторана. Обратитесь к администратору, указав код ресторана.');
    }
    if ([400, 409].includes(created.status)) {
      store.release(slug);
      throw fail(created.status, 'Не удалось создать ресторан с указанным названием и кодом.');
    }
    if (!created.ok) throw fail(502, 'Сервер не подтвердил создание ресторана. Обратитесь к администратору, указав код ресторана.');
    const restaurant = await created.json();
    if (restaurant.slug !== slug || typeof restaurant.id !== 'string') throw fail(502, 'Не удалось подтвердить создание ресторана.');
    const closed = await upstreamRequest(`/restaurants/${restaurant.id}/queue-toggle`, 'PATCH', { is_queue_open: false });
    if (!closed.ok) throw fail(502, 'Ресторан создан, но не удалось завершить настройку. Обратитесь к администратору.');
    const id = store.activate(slug, restaurant.id, username, encoded);
    signedIn(request, response, id, slug, 'owner', 201);
  }

  async function scopedRequest(request, response, url, current) {
    const path = url.pathname.slice(root.length);
    const method = request.method;
    const rid = current.restaurant_id;
    const queueMatch = path.match(queueAction);
    const tableMatch = path.match(updateTable);
    let body;
    if (method === 'GET' && ['/hostess/queue', '/hostess/tables'].includes(path)) {
      const ids = url.searchParams.getAll('restaurant_id');
      if (ids.length !== 1 || ids[0] !== rid) throw forbidden();
    } else if (method === 'POST' && queueMatch) {
      body = await readBody(request);
      const queue = await upstreamData(`/hostess/queue?restaurant_id=${rid}`);
      const entry = queue.entries?.find(({ id }) => id === queueMatch[1]);
      if (!entry) throw forbidden();
      if (queueMatch[2] === 'seat' || (queueMatch[2] === 'call' && body.table_id)) {
        const info = await upstreamData(`/hostess/tables?restaurant_id=${rid}`);
        const table = info.tables?.find(({ id }) => id === body.table_id);
        if (!table) throw forbidden();
        if (!tableFits(table, entry)) throw fail(409, 'Стол не подходит по вместимости или залу.');
      }
    } else if (method === 'PATCH' && tableMatch) {
      body = await readBody(request);
      const info = await upstreamData(`/hostess/tables?restaurant_id=${rid}`);
      if (!(info.tables ?? []).some((table) => table.id === tableMatch[1])) throw forbidden();
    } else if (method === 'PATCH' && path === `/restaurants/${rid}/queue-toggle`) {
      if (current.role !== 'owner') throw forbidden();
      body = await readBody(request);
      if (body.is_queue_open === true) {
        const info = await upstreamData(`/hostess/tables?restaurant_id=${rid}`);
        if (!info.tables?.length) throw fail(409, 'Добавьте хотя бы один стол перед открытием очереди.');
      }
    } else if (method === 'POST' && path === `/restaurants/${rid}/halls`) {
      if (current.role !== 'owner') throw forbidden();
      body = await readBody(request);
    } else if (method === 'POST' && path === '/tables') {
      if (current.role !== 'owner') throw forbidden();
      body = await readBody(request);
      const info = await upstreamData(`/public/restaurants/${current.slug}/info`);
      if (body.restaurant_id !== rid || !(info.halls ?? []).some((hall) => hall.id === body.hall_id)) throw forbidden();
    } else {
      throw forbidden();
    }
    const result = await upstreamRequest(path + url.search, method, body);
    const data = Buffer.from(await result.arrayBuffer());
    response.writeHead(result.status, { 'Content-Type': result.headers.get('content-type') || 'text/plain' });
    response.end(data);
    if (queueMatch && result.ok) onTicketChanged(queueMatch[1]);
  }

  async function savedTicket(rid, key, reuseCompleted = false) {
    if (!key) return null;
    const saved = store.guestTicket(rid, key);
    if (!saved) return null;
    if (!saved.token) throw fail(429, 'Проверяем предыдущую запись. Подождите немного и попробуйте ещё раз.');
    const existing = await upstreamRequest(`/queue/status/${saved.token}`);
    if (existing.ok) {
      const ticket = await existing.json();
      if (reuseCompleted || !terminal.has(ticket.status)) return { ...ticket, session_token: saved.token };
    } else if (existing.status !== 404) {
      throw fail(502, 'Не удалось проверить действующий талон. Попробуйте ещё раз.');
    }
    store.clearGuestTicket(rid, key, saved.token);
    return null;
  }

  async function createTicket(rid, body, key) {
    const info = await upstreamData(`/hostess/tables?restaurant_id=${rid}`);
    if (!info.tables?.length) throw fail(409, 'Ресторан ещё готовится к приёму гостей.');
    if (!Number.isInteger(body.guest_count) || body.guest_count < 1 || body.guest_count > 50) {
      throw fail(400, 'Укажите количество гостей от 1 до 50.');
    }
    if (!info.tables.some((table) => tableFits(table, body))) {
      throw fail(409, body.hall_id ? 'В выбранном зале нет стола на такое количество гостей. Попробуйте выбрать другой зал.' :
        'В ресторане нет стола на такое количество гостей.');
    }
    if (key && !store.beginGuestTicket(rid, key)) {
      throw fail(429, 'Проверяем предыдущую запись. Подождите немного и попробуйте ещё раз.');
    }
    const result = await upstreamRequest('/queue/join', 'POST', body);
    if (!result.ok) {
      if (key && result.status < 500) store.clearGuestTicket(rid, key);
      const message = result.status === 409 ? 'Очередь закрыта. Проверьте статус приёма.' :
        result.status === 400 ? 'Проверьте имя и данные записи.' : 'Сервер не подтвердил запись. Проверьте очередь перед повторной попыткой.';
      throw fail(result.status, message);
    }
    const ticket = await result.json();
    if (key) store.saveGuestTicket(rid, key, ticket.session_token);
    return ticket;
  }

  async function guest(request, response) {
    try {
      const key = request.headers['x-tableflow-guest'];
      const identified = typeof key === 'string' && /^[a-f0-9]{32}$/.test(key);
      const joining = request.method === 'POST';
      const body = joining ? await readBody(request) : null;
      const rid = joining ? body.restaurant_id : new URL(request.url, upstream).searchParams.get('restaurant_id');
      if (typeof rid !== 'string' || !validID.test(rid)) throw fail(400, 'Не удалось определить ресторан.');
      const saved = await savedTicket(rid, identified ? key : null);
      if (!joining) { json(response, 200, { ticket: saved }); return; }
      if (saved) { json(response, 200, saved); return; }
      json(response, 201, await createTicket(rid, body, identified ? key : null));
    } catch (error) {
      json(response, error.status || 500, { message: error.status ? error.message : 'Не удалось обработать талон.' });
    }
  }

  async function addManualGuest(request, response, current) {
    const { guest_name, guest_count, hall_id, comment, request_id } = await readBody(request);
    if (typeof request_id !== 'string' || !/^[a-f0-9]{32}$/.test(request_id)) {
      throw fail(400, 'Откройте форму записи заново.');
    }
    const key = `staff:${current.id}:${request_id}`;
    const rid = current.restaurant_id;
    const existing = await savedTicket(rid, key, true);
    const ticket = existing || await createTicket(rid, {
      restaurant_id: rid, guest_name, guest_count, hall_id, comment, preferred_channel: 'none',
    }, key);
    const { id, ticket_number, position } = ticket;
    json(response, existing ? 200 : 201, { id, ticket_number, position });
  }

  async function queueHistory(response, url, current) {
    const start = Date.parse(url.searchParams.get('from'));
    const end = Date.parse(url.searchParams.get('until'));
    const status = url.searchParams.get('status');
    const hall = url.searchParams.get('hall_id');
    if (!Number.isFinite(start) || !Number.isFinite(end) || end <= start || end - start > 26 * 3600000 ||
      (status && !terminal.has(status)) || (hall && !validID.test(hall))) {
      throw fail(400, 'Проверьте дату и фильтры истории.');
    }
    const results = await Promise.all((status ? [status] : [...terminal]).map((value) => {
      const params = new URLSearchParams({ restaurant_id: current.restaurant_id, status: value });
      if (hall) params.set('hall_id', hall);
      return upstreamData(`/hostess/queue?${params}`);
    }));
    const completed = (entry) => Date.parse(entry.completed_at || entry.seated_at);
    const entries = results.flatMap(({ entries }) => entries ?? [])
      .filter((entry) => completed(entry) >= start && completed(entry) < end)
      .sort((a, b) => completed(b) - completed(a));
    json(response, 200, { entries });
  }

  async function manageTeam(request, response, path, current) {
    if (current.role !== 'owner') throw forbidden();
    if (path === '/staff/team' && request.method === 'GET') {
      json(response, 200, store.team(current.slug));
    } else if (path === '/staff/invitations' && request.method === 'POST') {
      await readBody(request);
      const token = randomToken().slice(0, 32);
      store.invite(current.slug, token, Date.now() + 24 * 60 * 60 * 1000);
      json(response, 201, { invitation: token });
    } else {
      const invite = path.match(/^\/staff\/invitations\/([a-f0-9]{64})$/);
      const account = path.match(/^\/staff\/team\/(\d+)(\/reset)?$/);
      if (invite && request.method === 'DELETE') {
        if (!store.revokeInvite(current.slug, invite[1])) throw fail(404, 'Приглашение уже использовано или отозвано.');
      } else if (account && !account[2] && request.method === 'PATCH') {
        const { disabled } = await readBody(request);
        if (typeof disabled !== 'boolean') throw fail(400, 'Укажите действие для аккаунта.');
        if (!store.setDisabled(current.slug, Number(account[1]), disabled)) throw forbidden();
      } else if ((path === '/staff/recovery' || account?.[2]) && request.method === 'POST') {
        await readBody(request);
        const token = randomToken().slice(0, 32);
        const id = account ? Number(account[1]) : current.id;
        const days = path === '/staff/recovery' ? 365 : 1;
        if (!store.issueReset(current.slug, id, current.id, token, Date.now() + days * 86400000)) throw forbidden();
        json(response, 201, { code: token });
        return;
      } else throw forbidden();
      json(response, 200, { updated: true });
    }
  }

  async function handle(request, response) {
    try {
      const current = session(request);
      const url = new URL(request.url, 'http://tableflow.local');
      const path = url.pathname.slice(root.length);
      const method = request.method;
      if (path === '/staff/session' && method === 'GET') {
        json(response, 200, current ? { signed_in: true, slug: current.slug, role: current.role } : { signed_in: false });
      } else if (path === '/staff/session' && method === 'DELETE') {
        if (!isJSON(request)) throw fail(415, 'Ожидается JSON.');
        store.endSession(tokenOf(request));
        response.setHeader('Set-Cookie', cookie('', 0));
        json(response, 200, { signed_in: false });
      } else if (path === '/staff/session' && method === 'POST') {
        await login(request, response);
      } else if (method === 'POST' && ['/staff/register', '/staff/join'].includes(path)) {
        await register(request, response, path.endsWith('/join') ? 'join' : 'create');
      } else if (path === '/staff/reset' && method === 'POST') {
        const body = await readBody(request);
        const { slug, username, password } = credentials(body, true);
        const token = typeof body.code === 'string' ? body.code.trim().toLowerCase() : '';
        if (!/^[a-f0-9]{32}$/.test(token) || !store.resetPassword(slug, username, token, await passwordHash(password))) {
          throw fail(400, 'Код восстановления неверен, истёк или уже использован.');
        }
        json(response, 200, { updated: true });
      } else {
        if (!current) throw fail(401, 'Войдите как сотрудник.');
        if (path === '/staff/queue' && method === 'POST') await addManualGuest(request, response, current);
        else if (path === '/staff/history' && method === 'GET') await queueHistory(response, url, current);
        else if (path.startsWith('/staff/')) await manageTeam(request, response, path, current);
        else await scopedRequest(request, response, url, current);
      }
    } catch (error) {
      if (response.headersSent) { response.destroy(); return; }
      json(response, error.status || 500, { message: error.status ? error.message : 'Не удалось выполнить операцию.' });
    }
  }

  return { session, handle, guest };
}
