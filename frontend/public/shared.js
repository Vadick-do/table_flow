export const app = document.querySelector('#app');
export const headerLink = document.querySelector('#header-link');

export const queueLabels = {
  waiting: 'Ожидает',
  called: 'Вызван',
  confirmed: 'Вызов подтверждён',
  delayed: 'Задерживается',
  seated: 'За столом',
  cancelled: 'Отменён',
  no_show: 'Неявка',
};

export const tableLabels = {
  free: 'Свободен',
  occupied: 'Занят',
  cleaning: 'На уборке',
  reserved: 'Зарезервирован',
};

const escaped = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
export const html = (value) => String(value ?? '').replace(/[&<>"']/g, (char) => escaped[char]);
export const pathValue = (value) => encodeURIComponent(value);
export const option = (value, label) => `<option value="${html(value)}">${html(label)}</option>`;
export const labelOptions = (labels) => Object.entries(labels).map(([key, label]) => option(key, label)).join('');
export const guestPath = (slug) => `/r/${pathValue(slug)}`;
export const staffPath = (slug) => `/hostess/${pathValue(slug)}`;
export const restaurantInfo = (slug) => api(`/public/restaurants/${pathValue(slug)}/info`);

export async function api(path, { method = 'GET', body, guest } = {}) {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 16000);
  try {
    const response = await fetch('/api/v1' + path, {
      method,
      headers: {
        ...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
        ...(guest ? { 'X-TableFlow-Guest': guest } : {}),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
      cache: 'no-store',
      signal: controller.signal,
    });
    const result = await response.json().catch(() => null);
    if (!response.ok || result === null) {
      const error = new Error((path.startsWith('/staff/') || guest) && result?.message ? result.message : 'Ошибка API');
      error.status = response.status;
      throw error;
    }
    return result;
  } finally {
    clearTimeout(timeout);
  }
}

export function errorText(error, overrides = {}) {
  return overrides[error.status] || {
    400: 'Проверьте введённые данные.',
    401: 'Войдите как сотрудник.',
    403: 'У этой учётной записи нет доступа к записи в выбранном ресторане.',
    404: 'Запись не найдена.',
    409: 'Данные уже изменились. Обновите страницу или повторите действие с актуальными данными.',
  }[error.status] || 'Не удалось связаться с сервером. Попробуйте ещё раз.';
}

export function notice(element, message = '') {
  element.textContent = message;
  element.hidden = !message;
}

export function loading(form, busy) {
  for (const control of form.elements) control.disabled = busy;
}

export function messagePage(title, message, back = '/', backLabel = 'На главную') {
  app.innerHTML = `<section class="single card message-page">
    <h1>${html(title)}</h1><p>${html(message)}</p>
    <a class="button secondary" href="${html(back)}">${html(backLabel)}</a>
  </section>`;
}

export function since(when) {
  const elapsed = Date.now() - Date.parse(when);
  if (!Number.isFinite(elapsed)) return '';
  const minutes = Math.max(0, Math.floor(elapsed / 60000));
  if (minutes === 0) return 'только что';
  if (minutes < 60) return `${minutes} мин назад`;
  return `${Math.floor(minutes / 60)} ч ${minutes % 60} мин назад`;
}

export function poll(refresh, { whenHidden = false, onResume = refresh } = {}) {
  const timer = setInterval(() => {
    if (!document.hidden || whenHidden) void refresh();
  }, 6000);
  const onVisible = () => {
    if (!document.hidden) void onResume();
  };
  const events = ['focus', 'online', 'pageshow'];
  document.addEventListener('visibilitychange', onVisible);
  for (const event of events) window.addEventListener(event, onVisible);
  return () => {
    clearInterval(timer);
    document.removeEventListener('visibilitychange', onVisible);
    for (const event of events) window.removeEventListener(event, onVisible);
  };
}
