import {
  api, app, errorText, guestPath, html, labelOptions, loading, notice, option,
  pathValue, poll, queueLabels, restaurantInfo, since, tableLabels,
} from './shared.js';
const groupSize = (count) => `${count} чел.`;
const timeFormat = new Intl.DateTimeFormat('ru', { hour: '2-digit', minute: '2-digit' });
const terminal = Object.fromEntries(['seated', 'cancelled', 'no_show'].map((status) => [status, queueLabels[status]]));
const toLocalDay = (date) => [date.getFullYear(), date.getMonth() + 1, date.getDate()]
  .map((item) => String(item).padStart(2, '0')).join('-');
const searchable = (value) => String(value ?? '').normalize('NFKC').toLowerCase().replaceAll('ё', 'е').trim();
const requestKey = () => Array.from(crypto.getRandomValues(new Uint8Array(16)),
  (byte) => byte.toString(16).padStart(2, '0')).join('');

export async function staffPage({ slug, role }) {
  let restaurant = await restaurantInfo(slug);
  const owner = role === 'owner';
  let configuredTables = null;
  let teamSnapshot;
  let entries = [];
  let tables = [];
  let busy = false;
  let revision = 0;
  let snapshot;
  let section = 'queue';
  let loaded = false;
  let refreshError = false;
  document.title = `${restaurant.name} · Хостес — TableFlow`;
  app.innerHTML = `<section class="staff" aria-label="Рабочее место хостес">
    <aside class="staff-sidebar">
      <div>
        <p class="eyebrow">Рабочее место хостес</p>
        <div class="staff-restaurant"><span>${html(restaurant.name)}</span></div>
      </div>
      <nav class="tabs" aria-label="Панель хостес">
        <button type="button" data-tab="queue" aria-pressed="true">Очередь</button>
        <button type="button" data-tab="history" aria-pressed="false">История</button>
        <button type="button" data-tab="tables" aria-pressed="false">Столы</button>
        ${owner ? '<button type="button" data-tab="settings" aria-pressed="false">Настройки</button>' : ''}
      </nav>
      <button type="button" class="button" id="show-qr" disabled>Показать QR-код <span aria-hidden="true">↗</span></button>
    </aside>
    <div class="staff-main">
      <div class="staff-head">
        <div><p class="eyebrow">${html(restaurant.name)}</p><h1 id="staff-title">Очередь гостей</h1></div>
        <div class="staff-head-actions">
          <span class="reception-status" id="reception-status"></span>
          <button type="button" id="add-guest" class="button" disabled><span aria-hidden="true">+</span> Добавить гостя</button>
        </div>
      </div>
      <div id="setup-progress" hidden></div>
      <dl class="staff-metrics" id="staff-metrics" hidden></dl>
      <p class="notice" id="staff-feedback" role="status" hidden></p>
      <div id="work-panel"></div>
    </div>
  </section>
  <dialog class="qr-dialog card" aria-labelledby="qr-title">
    <div class="entry-head">
      <h2 id="qr-title">QR-код для гостей</h2>
      <form method="dialog"><button class="button secondary" type="submit">Закрыть</button></form>
    </div>
    <p>Гость сканирует код и сразу открывает форму записи в очередь в «${html(restaurant.name)}».</p>
    <p id="qr-status" role="status" hidden></p>
    <img id="guest-qr" width="512" height="512" alt="QR-код для записи в очередь" hidden>
    <div class="actions">
      <a id="download-qr" class="button" href="/hostess/qr/${pathValue(slug)}" download hidden>Скачать PNG</a>
      <a class="button secondary" href="${guestPath(slug)}" target="_blank" rel="noopener">Проверить гостевую форму ↗</a>
    </div>
  </dialog>
  <dialog class="qr-dialog card manual-dialog" aria-labelledby="manual-title">
    <div class="entry-head">
      <h2 id="manual-title">Добавить гостя</h2>
      <form method="dialog"><button class="button secondary" type="submit">Закрыть</button></form>
    </div>
    <form class="stack" id="manual-guest">
      <p>Запишите гостя без телефона. После записи назовите ему номер талона.</p>
      <label>Имя гостя<input name="guest_name" required minlength="2" maxlength="100" autocomplete="off"></label>
      <div class="form-grid">
        <label>Количество гостей<input name="guest_count" type="number" min="1" max="50" value="2" required></label>
        <label>Зал<select name="hall_id"></select></label>
      </div>
      <label>Комментарий <span class="muted">(необязательно)</span><textarea name="comment" rows="2" maxlength="500"></textarea></label>
      <p id="manual-error" class="notice" role="alert" hidden></p>
      <button class="button" type="submit">Поставить в очередь</button>
    </form>
    <div id="manual-result" hidden>
      <p class="eyebrow">Номер талона</p>
      <p class="ticket-number" id="manual-ticket"></p>
      <p>Назовите номер гостю. Когда подойдёт его очередь, пригласите его в зале.</p>
      <button class="button secondary" type="button" id="manual-next">Добавить ещё гостя</button>
    </div>
  </dialog>`;
  const panel = app.querySelector('#work-panel');
  const feedback = app.querySelector('#staff-feedback');
  const metrics = app.querySelector('#staff-metrics');
  const reception = app.querySelector('#reception-status');
  const title = app.querySelector('#staff-title');
  const filters = { hall: '', queue: '', tables: '', history: '', day: toLocalDay(new Date()), query: '' };
  const id = pathValue(restaurant.id);
  const setup = app.querySelector('#setup-progress');
  const qrButton = app.querySelector('#show-qr');
  const manualButton = app.querySelector('#add-guest');
  const manual = app.querySelector('.manual-dialog');
  const manualForm = manual.querySelector('#manual-guest');
  const manualResult = manual.querySelector('#manual-result');
  const manualError = manual.querySelector('#manual-error');
  const manualClose = manual.querySelector('[method="dialog"] button');
  let manualPending = false;
  let manualRequest;

  function resetManual() {
    manualRequest = requestKey();
    manualForm.reset();
    manualForm.elements.hall_id.innerHTML = hallOptions('Любой зал');
    manualResult.hidden = true;
    manualForm.hidden = false;
    notice(manualError);
  }

  manualButton.addEventListener('click', () => {
    resetManual();
    manual.showModal();
    manualForm.elements.guest_name.focus();
  });
  manual.querySelector('#manual-next').addEventListener('click', () => {
    resetManual();
    manualForm.elements.guest_name.focus();
  });
  manual.addEventListener('cancel', (event) => {
    if (manualPending) event.preventDefault();
  });
  manualForm.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (manualPending) return;
    const data = new FormData(manualForm);
    const name = data.get('guest_name').trim();
    if (name.length < 2) {
      notice(manualError, 'Укажите имя длиной от двух символов.');
      return;
    }
    const body = { request_id: manualRequest, guest_name: name, guest_count: Number(data.get('guest_count')) };
    const hallID = data.get('hall_id');
    const comment = data.get('comment').trim();
    if (hallID) body.hall_id = hallID;
    if (comment) body.comment = comment;
    manualPending = true;
    loading(manualForm, true);
    manualClose.disabled = true;
    notice(manualError);
    try {
      const ticket = await api('/staff/queue', { method: 'POST', body });
      manual.querySelector('#manual-ticket').textContent = ticket.ticket_number;
      manualForm.hidden = true;
      manualResult.hidden = false;
      manual.querySelector('#manual-next').focus();
      void refresh(true);
    } catch (error) {
      if (error.status === 401) location.reload();
      notice(manualError, error.status ? error.message : 'Запись не подтверждена. Проверьте очередь или повторите в этой форме.');
    } finally {
      manualPending = false;
      manualClose.disabled = false;
      loading(manualForm, false);
    }
  });

  function updateReception() {
    const hasHalls = Boolean(restaurant.halls?.length);
    const ready = configuredTables > 0 && hasHalls;
    const open = restaurant.is_queue_open;
    const tableForm = panel.querySelector('[data-form="add-table"]');
    if (tableForm) {
      tableForm.hidden = !hasHalls;
      panel.querySelector('#table-needs-hall').hidden = hasHalls;
    }
    reception.textContent = open ? 'Приём открыт' : 'Приём закрыт';
    reception.classList.toggle('is-open', open);
    qrButton.disabled = !ready || !open;
    manualButton.hidden = section !== 'queue';
    manualButton.disabled = !ready || !open;
    const secondaryQR = panel.querySelector('[data-open-qr]');
    if (secondaryQR) secondaryQR.disabled = qrButton.disabled;
    const toggle = panel.querySelector('[data-toggle]');
    if (toggle) {
      toggle.textContent = open ? 'Закрыть очередь' : 'Открыть очередь';
      toggle.disabled = busy || (!open && !ready);
      panel.querySelector('#reception-setting').textContent = open ? 'Очередь открыта для новых гостей.' :
        ready ? 'Подготовка завершена. Можно открыть приём.' : 'Сначала добавьте зал и хотя бы один стол.';
    }
    const showSetup = owner && configuredTables !== null && (!ready || !open);
    const signature = JSON.stringify([showSetup, restaurant.halls?.length, configuredTables, open, section]);
    if (setup.dataset.signature !== signature) {
      setup.dataset.signature = signature;
      setup.hidden = !showSetup;
      if (showSetup) setup.innerHTML = `<section class="card setup-card">
        <div><h2>Подготовка к приёму</h2>
          <ol><li>${restaurant.halls?.length ? 'Зал добавлен' : 'Добавьте зал'}</li>
          <li>${configuredTables ? 'Стол добавлен' : 'Добавьте стол'}</li>
          <li>${open ? 'Приём открыт' : 'Откройте приём'} и покажите гостям QR-код</li></ol></div>
        ${section === 'settings' ? '' : '<button type="button" class="button secondary" data-open-settings>Перейти к настройкам</button>'}
      </section>`;
    }
  }

  function renderTeam(team) {
    const target = panel.querySelector('#team-list');
    if (!target || !team) return;
    const signature = JSON.stringify(team);
    if (signature === teamSnapshot) return;
    teamSnapshot = signature;
    const timeLabel = new Intl.DateTimeFormat('ru', { dateStyle: 'medium', timeStyle: 'short' });
    target.innerHTML = `<h3>Учётные записи</h3><ul class="team-list">${team.accounts.map((account) => `<li>
      <div><strong>${html(account.username)}</strong><small>${account.role === 'owner' ? 'Владелец' : account.disabled ? 'Доступ отключён' : 'Хостес'}</small></div>
      ${account.role === 'staff' ? `<div class="team-actions">
        ${account.disabled ? '' : `<button class="button secondary" type="button" data-reset-id="${html(account.id)}">Сбросить пароль</button>`}
        <button class="button secondary" type="button" data-account-id="${html(account.id)}" data-disabled="${Boolean(account.disabled)}">${account.disabled ? 'Восстановить доступ' : 'Отключить доступ'}</button>
      </div>` : ''}
    </li>`).join('')}</ul>
    <h3>Активные приглашения</h3>
    ${team.invitations.length ? `<ul class="team-list">${team.invitations.map(({ id, expires }) => `<li>
      <span>До ${html(timeLabel.format(expires))} <small>№ ${html(id.slice(0, 6))}</small></span>
      <button type="button" class="button secondary" data-revoke="${html(id)}">Отозвать</button>
    </li>`).join('')}</ul>` : '<p class="muted">Активных приглашений нет.</p>'}`;
  }


  function hallOptions(firstLabel) {
    return option('', firstLabel) + (restaurant.halls ?? []).map((hall) => option(hall.id, hall.name)).join('');
  }

  function hallName(hall) {
    return (restaurant.halls ?? []).find((item) => item.id === hall)?.name || 'Любой зал';
  }

  function show(message = '') {
    refreshError = false;
    notice(feedback, message);
  }

  function renderPanel() {
    title.textContent = { queue: 'Очередь гостей', history: 'История очереди', tables: 'Столы', settings: 'Настройки ресторана' }[section];
    metrics.hidden = section === 'settings' || section === 'history';
    if (section === 'settings') {
      teamSnapshot = undefined;
      panel.innerHTML = `<div class="settings-grid">
        <section class="card"><h2>Добавить зал</h2>
          <form class="stack" data-form="hall">
            <label>Название зала<input name="name" required minlength="2" maxlength="100"></label>
            <button type="submit" class="button">Добавить зал</button>
          </form>
        </section>
        <section class="card"><h2>Добавить стол</h2>
          <form class="stack" data-form="add-table">
            <label>Зал<select name="hall_id" required>${hallOptions('Выберите зал')}</select></label>
            <label>Номер стола<input name="table_number" required maxlength="32"></label>
            <div class="form-grid">
              <label>Минимум мест<input name="min_seats" type="number" min="1" max="50" value="1" required></label>
              <label>Максимум мест<input name="max_seats" type="number" min="1" max="50" required></label>
            </div>
            <button type="submit" class="button">Добавить стол</button>
          </form>
          <p id="table-needs-hall" hidden>Сначала добавьте зал.</p>
        </section>
        <section class="card"><h2>Приём гостей</h2>
          <p id="reception-setting"></p>
          <button type="button" class="button secondary" data-toggle></button>
        </section>
      </div>
      <section class="card team-card">
        <h2>Сотрудники</h2>
        <p>Приглашение для одного сотрудника действует 24 часа.</p>
        <div class="team-actions">
          <button type="button" class="button" data-invite>Создать приглашение</button>
          <button type="button" class="button secondary" data-recovery>Создать резервный код владельца</button>
        </div>
        <label class="invite-code" hidden>Код<input type="text" readonly><small></small></label>
        <div id="team-list"><p>Загружаем список…</p></div>
      </section>`;
      updateReception();
      return;
    }
    const queue = section === 'queue';
    const history = section === 'history';
    panel.innerHTML = `<div class="filters staff-filters">
      ${queue || history ? '<label class="queue-search">Поиск талона<input type="search" data-search autocomplete="off" placeholder="Имя или номер"></label>' : ''}
      ${history ? '<label>Дата<input type="date" data-filter="day" required></label>' : ''}
      <label>Зал<select data-filter="hall">${hallOptions('Все залы')}</select></label>
      <label>Статус<select data-filter="${section}">
        ${option('', queue ? 'Активные талоны' : 'Все статусы')}${labelOptions(queue ? queueLabels : history ? terminal : tableLabels)}
      </select></label>
      <button class="button secondary" type="button" data-refresh>Обновить</button>
    </div>
    <div id="results"></div>`;
    if (queue || history) panel.querySelector('[data-search]').value = filters.query;
    if (history) panel.querySelector('[data-filter="day"]').value = filters.day;
    panel.querySelector('[data-filter="hall"]').value = filters.hall;
    panel.querySelector(`[data-filter="${section}"]`).value = filters[section];
    renderList();
    updateReception();
  }

  function updateHoldTimers() {
    for (const timer of panel.querySelectorAll('[data-hold]')) {
      const seconds = Math.max(0, Math.ceil((Number(timer.dataset.hold) - Date.now()) / 1000));
      const label = seconds ? `Стол удерживается ещё ${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}` : 'Срок удержания истёк';
      if (timer.textContent !== label) timer.textContent = label;
    }
  }

  function queueCard(entry) {
    const waiting = entry.status === 'waiting';
    const activeCall = ['called', 'confirmed', 'delayed'].includes(entry.status);
    const available = tables.filter((table) => table.status === 'free' &&
      entry.guest_count >= table.min_seats && entry.guest_count <= table.max_seats &&
      (!entry.hall_id || entry.hall_id === table.hall_id)).sort((a, b) => a.max_seats - b.max_seats);
    const held = tables.find((table) => table.id === entry.assigned_table_id);
    const tableLabel = (table) => `№ ${table.table_number} · ${hallName(table.hall_id)}`;
    const time = new Date(entry.created_at);
    return `<article class="card entry queue-entry">
      <div class="queue-identity">
        <p class="queue-ticket" aria-label="Номер талона">${html(entry.ticket_number)}</p>
        <div>
          <div class="entry-head"><h3>${html(entry.guest_name)}</h3>
            <span class="badge" data-status="${html(entry.status)}">${html(queueLabels[entry.status] || entry.status)}</span>
          </div>
          <p class="entry-meta">${groupSize(Number(entry.guest_count))} · ${html(hallName(entry.hall_id))}${Number.isNaN(time.valueOf()) ? '' : ' · ' + timeFormat.format(time)}</p>
          ${activeCall && entry.called_at ? `<p class="entry-detail">Вызов: <time datetime="${html(entry.called_at)}">${since(entry.called_at)}</time></p>` : ''}
          ${entry.preferred_channel === 'none' ? '<p class="entry-detail">Записан хостес · позовите в зале</p>' : ''}
          ${section === 'history' && entry.completed_at ? `<p class="entry-detail">Завершён в ${timeFormat.format(new Date(entry.completed_at))}</p>` : ''}
          ${entry.phone ? `<p class="entry-detail">Телефон: ${html(entry.phone)}</p>` : ''}
          ${entry.comment ? `<p class="entry-detail">${html(entry.comment)}</p>` : ''}
        </div>
      </div>
      ${waiting || activeCall ? `<div class="entry-actions">
        ${waiting && available.length ? `<form class="inline-form" data-form="call" data-id="${html(entry.id)}">
          <label>Стол<select name="table_id" required>${available.map((table, i) =>
            option(table.id, tableLabel(table) + (i === 0 ? ' · подходит лучше всего' : ''))).join('')}</select></label>
          <button type="submit" class="button">Вызвать гостей</button>
        </form>` : waiting ? '<p class="muted">Нет подходящего свободного стола.</p>' : ''}
        ${activeCall && entry.hold_until ? `<p class="entry-detail" data-hold="${Date.parse(entry.hold_until)}"></p>` : ''}
        ${activeCall && held ? `<p class="entry-detail">Стол ${html(tableLabel(held))}</p>
          <button type="button" class="button" data-queue="seat" data-id="${html(entry.id)}">Посадить</button>
          <button type="button" class="button secondary" data-queue="extend" data-id="${html(entry.id)}">Продлить удержание</button>` : ''}
        ${activeCall && !entry.assigned_table_id && available.length ? `<form class="inline-form" data-form="seat" data-id="${html(entry.id)}">
          <label>Стол<select name="table_id" required>${available.map((table) => option(table.id, tableLabel(table))).join('')}</select></label>
          <button type="submit" class="button">Посадить</button>
        </form>` : ''}
        ${activeCall ? `<button type="button" class="button secondary" data-queue="no-show" data-id="${html(entry.id)}">Отметить неявку</button>` : ''}
        <button type="button" class="button secondary" data-queue="cancel" data-id="${html(entry.id)}">Отменить талон</button>
      </div>` : ''}
    </article>`;
  }

  function tableCard(table) {
    const statuses = Object.fromEntries(Object.entries(tableLabels).filter(([status]) => status !== table.status));
    return `<article class="card entry table-entry">
      <div class="entry-head"><h3>Стол ${html(table.table_number)}</h3>
        <span class="badge" data-status="${html(table.status)}">${table.is_held ? 'Удерживается' : html(tableLabels[table.status] || table.status)}</span></div>
      <p class="entry-meta">${html(hallName(table.hall_id))} · ${html(table.min_seats)}–${html(table.max_seats)} мест</p>
      ${table.is_held ? '<p class="entry-detail">Посадка и освобождение стола доступны из карточки талона.</p>' :
        `<form class="inline-form" data-form="table-status" data-id="${html(table.id)}">
        <label>Новый статус<select name="status" required>
          ${option('', 'Выберите статус')}${labelOptions(statuses)}
        </select></label>
        <button type="submit" class="button secondary">Сохранить</button>
      </form>`}
    </article>`;
  }

  function renderList() {
    const target = panel.querySelector('#results');
    if (!target) return;
    const queue = section === 'queue';
    const history = section === 'history';
    const query = searchable(filters.query);
    const items = queue || history ? entries.filter((entry) => !query ||
      [entry.ticket_number, entry.guest_name].some((value) => searchable(value).includes(query))) : tables;
    const counts = queue ? [
      ['Талонов в списке', items.length],
      ['Ожидают', items.filter(({ status }) => status === 'waiting').length],
      ['Вызваны', items.filter(({ status }) => ['called', 'confirmed', 'delayed'].includes(status)).length],
    ] : [
      ['Столов в списке', items.length],
      ['Свободны', items.filter(({ status }) => status === 'free').length],
      ['Заняты', items.filter(({ status }) => status === 'occupied').length],
    ];
    metrics.innerHTML = counts.map(([label, count]) =>
      `<div><dt>${label}</dt><dd>${loaded ? count : '—'}</dd></div>`).join('');
    if (!loaded) {
      target.innerHTML = '<div class="card empty" role="status">Загружаем данные…</div>';
      return;
    }
    const emptyTitle = queue ? 'Талонов пока нет' : history ? 'За этот день ничего не найдено' : 'Столов пока нет';
    const emptyHelp = history ? 'Измените дату, поиск или фильтры.' : queue ?
      (filters.hall || filters.queue || query ? 'Измените поиск или фильтры, чтобы увидеть другие талоны.' :
        'Гости могут записаться по QR-коду или через хостес.') :
      (filters.hall || filters.tables ? 'Измените фильтры, чтобы увидеть другие столы.' : 'Добавьте столы в настройках ресторана.');
    target.innerHTML = items.length ?
      `<div class="entry-grid ${queue || history ? 'queue-list' : 'table-list'}">${items.map(queue || history ? queueCard : tableCard).join('')}</div>` :
      `<div class="card empty staff-empty"><h2>${emptyTitle}</h2><p>${emptyHelp}</p>${queue && !filters.hall && !filters.queue && !query ?
        '<button type="button" class="button secondary" data-open-qr>Показать QR-код</button>' : ''}</div>`;
    updateHoldTimers();
  }

  async function refresh(force = false) {
    if (!force && (busy || section === 'history')) return;
    const sequence = ++revision;
    const currentSection = section;
    const base = new URLSearchParams({ restaurant_id: restaurant.id });
    const queueQuery = new URLSearchParams(base);
    const tableQuery = new URLSearchParams(base);
    if (filters.hall && currentSection === 'queue') queueQuery.set('hall_id', filters.hall);
    if (filters.hall && currentSection === 'tables') tableQuery.set('hall_id', filters.hall);
    if (filters.queue) queueQuery.set('status', filters.queue);
    if (filters.tables && currentSection === 'tables') tableQuery.set('status', filters.tables);
    try {
      if (currentSection === 'history') {
        const from = new Date(`${filters.day}T00:00:00`);
        const until = new Date(from);
        until.setDate(until.getDate() + 1);
        const params = new URLSearchParams({ from: from.toISOString(), until: until.toISOString() });
        if (filters.hall) params.set('hall_id', filters.hall);
        if (filters.history) params.set('status', filters.history);
        const data = await api(`/staff/history?${params}`);
        if (sequence !== revision) return;
        entries = data.entries ?? [];
        loaded = true;
        if (refreshError) show();
        renderList();
        return;
      }
      const [queue, tableList, info, team] = await Promise.all([
        currentSection === 'queue' ? api(`/hostess/queue?${queueQuery}`) : null,
        api(`/hostess/tables?${tableQuery}`),
        restaurantInfo(slug),
        owner && currentSection === 'settings' ? api('/staff/team') : null,
      ]);
      if (sequence !== revision) return;
      if (refreshError) show();
      const hallsChanged = JSON.stringify(restaurant.halls) !== JSON.stringify(info.halls);
      restaurant = info;
      if (currentSection !== 'tables' || (!filters.hall && !filters.tables)) {
        configuredTables = tableList?.tables?.length ?? 0;
      }
      if (hallsChanged) {
        for (const select of panel.querySelectorAll('[data-filter="hall"], [name="hall_id"]')) {
          const selected = select.value;
          select.innerHTML = hallOptions(select.dataset.filter ? 'Все залы' : 'Выберите зал');
          select.value = [...select.options].some((item) => item.value === selected) ? selected : '';
        }
      }
      updateReception();
      renderTeam(team);
      panel.querySelectorAll('.queue-entry time').forEach((time) => { time.textContent = since(time.dateTime); });
      const next = JSON.stringify([queue, tableList, info.halls]);
      if (snapshot === next && !force) return;
      if (!force && panel.querySelector('#results select:focus')) return;
      snapshot = next;
      entries = queue?.entries ?? [];
      tables = tableList?.tables ?? [];
      loaded = true;
      renderList();
      updateReception();
    } catch (error) {
      if (sequence !== revision) return;
      if (error.status === 401) { location.reload(); return; }
      refreshError = true;
      notice(feedback, errorText(error));
      if (!loaded && panel.querySelector('#results')) {
        panel.querySelector('#results').innerHTML = '<p class="card empty">Данные пока недоступны.</p>';
      }
    }
  }

  function updateQueueEntry(updated) {
    const index = entries.findIndex(({ id }) => id === updated.id);
    if (section !== 'queue' || index === -1) return;
    if (filters.queue ? updated.status === filters.queue : !(updated.status in terminal)) {
      entries[index] = updated;
    } else {
      entries.splice(index, 1);
    }
    renderList();
  }

  async function mutate(operation, success) {
    if (busy) return;
    busy = true;
    revision++;
    show();
    const controls = [...panel.querySelectorAll('button, input, select'), ...app.querySelectorAll('[data-tab]')];
    let failure;
    controls.forEach((item) => { item.disabled = true; });
    try {
      const result = await operation();
      if (typeof result === 'string') success = result;
    } catch (error) {
      if (error.status === 401) location.reload();
      failure = error;
    } finally {
      await refresh(true);
      busy = false;
      controls.forEach((item) => { item.disabled = false; });
      updateReception();
      updateHoldTimers();
      if (failure) show(errorText(failure, { 403: 'Запись недоступна для этого действия. Проверьте обновлённый список.' }));
      else if (!refreshError) show(success);
    }
  }

  setup.addEventListener('click', (event) => {
    if (event.target.closest('[data-open-settings]')) app.querySelector('[data-tab="settings"]')?.click();
  });

  app.querySelector('.tabs').addEventListener('click', (event) => {
    const tab = event.target.closest('[data-tab]');
    if (!tab || busy || tab.dataset.tab === section) return;
    section = tab.dataset.tab;
    app.querySelectorAll('[data-tab]').forEach((item) => item.setAttribute('aria-pressed', String(item === tab)));
    loaded = false;
    show();
    renderPanel();
    void refresh(true);
  });

  const dialog = app.querySelector('.qr-dialog');
  const qrStatus = dialog.querySelector('#qr-status');
  const qrImage = dialog.querySelector('#guest-qr');
  const download = dialog.querySelector('#download-qr');

  qrImage.addEventListener('load', () => {
    notice(qrStatus);
    qrImage.hidden = false;
    download.hidden = false;
  });
  qrImage.addEventListener('error', () => {
    qrImage.removeAttribute('src');
    notice(qrStatus, 'QR-код недоступен. Проверьте адрес для гостей в настройках запуска.');
  });
  qrButton.addEventListener('click', () => {
    dialog.showModal();
    if (!qrImage.hasAttribute('src')) {
      notice(qrStatus, 'Готовим QR-код…');
      qrImage.src = download.href;
    }
  });

  panel.addEventListener('input', (event) => {
    if (!event.target.hasAttribute('data-search')) return;
    filters.query = event.target.value;
    renderList();
    updateReception();
  });

  panel.addEventListener('change', (event) => {
    if (!event.target.dataset.filter || busy) return;
    if (event.target.dataset.filter === 'day' && !event.target.value) {
      event.target.value = filters.day;
      return;
    }
    filters[event.target.dataset.filter] = event.target.value;
    loaded = false;
    show();
    renderList();
    void refresh(true);
  });

  panel.addEventListener('click', (event) => {
    const button = event.target.closest('button');
    if (!button || busy) return;
    if (button.hasAttribute('data-open-qr')) {
      app.querySelector('#show-qr').click();
    } else if (button.hasAttribute('data-refresh')) {
      show();
      void refresh(true);
    } else if (button.hasAttribute('data-invite') || button.hasAttribute('data-recovery') || button.dataset.resetId) {
      const field = panel.querySelector('.invite-code');
      const invite = button.hasAttribute('data-invite');
      const own = button.hasAttribute('data-recovery');
      const endpoint = invite ? '/staff/invitations' : own ? '/staff/recovery' : `/staff/team/${pathValue(button.dataset.resetId)}/reset`;
      void mutate(async () => {
        const { invitation, code } = await api(endpoint, { method: 'POST', body: {} });
        field.querySelector('input').value = invitation || code;
        field.querySelector('small').textContent = own ? 'Сохраните код отдельно. Он действует год и используется один раз.' :
          invite ? 'Передайте сотруднику код ресторана и код приглашения.' : 'Передайте сотруднику этот код для восстановления пароля. Он действует 24 часа.';
        field.hidden = false;
        field.querySelector('input').disabled = false;
        field.querySelector('input').focus();
        field.querySelector('input').select();
      }, invite ? 'Приглашение создано.' : 'Код восстановления создан.');
    } else if (button.dataset.revoke) {
      void mutate(() => api(`/staff/invitations/${pathValue(button.dataset.revoke)}`, { method: 'DELETE', body: {} }), 'Приглашение отозвано.');
    } else if (button.dataset.accountId) {
      const disabled = button.dataset.disabled !== 'true';
      if (disabled && !confirm('Отключить аккаунт и завершить все его сеансы?')) return;
      void mutate(() => api(`/staff/team/${pathValue(button.dataset.accountId)}`, {
        method: 'PATCH', body: { disabled },
      }), disabled ? 'Доступ отключён.' : 'Доступ восстановлен.');
    } else if (button.hasAttribute('data-toggle')) {
      void mutate(() => api(`/restaurants/${id}/queue-toggle`, {
        method: 'PATCH', body: { is_queue_open: !restaurant.is_queue_open },
      }), 'Настройка очереди сохранена.');
    } else if (button.dataset.queue) {
      const action = button.dataset.queue;
      const entry = entries.find((item) => item.id === button.dataset.id);
      if (!entry) return;
      if (action === 'no-show' && !confirm(`Отметить неявку по талону ${entry.ticket_number}?`)) return;
      if (action === 'cancel' && !confirm(`Отменить ожидание по талону ${entry.ticket_number}?`)) return;
      if (action === 'seat') {
        const table = tables.find(({ id }) => id === entry.assigned_table_id);
        if (table) void seat(entry, table);
        return;
      }
      const result = { 'no-show': 'Неявка отмечена.', cancel: 'Талон отменён.', extend: 'Удержание продлено.' };
      void mutate(async () => {
        const updated = await api(`/hostess/queue/${pathValue(entry.id)}/${action}`, {
          method: 'POST', body: { version: entry.version },
        });
        updateQueueEntry(updated);
      }, result[action]);
    }
  });

  function seat(entry, table) {
    return mutate(() => api(`/hostess/queue/${pathValue(entry.id)}/seat`, {
      method: 'POST', body: { table_id: table.id, queue_version: entry.version, table_version: table.version },
    }), 'Гости посажены.');
  }

  panel.addEventListener('submit', (event) => {
    event.preventDefault();
    if (busy) return;
    const form = event.target;
    const data = new FormData(form);
    const table = tables.find((item) => item.id === (data.get('table_id') || form.dataset.id));
    const entry = entries.find((item) => item.id === form.dataset.id);
    switch (form.dataset.form) {
      case 'hall':
        void mutate(async () => {
          await api(`/restaurants/${id}/halls`, { method: 'POST', body: { name: data.get('name').trim() } });
          form.reset();
        }, 'Зал добавлен.');
        break;
      case 'add-table': {
        const min = Number(data.get('min_seats'));
        const max = Number(data.get('max_seats'));
        if (min > max) {
          show('Максимум мест должен быть не меньше минимума.');
          return;
        }
        void mutate(async () => {
          await api('/tables', {
            method: 'POST', body: {
              restaurant_id: restaurant.id, hall_id: data.get('hall_id'),
              table_number: data.get('table_number').trim(), min_seats: min, max_seats: max,
            },
          });
          form.reset();
        }, 'Стол добавлен.');
        break;
      }
      case 'call':
        if (entry && table) void mutate(async () => {
          const updated = await api(`/hostess/queue/${pathValue(entry.id)}/call`, {
            method: 'POST', body: { version: entry.version, table_id: table.id, table_version: table.version },
          });
          updateQueueEntry(updated);
          if (updated.push_status === 'failed') return 'Гости вызваны. Web Push не доставлен. Позовите гостей в зале.';
        }, 'Гости вызваны.');
        break;
      case 'seat':
        if (entry && table) void seat(entry, table);
        break;
      case 'table-status':
        if (table) void mutate(() => api(`/hostess/tables/${pathValue(table.id)}/status`, {
          method: 'PATCH', body: { status: data.get('status'), version: table.version },
        }), 'Статус стола сохранён.');
        break;
    }
  });

  renderPanel();
  await refresh(true);
  poll(refresh);
  setInterval(updateHoldTimers, 1000);
}
