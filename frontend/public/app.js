import {
  api, app, errorText, guestPath, headerLink, html, loading, messagePage,
  notice, option, pathValue, poll, restaurantInfo, staffPath,
} from './shared.js';
import { addStaffLogout, staffAccess } from './staff-access.js';
import { staffPage } from './staff.js';

const slugPattern = '[a-z0-9]+(?:-[a-z0-9]+)*';
const ticketPattern = /^[a-f0-9]{64}$/i;
const ticketPath = (token) => `/ticket/${pathValue(token)}`;
const readStorage = (key) => {
  try { return localStorage.getItem(key); } catch { return null; }
};
const saveStorage = (key, value) => {
  try { localStorage.setItem(key, value); } catch { /* Storage is optional. */ }
};

function guestKey() {
  const key = readStorage('tableflow.guest');
  if (key && /^[a-f0-9]{32}$/.test(key)) return key;
  const fresh = Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) => byte.toString(16).padStart(2, '0')).join('');
  saveStorage('tableflow.guest', fresh);
  return fresh;
}

function finder() {
  app.innerHTML = `<section class="split intro">
    <div class="intro-copy">
      <h1>Очередь<br>в ресторан</h1>
      <p class="lead">Встаньте в очередь со смартфона и следите за местом в очереди на экране.</p>
    </div>
    <div class="card finder">
      <h2>Открыть ресторан</h2>
      <form class="stack" id="finder">
        <label>Код ресторана
          <input name="slug" required minlength="2" maxlength="64" pattern="${slugPattern}"
            placeholder="Например, italia" autocapitalize="off" spellcheck="false">
        </label>
        <button class="button" type="submit">Открыть очередь <span aria-hidden="true">→</span></button>
      </form>
    </div>
  </section>`;
  app.querySelector('#finder').addEventListener('submit', (event) => {
    event.preventDefault();
    const slug = new FormData(event.currentTarget).get('slug');
    location.href = guestPath(slug);
  });
}

async function guestPage(slug) {
  const restaurant = await restaurantInfo(slug);
  const guest = guestKey();
  function openTicket(token) {
    saveStorage(`tableflow.restaurant.${restaurant.id}`, token);
    saveStorage(`tableflow.ticket.${token}`, slug);
    location.replace(ticketPath(token));
  }
  const oldToken = readStorage(`tableflow.restaurant.${restaurant.id}`);
  if (ticketPattern.test(oldToken ?? '')) {
    try {
      const current = await api(`/queue/status/${pathValue(oldToken)}`);
      if (!finalStates.has(current.status)) { openTicket(oldToken); return; }
    } catch (error) {
      if (error.status !== 404) throw error;
    }
  }
  try {
    const { ticket: recovered } = await api(`/guest/ticket?restaurant_id=${pathValue(restaurant.id)}`, { guest });
    if (recovered?.session_token) { openTicket(recovered.session_token); return; }
  } catch (error) {
    const pending = error.status === 429;
    messagePage(pending ? 'Проверяем запись' : 'Не удалось проверить талон',
      pending ? error.message : errorText(error), guestPath(slug), 'Проверить ещё раз');
    return;
  }
  document.title = `${restaurant.name} — TableFlow`;
  app.innerHTML = `<section class="split intro">
    <div class="intro-copy">
      <p class="eyebrow">Очередь в ресторан</p>
      <h1>${html(restaurant.name)}</h1>
      <p class="lead" id="admission-description"></p>
    </div>
    <div class="card">
      <h2 id="admission-title" aria-live="polite"></h2>
      <form class="stack" id="join">
          <label>Ваше имя<input name="guest_name" autocomplete="given-name" required minlength="2" maxlength="100"></label>
          <div class="form-grid" id="admission-fields">
            <label>Количество гостей<input name="guest_count" type="number" min="1" max="50" value="2" required></label>
            <label id="admission-hall">Зал<select name="hall_id"></select></label>
          </div>
          <details>
            <summary>Добавить телефон или комментарий</summary>
            <div class="stack">
              <label>Телефон <span class="muted">(необязательно)</span><input name="phone" type="tel" autocomplete="tel" minlength="10" maxlength="20"></label>
              <label>Комментарий <span class="muted">(необязательно)</span><textarea name="comment" rows="2" maxlength="500"></textarea></label>
            </div>
          </details>
          <p class="notice" role="alert" hidden></p>
          <button type="submit" class="button">Получить талон <span aria-hidden="true">→</span></button>
      </form>
      <button id="check-admission" type="button" class="button secondary" hidden>Проверить ещё раз</button>
      <p id="admission-error" class="notice" role="status" hidden></p>
    </div>
  </section>`;
  const form = app.querySelector('#join');
  const feedback = form.querySelector('.notice');
  const admissionTitle = app.querySelector('#admission-title');
  const admissionDescription = app.querySelector('#admission-description');
  const admissionError = app.querySelector('#admission-error');
  const checkButton = app.querySelector('#check-admission');
  const hall = form.elements.hall_id;
  let isOpen;
  let hallOptions;
  let checking = false;
  let submitting = false;

  function showAdmission(info) {
    if (isOpen !== info.is_queue_open) {
      isOpen = info.is_queue_open;
      admissionTitle.textContent = isOpen ? 'Встать в очередь' : 'Очередь закрыта';
      admissionDescription.textContent = isOpen ?
        'Запишитесь и следите за статусом талона. Когда вас позовут, подтвердите вызов на экране.' :
        'Сейчас ресторан не принимает новые заявки. Страница обновится, когда приём откроется.';
      form.hidden = !isOpen;
      checkButton.hidden = isOpen;
      notice(feedback);
    }
    const halls = info.halls ?? [];
    const options = option('', 'Любой зал') + halls.map((item) => option(item.id, item.name)).join('');
    if (hallOptions !== options) {
      hallOptions = options;
      const selected = hall.value;
      hall.innerHTML = options;
      hall.value = halls.some(({ id }) => id === selected) ? selected : '';
      app.querySelector('#admission-hall').hidden = !halls.length;
      app.querySelector('#admission-fields').classList.toggle('single-field', !halls.length);
    }
  }

  async function refreshAdmission() {
    if (checking) return;
    checking = true;
    checkButton.disabled = true;
    try {
      showAdmission(await restaurantInfo(slug));
      notice(admissionError);
    } catch {
      notice(admissionError, 'Не удалось проверить статус приёма. Проверим автоматически.');
    } finally {
      checking = false;
      checkButton.disabled = false;
    }
  }

  showAdmission(restaurant);
  checkButton.addEventListener('click', refreshAdmission);
  const stop = poll(refreshAdmission);
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!isOpen || submitting) return;
    const data = new FormData(form);
    notice(feedback);
    const guestName = data.get('guest_name').trim();
    if (guestName.length < 2) {
      notice(feedback, 'Укажите имя длиной от двух символов.');
      return;
    }
    const body = { restaurant_id: restaurant.id, guest_name: guestName, guest_count: Number(data.get('guest_count')), preferred_channel: 'web' };
    for (const field of ['hall_id', 'phone', 'comment']) {
      const value = data.get(field)?.trim();
      if (value) body[field] = value;
    }
    submitting = true;
    loading(form, true);
    try {
      const ticket = await api('/queue/join', { method: 'POST', body, guest });
      if (!ticketPattern.test(ticket.session_token)) throw new Error('Invalid ticket');
      stop();
      openTicket(ticket.session_token);
    } catch (error) {
      notice(feedback, error.message && error.status ? error.message : errorText(error));
      if (error.status === 409) void refreshAdmission();
    } finally {
      submitting = false;
      loading(form, false);
    }
  });
}

const ticketStates = {
  waiting: ['Вы в очереди', 'Держите талон под рукой. Здесь появится вызов, когда подойдёт ваша очередь.'],
  called: ['Вас приглашают', 'Подтвердите вызов и подойдите к хостес.'],
  confirmed: ['Вы подтвердили вызов', 'Подойдите к хостес и назовите номер талона.'],
  delayed: ['Вы сообщили об опоздании', 'Стол удерживается до указанного времени. Если вы уже подходите, подтвердите вызов.'],
  seated: ['Ваш столик готов', 'Хостес отметила вашу посадку.'],
  cancelled: ['Талон отменён', 'Вы больше не стоите в очереди.'],
  no_show: ['Вызов пропущен', 'Вы можете снова встать в очередь.'],
};
const finalStates = new Set(['seated', 'cancelled', 'no_show']);

async function ticketPage(token) {
  if (!ticketPattern.test(token ?? '')) {
    messagePage('Талон не найден', 'Откройте ссылку, полученную при записи в очередь.');
    return;
  }
  const statusPath = `/queue/status/${pathValue(token)}`;
  const slug = readStorage(`tableflow.ticket.${token}`);
  let ticket = await api(statusPath);
  let busy = false;
  let checking = false;
  let refreshAgain = false;
  let revision = 0;
  let lastStreamEvent = 0;
  let stopped = false;
  let stop = () => {};
  app.innerHTML = `<section class="single ticket card">
    <div class="ticket-head">
      <p class="eyebrow">Ваш талон</p>
      <p class="ticket-number">${html(ticket.ticket_number)}</p>
    </div>
    <div class="ticket-body">
      <div id="ticket-state" aria-live="polite"></div>
      <p class="notice" id="ticket-error" role="alert" hidden></p>
      <div class="actions" id="ticket-actions"></div>
      <div id="ticket-notifications" class="ticket-notifications">
        <p>Талон обновляется автоматически, пока открыт.</p>
        <div class="ticket-alert-actions">
          <button type="button" class="button secondary" id="enable-sound" hidden>Включить звуковой сигнал</button>
          <button type="button" class="button secondary" id="enable-notifications" hidden>Включить Web Push</button>
        </div>
        <p id="sound-feedback" role="status" hidden></p>
        <p id="notification-feedback" role="status" hidden></p>
      </div>
    </div>
  </section>`;
  const state = app.querySelector('#ticket-state');
  const actions = app.querySelector('#ticket-actions');
  const feedback = app.querySelector('#ticket-error');

  const notifications = app.querySelector('#ticket-notifications');
  const enable = app.querySelector('#enable-notifications');
  const notificationFeedback = app.querySelector('#notification-feedback');
  const soundButton = app.querySelector('#enable-sound');
  const soundFeedback = app.querySelector('#sound-feedback');
  const Audio = window.AudioContext || window.webkitAudioContext;
  let audio;
  soundButton.hidden = !Audio;
  soundButton.addEventListener('click', async () => {
    try {
      audio ??= new Audio();
      await audio.resume();
      if (audio.state !== 'running') throw new Error();
      notice(soundFeedback, 'Звуковой сигнал включён.');
      soundButton.hidden = true;
    } catch {
      notice(soundFeedback, 'Браузер заблокировал звук. Вызов появится на экране талона.');
    }
  });

  async function signalCall() {
    try { navigator.vibrate?.([180, 90, 180]); } catch {}
    if (!audio) return;
    try {
      if (audio.state !== 'running') await audio.resume();
      if (audio.state !== 'running' || ticket.status !== 'called') return;
      const start = audio.currentTime;
      for (const [offset, hz] of [[0, 660], [0.22, 880]]) {
        const tone = audio.createOscillator();
        const volume = audio.createGain();
        tone.frequency.value = hz;
        tone.connect(volume);
        volume.connect(audio.destination);
        volume.gain.setValueAtTime(0.13, start + offset);
        volume.gain.exponentialRampToValueAtTime(0.001, start + offset + 0.18);
        tone.start(start + offset);
        tone.stop(start + offset + 0.18);
      }
    } catch { /* The ticket still shows the call. */ }
  }

  const supportsPush = window.isSecureContext && 'Notification' in window &&
    'serviceWorker' in navigator && 'PushManager' in window;
  if (supportsPush && ticket.status === 'waiting') {
    void preparePush();
  } else if (!window.isSecureContext) {
    notice(notificationFeedback, 'Web Push доступен по HTTPS. На этой странице работает звуковой сигнал.');
  }

  async function awaitPush(operation) {
    let timer;
    try {
      return await Promise.race([operation, new Promise((_, reject) => {
        timer = setTimeout(() => reject(new Error('Web Push timeout')), 8000);
      })]);
    } finally {
      clearTimeout(timer);
    }
  }

  async function preparePush() {
    try {
      if (Notification.permission === 'denied') {
        notice(notificationFeedback, 'Уведомления запрещены в настройках браузера.');
        return;
      }
      const { public_key: publicKey } = await api('/queue/push-key');
      if (!publicKey) {
        notice(notificationFeedback, 'Web Push пока недоступен.');
        return;
      }
      await awaitPush(navigator.serviceWorker.register('/ticket-notifications.js', { scope: '/ticket/' }));
      const worker = await awaitPush(navigator.serviceWorker.ready);
      const pushStorageKey = `tableflow.push.${token}`;
      const applicationServerKey = Uint8Array.from(atob(publicKey.replaceAll('-', '+').replaceAll('_', '/')), (char) => char.charCodeAt(0));
      const saved = await worker.pushManager.getSubscription();
      if (saved && Notification.permission === 'granted' && readStorage(pushStorageKey) === publicKey) {
        notice(notificationFeedback, 'Web Push включён для этого талона.');
        return;
      }
      notice(notificationFeedback, 'Включите Web Push, чтобы получить вызов при закрытой вкладке.');
      enable.hidden = false;
      enable.addEventListener('click', async () => {
        enable.disabled = true;
        try {
          const subscription = await awaitPush(worker.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey }));
          await api(`/queue/${pathValue(token)}/push`, { method: 'PUT', body: subscription.toJSON() });
          saveStorage(pushStorageKey, publicKey);
          notice(notificationFeedback, 'Web Push включён для этого талона.');
          enable.hidden = true;
        } catch {
          notice(notificationFeedback, Notification.permission === 'denied' ?
            'Уведомления запрещены в настройках браузера.' : 'Не удалось включить Web Push. Вызов появится на экране талона.');
        } finally {
          enable.disabled = false;
        }
      });
    } catch {
      notice(notificationFeedback, 'Web Push пока недоступен. Вызов появится на экране талона.');
    }
  }

  function render() {
    const [title, description] = ticketStates[ticket.status] ?? ['Статус талона', 'Проверяем текущий статус.'];
    document.title = `${title} · ${ticket.ticket_number} — TableFlow`;
    app.querySelector('.ticket').classList.toggle('ticket-called', ticket.status === 'called');
    state.setAttribute('aria-live', ticket.status === 'called' ? 'assertive' : 'polite');
    state.innerHTML = `<h1>${title}</h1><p>${description}</p>${ticket.status === 'waiting' ?
      `<dl class="ticket-metrics"><div><dt>Место в очереди</dt><dd>${html(ticket.position)}</dd></div></dl>` : ''}`;
    if (ticket.hold_until) {
      state.insertAdjacentHTML('beforeend', '<p aria-live="off">До конца вызова <strong data-hold></strong></p>');
      updateTime();
    }
    notifications.hidden = ticket.status !== 'waiting';
    const buttons = [];
    if (['called', 'delayed'].includes(ticket.status)) {
      buttons.push('<button type="button" class="button" data-action="confirm">Подхожу</button>');
    }
    if (['called', 'confirmed'].includes(ticket.status)) {
      buttons.push('<button type="button" class="button secondary" data-action="delay">Опаздываю</button>');
    }
    if (!finalStates.has(ticket.status)) buttons.push('<button type="button" class="button secondary" data-action="cancel">Отменить талон</button>');
    else {
      stop();
      buttons.push(`<a href="${slug ? guestPath(slug) : '/'}" class="button secondary">${slug ? 'К странице ресторана' : 'На главную'}</a>`);
    }
    actions.innerHTML = buttons.join('');
  }

  function updateTime() {
    const hold = state.querySelector('[data-hold]');
    if (!hold) return;
    const seconds = Math.max(0, Math.ceil((Date.parse(ticket.hold_until) - Date.now()) / 1000));
    const remaining = `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
    if (hold.textContent !== remaining) hold.textContent = remaining;
  }

  function applySnapshot(updated) {
    if (stopped || busy || updated.version < ticket.version) return;
    if (updated.version !== ticket.version || updated.position !== ticket.position) {
      const justCalled = ticket.status === 'waiting' && updated.status === 'called';
      revision++;
      notice(feedback);
      ticket = updated;
      render();
      if (justCalled) void signalCall();
    } else {
      updateTime();
    }
    if (feedback.dataset.refreshError) {
      delete feedback.dataset.refreshError;
      notice(feedback);
    }
  }

  async function refresh() {
    if (busy || stopped) return;
    if (checking) {
      refreshAgain = true;
      return;
    }
    checking = true;
    const requestedRevision = revision;
    try {
      const updated = await api(statusPath);
      if (requestedRevision === revision) applySnapshot(updated);
    } catch (error) {
      if (!busy && !stopped && requestedRevision === revision && feedback.hidden) {
        feedback.dataset.refreshError = 'true';
        notice(feedback, errorText(error, { 404: 'Талон больше недоступен.' }));
      }
    } finally {
      checking = false;
      if (refreshAgain) {
        refreshAgain = false;
        void refresh();
      }
    }
  }

  function watchTicket() {
    const events = 'EventSource' in window ? new EventSource('/api/v1' + statusPath + '/events') : null;
    events?.addEventListener('ticket', (event) => {
      lastStreamEvent = Date.now();
      applySnapshot(JSON.parse(event.data));
    });
    events?.addEventListener('ping', () => {
      lastStreamEvent = Date.now();
      updateTime();
      if (feedback.dataset.refreshError) {
        delete feedback.dataset.refreshError;
        notice(feedback);
      }
    });
    const onDisconnected = () => {
      lastStreamEvent = 0;
      void refresh();
    };
    events?.addEventListener('unavailable', onDisconnected);
    events?.addEventListener('error', onDisconnected);

    const clock = setInterval(updateTime, 1000);
    const stopPolling = poll(() => {
      if (Date.now() - lastStreamEvent > 10000) void refresh();
      else updateTime();
    }, { whenHidden: true, onResume: refresh });
    return () => {
      stopped = true;
      events?.close();
      clearInterval(clock);
      stopPolling();
    };
  }

  actions.addEventListener('click', async (event) => {
    const action = event.target.closest('button')?.dataset.action;
    if (!action || busy) return;
    if (action === 'cancel' && !confirm('Отменить талон и выйти из очереди?')) return;
    busy = true;
    revision++;
    actions.querySelectorAll('button').forEach((button) => { button.disabled = true; });
    delete feedback.dataset.refreshError;
    notice(feedback);
    try {
      ticket = await api(`/queue/${pathValue(token)}/action`, { method: 'POST', body: { action } });
      render();
    } catch (error) {
      notice(feedback, errorText(error));
      actions.querySelectorAll('button').forEach((button) => { button.disabled = false; });
    } finally {
      busy = false;
      void refresh();
    }
  });
  render();
  if (!finalStates.has(ticket.status)) stop = watchTicket();
}

async function route() {
  const parts = location.pathname.split('/').filter(Boolean).map(decodeURIComponent);
  const [page, slug] = parts;
  if (page === 'hostess') {
    app.classList.add('staff-shell');
    const session = await api('/staff/session');
    if (!session.signed_in) {
      const query = new URLSearchParams(location.search);
      const mode = query.has('create') ? 'create' : query.get('mode');
      staffAccess({ slug, mode: ['join', 'create', 'reset'].includes(mode) ? mode : 'login' });
      return;
    }
    if (slug !== session.slug) {
      location.replace(staffPath(session.slug));
      return;
    }
    addStaffLogout();
    await staffPage(session);
  } else if (page === 'r' && slug) {
    await guestPage(slug);
  } else if (page === 'ticket') {
    await ticketPage(slug);
  } else {
    headerLink.hidden = false;
    finder();
  }
}

route().catch((error) => {
  messagePage(error.status === 404 ? 'Страница не найдена' : 'Не удалось открыть страницу',
    errorText(error, { 404: 'Проверьте ссылку и попробуйте ещё раз.' }));
});
